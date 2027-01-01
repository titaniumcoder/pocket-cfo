package testkit

import (
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/titaniumcoder/pocket-cfo/internal/app"
	"github.com/titaniumcoder/pocket-cfo/internal/auth"
)

//go:embed testdata/axe.min.js
var axe string

//go:embed testdata/measure.js
var measure string

const PhoneWidth = 360

type Browser struct {
	t   *testing.T
	Ctx context.Context
	// URL is what the browser opens. Server is where the app itself listens, for a plain HTTP
	// client: the same, unless a proxy is in front.
	URL, Server   string
	sessionCookie string
	otherSites    *sync.Map
	workos        *workosStub
	clockAhead    *atomic.Int64
	options       []chromedp.ExecAllocatorOption
	close         func() error
}

var Ada = map[string]any{"id": "user_01TEST", "email": "ada.with.a.long.address@example.com", "first_name": "Ada", "last_name": "Dunn"}

func Open(t *testing.T) *Browser {
	t.Helper()
	return OpenAs(t, Ada)
}

func OpenAs(t *testing.T, user map[string]any) *Browser {
	t.Helper()
	return open(t, user, "")
}

const liveAddress = "https://pocket-cfo.titaniumcoder.test"

// OpenLive runs the app as it runs live: the browser opens its https address, and the app speaks
// HTTP to the proxy in front of it, which here is part of the test.
func OpenLive(t *testing.T) *Browser {
	t.Helper()
	return open(t, Ada, liveAddress)
}

func OpenToRestart(t *testing.T) *Browser {
	t.Helper()
	// The same folder for every start, so what the browser keeps is there again.
	profile, err := os.MkdirTemp("", "chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { remove(t, profile) })
	return open(t, Ada, "", chromedp.UserDataDir(profile))
}

// Chrome's other processes can still write for a moment after it has closed.
func remove(t *testing.T, folder string) {
	err := os.RemoveAll(folder)
	for tries := 0; err != nil && tries < 50; tries++ {
		time.Sleep(100 * time.Millisecond)
		err = os.RemoveAll(folder)
	}
	if err != nil {
		t.Error(err)
	}
}

func open(t *testing.T, user map[string]any, baseURL string, extra ...chromedp.ExecAllocatorOption) *Browser {
	t.Helper()
	stub, clockAhead := &workosStub{user: user}, &atomic.Int64{}
	server := httptest.NewUnstartedServer(nil)
	address := "http://" + server.Listener.Addr().String()
	handler, err := app.New(auth.Config{
		ClientID: "client_test",
		APIKey:   "key_test",
		BaseURL:  cmp.Or(baseURL, address),
		Client:   &http.Client{Transport: stub},
		Now:      func() time.Time { return time.Now().Add(time.Duration(clockAhead.Load())) },
	})
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = handler
	server.Start()
	t.Cleanup(server.Close)

	options := append(chromedp.DefaultExecAllocatorOptions[:], extra...)
	browserAddress, sessionCookie, otherSites := address, "session", &sync.Map{}
	if baseURL != "" {
		browserAddress, sessionCookie = baseURL, "__Host-session"
		options = append(options, behindProxy(t, baseURL, server.URL, otherSites)...)
	}
	// On GitHub there is also a Chromium, which may not use its sandbox and does not start.
	if chrome, err := exec.LookPath("google-chrome"); err == nil {
		options = append(options, chromedp.ExecPath(chrome))
	}
	b := &Browser{t: t, URL: browserAddress, Server: address, sessionCookie: sessionCookie, otherSites: otherSites, workos: stub, clockAhead: clockAhead, options: options}
	b.start()
	return b
}

func (b *Browser) start() {
	b.t.Helper()
	ctx, cancel := chromedp.NewExecAllocator(b.t.Context(), b.options...)
	b.t.Cleanup(cancel)
	ctx, cancel = chromedp.NewContext(ctx)
	b.t.Cleanup(cancel)
	// The first call starts the browser and must not have a time limit.
	if err := chromedp.Do(ctx); err != nil {
		b.t.Fatalf("start Chrome: %v", err)
	}
	b.close = func() error { return chromedp.Cancel(ctx) }
	b.Ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	b.t.Cleanup(cancel)
}

func (b *Browser) Restart() {
	b.t.Helper()
	if err := b.close(); err != nil {
		b.t.Fatalf("close Chrome: %v", err)
	}
	b.start()
}

// Serve puts another site on the internet that the browser of OpenLive sees, below
// titaniumcoder.test or example.
func (b *Browser) Serve(host string, site http.HandlerFunc) {
	b.otherSites.Store(host, site)
}

// behindProxy takes HTTPS and passes the Host header on unchanged, as the proxy of Fly does. Chrome
// reaches it under the real name, and never a real server.
func behindProxy(t *testing.T, address, app string, otherSites *sync.Map) []chromedp.ExecAllocatorOption {
	t.Helper()
	public, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	target, err := url.Parse(app)
	if err != nil {
		t.Fatal(err)
	}
	toApp := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = r.In.Host
	}}
	proxy := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == public.Host {
			toApp.ServeHTTP(w, r)
			return
		}
		if site, ok := otherSites.Load(r.Host); ok {
			site.(http.HandlerFunc)(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(proxy.Close)
	front := proxy.Listener.Addr().String()
	return []chromedp.ExecAllocatorOption{
		chromedp.Flag("host-resolver-rules", "MAP *.titaniumcoder.test "+front+", MAP *.example "+front+", MAP api.workos.com ~NOTFOUND"),
		chromedp.IgnoreCertErrors,
	}
}

func (b *Browser) SetClockAhead(by time.Duration) {
	b.clockAhead.Store(int64(by))
}

func (b *Browser) SetWorkOSRefuses(refuses bool) {
	b.workos.refuses.Store(refuses)
}

func (b *Browser) LogIn() *http.Cookie {
	b.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		b.t.Fatal(err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Post(b.Server+"/login", "", nil)
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	to, err := res.Location()
	if err != nil {
		b.t.Fatal(err)
	}
	res, err = client.Get(b.Server + "/auth/callback?" + url.Values{"code": {"code"}, "state": {to.Query().Get("state")}}.Encode())
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Name == b.sessionCookie {
			b.Do(Send(network.SetCookie, network.SetCookieParams{Name: c.Name, Value: c.Value, URL: b.URL, Path: c.Path, Secure: &c.Secure, HTTPOnly: &c.HttpOnly}))
			return c
		}
	}
	b.t.Fatalf("login failed: %s", res.Status)
	return nil
}

func (b *Browser) Open(path, mode string) {
	b.t.Helper()
	b.Do(
		Send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}}}),
		chromedp.Navigate(b.URL+path),
	)
	if at := Value[string](b, `location.pathname`); at != path {
		b.t.Fatalf("opened %s, but landed on %s", path, at)
	}
	if !Value[bool](b, `getComputedStyle(document.documentElement).getPropertyValue("--primary") !== ""`) {
		b.t.Fatalf("%s has no stylesheet", path)
	}
}

func (b *Browser) ExpectText(text string) {
	b.t.Helper()
	if all := Value[string](b, `document.body.innerText`); !strings.Contains(all, text) {
		b.t.Fatalf("page does not show %q but:\n%s", text, all)
	}
}

func (b *Browser) ExpectReadable(where string) {
	b.t.Helper()
	b.expectReadable(where, true)
}

// ExpectReadableLinks is for a page whose only controls are links, which have no border to measure.
func (b *Browser) ExpectReadableLinks(where string) {
	b.t.Helper()
	b.expectReadable(where, false)
}

func (b *Browser) expectReadable(where string, buttons bool) {
	b.t.Helper()
	const look = `[...document.querySelectorAll("a, button, input, select, textarea")].map(e => { const s = getComputedStyle(e); return s.color + s.backgroundColor + s.borderColor + s.outline }).join()`
	// Buttons that change would hide fields that do not, so each field is compared on its own.
	const fields = `[...document.querySelectorAll("input:enabled:not(.focus), select:enabled:not(.focus), textarea:enabled:not(.focus)")].map(e => { const s = getComputedStyle(e); return { name: e.outerHTML.slice(0, 120), look: s.borderColor + s.outline } })`
	type field struct{ Name, Look string }
	normal, normalFields := Value[string](b, look), Value[[]field](b, fields)
	for _, state := range []struct {
		name    string
		classes []string
	}{
		{"normal", nil},
		{"hovered", []string{"hover"}},
		{"pressed", []string{"hover", "active"}},
		{"keyboard", []string{"focus", "focus-visible"}},
	} {
		b.Do(forcePseudoClasses(state.classes))
		Value[bool](b, `document.body.offsetWidth, document.getAnimations().forEach(a => a.finish()), true`)
		if state.classes != nil && Value[string](b, look) == normal {
			b.t.Fatalf("%s: nothing looks different when %s", where, state.name)
		}
		if state.name == "keyboard" {
			for i, f := range Value[[]field](b, fields) {
				if f.Look == normalFields[i].Look {
					b.t.Errorf("%s: the field looks the same when reached by keyboard: %s", where, f.Name)
				}
			}
		}
		got := Value[struct {
			Problems            []string
			Texts, Edges, Rings int
		}](b, fmt.Sprintf("(%s)(%t)", measure, state.name == "keyboard"))
		for _, p := range got.Problems {
			b.t.Errorf("%s, %s: %s", where, state.name, p)
		}
		if got.Texts == 0 || (got.Edges > 0) != buttons || state.name == "keyboard" && got.Rings == 0 {
			b.t.Errorf("%s, %s: nothing was measured: %+v", where, state.name, got)
		}
	}
	b.Do(forcePseudoClasses(nil))
}

func (b *Browser) ExpectAccessible(where string) {
	b.t.Helper()
	// A message that still fades in would be measured half transparent.
	Value[bool](b, `document.getAnimations().forEach(a => a.finish()), true`)
	Value[bool](b, axe+"\n;true")
	type finding struct {
		ID, Help string
		Nodes    []struct {
			HTML           string
			FailureSummary string
		}
	}
	got := Value[struct{ Violations, Incomplete, Passes []finding }](b, `axe.run(document)`, chromedp.EvalAwaitPromise)
	if len(got.Passes) == 0 {
		b.t.Errorf("%s: nothing was checked", where)
	}
	report := func(f finding) {
		for _, n := range f.Nodes {
			b.t.Errorf("%s: %s (%s)\n%s\n%s", where, f.Help, f.ID, n.HTML, n.FailureSummary)
		}
	}
	for _, f := range got.Violations {
		report(f)
	}
	// Incomplete means that axe-core could not decide, which is not a pass.
	for _, f := range got.Incomplete {
		report(f)
	}
}

func (b *Browser) ExpectKeyboard(where string) {
	b.t.Helper()
	Value[bool](b, `window.controls = [...document.querySelectorAll("a[href], button:enabled, input:enabled, select:enabled, textarea:enabled, summary")],
		window.ring = e => { const s = getComputedStyle(e); return s.outlineStyle + s.outlineWidth + s.outlineColor },
		window.before = controls.map(ring), true`)
	count := Value[int](b, `controls.length`)
	if count == 0 {
		b.t.Fatalf("%s has nothing to reach", where)
	}
	reached := map[int]bool{}
	for range count {
		b.Do(chromedp.KeyEvent(kb.Tab))
		got := Value[struct {
			Index   int
			Name    string
			Visible bool
			Ring    bool
		}](b, `(() => {
			const e = document.activeElement, r = e.getClientRects()[0], s = getComputedStyle(e);
			const top = r && document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
			return {
				index: controls.indexOf(e), name: e.outerHTML.slice(0, 120),
				visible: !!top && (e === top || e.contains(top)),
				ring: e.matches(":focus-visible") && ring(e) !== before[controls.indexOf(e)] && s.outlineStyle !== "none" && parseFloat(s.outlineWidth) >= 2,
			};
		})()`)
		if got.Index < 0 {
			b.t.Errorf("%s: the Tab key leads to something that is no link or button: %s", where, got.Name)
			continue
		}
		reached[got.Index] = true
		if !got.Visible {
			b.t.Errorf("%s: reached, but not visible on the screen: %s", where, got.Name)
		}
		if !got.Ring {
			b.t.Errorf("%s: reached, but not marked: %s", where, got.Name)
		}
	}
	for i := range count {
		if !reached[i] {
			b.t.Errorf("%s: not reached: %s", where, Value[string](b, fmt.Sprintf(`controls[%d].outerHTML`, i)))
		}
	}
}

func (b *Browser) ExpectNothingCutOff(where string, width int) {
	b.t.Helper()
	if size := Value[string](b, `getComputedStyle(document.documentElement).fontSize`); size != "32px" {
		b.t.Fatalf("%s: text is %s, not 200 %%", where, size)
	}
	for _, p := range Value[[]string](b, fmt.Sprintf(`(() => {
		const width = %d, problems = [];
		if (document.documentElement.scrollWidth > width) problems.push("the page is " + document.documentElement.scrollWidth + " wide");
		const root = document.documentElement;
		const fixed = [root, document.body].some(e => ["hidden", "clip"].includes(getComputedStyle(e).overflowY));
		if (fixed && Math.max(root.scrollHeight, document.body.scrollHeight) > root.clientHeight) problems.push("the page cannot be scrolled to its end");
		for (const e of [document.body, ...document.body.querySelectorAll("*")]) {
			if (!e.checkVisibility()) continue;
			const r = e.getBoundingClientRect(), name = e.outerHTML.slice(0, 120);
			if (r.left < 0 || r.right > width + 0.5) problems.push("outside the screen: " + name);
			if (getComputedStyle(e).display === "inline") continue;
			if (e.scrollWidth > e.clientWidth + 1 || e.scrollHeight > e.clientHeight + 1) problems.push("does not fit: " + name);
		}
		return problems;
	})()`, width)) {
		b.t.Errorf("%s: %s", where, p)
	}
}

func (b *Browser) Do(steps ...chromedp.Action[chromedp.Void]) {
	b.t.Helper()
	if err := chromedp.Do(b.Ctx, steps...); err != nil {
		b.t.Fatal(err)
	}
}

func Value[T any](b *Browser, script string, opts ...chromedp.EvaluateOption) T {
	b.t.Helper()
	v, err := chromedp.Run(b.Ctx, chromedp.Evaluate[T](script, opts...))
	if err != nil {
		b.t.Fatal(err)
	}
	return v
}

func Send[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		_, err := cdp.Call(ctx, t, command, params)
		return chromedp.Void{}, err
	}
}

func forcePseudoClasses(classes []string) chromedp.Action[chromedp.Void] {
	if classes == nil {
		classes = []string{}
	}
	return func(ctx context.Context, t *chromedp.Target) (done chromedp.Void, err error) {
		// chromedp reads the document itself after each page load, which makes all earlier node
		// ids invalid. Only the nodes that it knows are safe to use.
		nodes, err := chromedp.Nodes(chromedp.CSSAll("a, button:enabled, input:enabled, select:enabled, textarea:enabled"))(ctx, t)
		if err != nil {
			return
		}
		for _, node := range nodes {
			if _, err = cdp.Call(ctx, t, css.ForcePseudoState, css.ForcePseudoStateParams{NodeID: node.NodeID, ForcedPseudoClasses: classes}); err != nil {
				return
			}
		}
		return
	}
}

func OpenPhone(t *testing.T) *Browser {
	t.Helper()
	b := Open(t)
	b.Do(chromedp.EmulateViewport(PhoneWidth, 740))
	return b
}

func (b *Browser) ExpectBar(where string, want ...string) {
	b.t.Helper()
	got := Value[struct {
		Top   float64
		Texts []string
	}](b, `(() => {
		const bar = document.querySelector("body > header");
		if (!bar) return { top: -1, texts: [] };
		return { top: bar.getBoundingClientRect().top, texts: bar.innerText.split("\n").map(s => s.trim()).filter(Boolean) };
	})()`)
	if got.Top != 0 || strings.Join(got.Texts, "|") != strings.Join(want, "|") {
		b.t.Errorf("%s: the bar starts at %v and shows %q, want %q at the top", where, got.Top, got.Texts, want)
	}
}

func (b *Browser) LogOut() *url.URL {
	b.t.Helper()
	return b.ViaWorkOS("body > header button", `form[action="/login"]`, func(asked *url.URL) string {
		return asked.Query().Get("return_to")
	})
}

func (b *Browser) ViaWorkOS(click, arrived string, answer func(asked *url.URL) string) *url.URL {
	b.t.Helper()
	return b.ThroughWorkOS(click, arrived, func(asked *url.URL) (string, string) { return answer(asked), "" })
}

func (b *Browser) ThroughWorkOS(click, arrived string, answer func(asked *url.URL) (sendTo, page string)) (first *url.URL) {
	b.t.Helper()
	b.Do(Send(fetch.Enable, fetch.EnableParams{Patterns: []*fetch.RequestPattern{{URLPattern: "https://api.workos.com/*"}, {URLPattern: "https://*.authkit.app/*"}}}))
	requests := chromedp.Events(b.Ctx, fetch.RequestPaused)
	b.Do(chromedp.Click(chromedp.CSS(click)))
	for request, err := range requests {
		if err != nil {
			b.t.Fatalf("WorkOS was not asked: %v", err)
		}
		asked, err := url.Parse(request.Request.URL)
		if err != nil {
			b.t.Fatal(err)
		}
		if first == nil {
			first = asked
		}
		sendTo, page := answer(asked)
		response := fetch.FulfillRequestParams{RequestID: request.RequestID, ResponseCode: 302, ResponseHeaders: []*fetch.HeaderEntry{{Name: "Location", Value: sendTo}}}
		if page != "" {
			response.ResponseCode = 200
			response.ResponseHeaders = []*fetch.HeaderEntry{{Name: "Content-Type", Value: "text/html"}}
			response.Body = []byte(page)
		}
		b.Do(Send(fetch.FulfillRequest, response))
		if page != "" || strings.HasPrefix(sendTo, b.URL) {
			b.Do(chromedp.WaitVisible(chromedp.CSS(arrived)))
			return first
		}
	}
	b.t.Fatal("WorkOS was not asked")
	return nil
}

// Alter keeps the headers of the answer, as if somebody had smuggled something into the app.
func (b *Browser) Alter(path string, change func(body string) string) {
	b.t.Helper()
	b.Do(Send(fetch.Enable, fetch.EnableParams{Patterns: []*fetch.RequestPattern{{URLPattern: b.URL + path, RequestStage: fetch.RequestStageResponse}}}))
	requests := chromedp.Events(b.Ctx, fetch.RequestPaused)
	go func() {
		for request, err := range requests {
			if err != nil {
				return
			}
			if err := b.alter(request, change); err != nil {
				b.t.Errorf("change %s: %v", path, err)
				return
			}
		}
	}()
}

func (b *Browser) alter(request fetch.EventRequestPaused, change func(string) string) error {
	got, err := chromedp.Run(b.Ctx, chromedp.Action[fetch.GetResponseBodyResult](func(ctx context.Context, t *chromedp.Target) (fetch.GetResponseBodyResult, error) {
		return cdp.Call(ctx, t, fetch.GetResponseBody, fetch.GetResponseBodyParams{RequestID: request.RequestID})
	}))
	if err != nil {
		return err
	}
	return chromedp.Do(b.Ctx, Send(fetch.FulfillRequest, fetch.FulfillRequestParams{
		RequestID:       request.RequestID,
		ResponseCode:    request.ResponseStatusCode,
		ResponseHeaders: request.ResponseHeaders,
		Body:            []byte(change(string(got.Body))),
	}))
}

func (b *Browser) Visit(path string) {
	b.t.Helper()
	b.Do(chromedp.Navigate(b.URL + path))
}

func (b *Browser) ClickLogIn(arrived string) {
	b.t.Helper()
	b.ViaWorkOS(`form[action="/login"] button`, arrived, func(asked *url.URL) string {
		return asked.Query().Get("redirect_uri") + "?" + url.Values{"code": {"code"}, "state": {asked.Query().Get("state")}}.Encode()
	})
}

func (b *Browser) ExpectAt(path string) {
	b.t.Helper()
	if at := Value[string](b, `location.href`); at != b.URL+path {
		b.t.Errorf("I am on %s, want %s", at, path)
	}
}

func (b *Browser) ExpectLoginPage(where string) {
	b.t.Helper()
	if !Value[bool](b, `document.querySelector("form[action='/login'] button")?.innerText === "Log in" && !document.querySelector("header, .mode, .data")`) {
		b.t.Errorf("%s: this is not the login page: %s", where, Value[string](b, `document.body.innerText.slice(0, 200)`))
	}
}
