// Package testkit starts the app with a real browser and a stub instead of WorkOS. Only tests use it.
package testkit

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strings"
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
	"github.com/titaniumcoder/pocket-cfo/internal/login"
)

//go:embed testdata/axe.min.js
var axe string

//go:embed testdata/measure.js
var measure string

// PhoneWidth is the width of a small phone.
const PhoneWidth = 360

// Browser is a Chrome with its own running app.
type Browser struct {
	t      *testing.T
	Ctx    context.Context
	URL    string // Where the app is.
	workos *workosStub
	later  *atomic.Int64 // How far the app's clock is ahead.
}

// Ada is the WorkOS user who logs in, unless a test needs another one.
var Ada = map[string]any{"id": "user_01TEST", "email": "ada.with.a.long.address@example.com", "first_name": "Ada", "last_name": "Dunn"}

// Open starts the app and a browser.
func Open(t *testing.T) *Browser {
	t.Helper()
	return OpenAs(t, Ada)
}

// OpenAs is Open with another user. Whoever logs in there is the given WorkOS user.
func OpenAs(t *testing.T, user map[string]any) *Browser {
	t.Helper()
	stub, later := &workosStub{user: user}, &atomic.Int64{}
	server := httptest.NewUnstartedServer(nil)
	address := "http://" + server.Listener.Addr().String()
	handler, err := app.New(login.Config{
		ClientID: "client_test",
		APIKey:   "key_test",
		BaseURL:  address,
		Client:   &http.Client{Transport: stub},
		Now:      func() time.Time { return time.Now().Add(time.Duration(later.Load())) },
	})
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = handler
	server.Start()
	t.Cleanup(server.Close)

	options := chromedp.DefaultExecAllocatorOptions[:]
	// On GitHub there is also a Chromium, which may not use its sandbox and does not start.
	if chrome, err := exec.LookPath("google-chrome"); err == nil {
		options = append(options, chromedp.ExecPath(chrome))
	}
	ctx, cancel := chromedp.NewExecAllocator(t.Context(), options...)
	t.Cleanup(cancel)
	ctx, cancel = chromedp.NewContext(ctx)
	t.Cleanup(cancel)
	// The first call starts the browser and must not have a time limit.
	if err := chromedp.Do(ctx); err != nil {
		t.Fatalf("start Chrome: %v", err)
	}
	ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
	t.Cleanup(cancel)
	return &Browser{t: t, Ctx: ctx, URL: address, workos: stub, later: later}
}

// SetClockAhead lets the app think that it is later than it is.
func (b *Browser) SetClockAhead(by time.Duration) {
	b.later.Store(int64(by))
}

// SetWorkOSRefuses decides whether WorkOS refuses every login.
func (b *Browser) SetWorkOSRefuses(refuses bool) {
	b.workos.refuses.Store(refuses)
}

// LogIn goes through the app's login. Only the visit to the WorkOS page is left out.
func (b *Browser) LogIn() {
	b.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		b.t.Fatal(err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Post(b.URL+"/login", "", nil)
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	to, err := res.Location()
	if err != nil {
		b.t.Fatal(err)
	}
	res, err = client.Get(b.URL + "/auth/callback?" + url.Values{"code": {"code"}, "state": {to.Query().Get("state")}}.Encode())
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Name == "session" {
			b.Do(Send(network.SetCookie, network.SetCookieParams{Name: c.Name, Value: c.Value, URL: b.URL}))
			return
		}
	}
	b.t.Fatalf("login failed: %s", res.Status)
}

// Open opens a page in light or dark mode.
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

// ExpectText checks that the page shows text.
func (b *Browser) ExpectText(text string) {
	b.t.Helper()
	if all := Value[string](b, `document.body.innerText`); !strings.Contains(all, text) {
		b.t.Fatalf("page does not show %q but:\n%s", text, all)
	}
}

// ExpectReadable measures the page as it is, and again with every link and button hovered,
// pressed and reached by keyboard.
func (b *Browser) ExpectReadable(where string) {
	b.t.Helper()
	const look = `[...document.querySelectorAll("a, button")].map(e => { const s = getComputedStyle(e); return s.color + s.backgroundColor + s.outline }).join()`
	normal := Value[string](b, look)
	for _, state := range []struct {
		name    string
		classes []string
	}{
		{"normal", nil},
		{"hovered", []string{"hover"}},
		{"pressed", []string{"hover", "active"}},
		{"keyboard", []string{"focus", "focus-visible"}},
	} {
		b.Do(force(state.classes))
		Value[bool](b, `document.body.offsetWidth, document.getAnimations().forEach(a => a.finish()), true`)
		if state.classes != nil && Value[string](b, look) == normal {
			b.t.Fatalf("%s: nothing looks different when %s", where, state.name)
		}
		got := Value[struct {
			Problems            []string
			Texts, Edges, Rings int
		}](b, fmt.Sprintf("(%s)(%t)", measure, state.name == "keyboard"))
		for _, p := range got.Problems {
			b.t.Errorf("%s, %s: %s", where, state.name, p)
		}
		if got.Texts == 0 || got.Edges == 0 || state.name == "keyboard" && got.Rings == 0 {
			b.t.Errorf("%s, %s: nothing was measured: %+v", where, state.name, got)
		}
	}
	b.Do(force(nil))
}

// ExpectAccessible runs axe-core with all rules it has switched on.
func (b *Browser) ExpectAccessible(where string) {
	b.t.Helper()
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

// ExpectKeyboard checks that the Tab key reaches everything, and that one sees where it is.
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

// ExpectNothingCutOff needs a page with text at 200 %.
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

// Do runs the steps, one after the other.
func (b *Browser) Do(steps ...chromedp.Action[chromedp.Void]) {
	b.t.Helper()
	if err := chromedp.Do(b.Ctx, steps...); err != nil {
		b.t.Fatal(err)
	}
}

// Value runs a script in the page and returns its result.
func Value[T any](b *Browser, script string, opts ...chromedp.EvaluateOption) T {
	b.t.Helper()
	v, err := chromedp.Run(b.Ctx, chromedp.Evaluate[T](script, opts...))
	if err != nil {
		b.t.Fatal(err)
	}
	return v
}

// Send makes a step out of a command to Chrome.
func Send[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		_, err := cdp.Call(ctx, t, command, params)
		return chromedp.Void{}, err
	}
}

// force puts every link and button into a state such as hover.
func force(classes []string) chromedp.Action[chromedp.Void] {
	if classes == nil {
		classes = []string{}
	}
	return func(ctx context.Context, t *chromedp.Target) (done chromedp.Void, err error) {
		// chromedp reads the document itself after each page load, which makes all earlier node
		// ids invalid. Only the nodes that it knows are safe to use.
		nodes, err := chromedp.Nodes(chromedp.CSSAll("a, button:enabled"))(ctx, t)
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

// OpenPhone is Open with a screen as narrow as a phone.
func OpenPhone(t *testing.T) *Browser {
	t.Helper()
	b := Open(t)
	b.Do(chromedp.EmulateViewport(PhoneWidth, 740))
	return b
}

// ExpectBar checks what the bar shows, and that it is at the top of the page.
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

// LogOut clicks "Log out" and answers in place of WorkOS, which sends the browser back to the
// app. It returns the address that WorkOS was asked for.
func (b *Browser) LogOut() *url.URL {
	b.t.Helper()
	return b.ViaWorkOS("body > header button", `form[action="/login"]`, func(asked *url.URL) string {
		return asked.Query().Get("return_to")
	})
}

// ViaWorkOS clicks something that leads to WorkOS and sends the browser to the answer instead. It
// waits until the page there shows arrived, and returns the address that WorkOS was asked for.
func (b *Browser) ViaWorkOS(click, arrived string, answer func(asked *url.URL) string) *url.URL {
	b.t.Helper()
	b.Do(Send(fetch.Enable, fetch.EnableParams{Patterns: []*fetch.RequestPattern{{URLPattern: "https://api.workos.com/*"}}}))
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
		b.Do(
			Send(fetch.FulfillRequest, fetch.FulfillRequestParams{
				RequestID:       request.RequestID,
				ResponseCode:    302,
				ResponseHeaders: []*fetch.HeaderEntry{{Name: "Location", Value: answer(asked)}},
			}),
			chromedp.WaitVisible(chromedp.CSS(arrived)),
		)
		return asked
	}
	b.t.Fatal("WorkOS was not asked")
	return nil
}

// Visit opens a page without checking anything on it.
func (b *Browser) Visit(path string) {
	b.t.Helper()
	b.Do(chromedp.Navigate(b.URL + path))
}

// ClickLogIn clicks "Log in" and answers in place of WorkOS.
func (b *Browser) ClickLogIn(arrived string) {
	b.t.Helper()
	b.ViaWorkOS(`form[action="/login"] button`, arrived, func(asked *url.URL) string {
		return asked.Query().Get("redirect_uri") + "?" + url.Values{"code": {"code"}, "state": {asked.Query().Get("state")}}.Encode()
	})
}

// ExpectAt checks the address.
func (b *Browser) ExpectAt(path string) {
	b.t.Helper()
	if at := Value[string](b, `location.href`); at != b.URL+path {
		b.t.Errorf("I am on %s, want %s", at, path)
	}
}

// ExpectLoginPage checks that there is the login, and nothing that needs one.
func (b *Browser) ExpectLoginPage(where string) {
	b.t.Helper()
	if !Value[bool](b, `document.querySelector("form[action='/login'] button")?.innerText === "Log in" && !document.querySelector("header, .mode, .data")`) {
		b.t.Errorf("%s: this is not the login page: %s", where, Value[string](b, `document.body.innerText.slice(0, 200)`))
	}
}
