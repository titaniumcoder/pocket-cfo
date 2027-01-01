package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

//go:embed testdata/axe.min.js
var axe string

//go:embed testdata/measure.js
var measure string

// The test spec is in docs/plans/stylesheet.md. Each test has the title of its case.

func TestLook(t *testing.T) {
	t.Run("Everything on the component page is readable", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		for _, mode := range []string{"light", "dark"} {
			b.open("/components", mode)
			b.expectReadable("component page, system in " + mode + " mode")
		}
		// Some parts look different on a phone.
		b.do(chromedp.EmulateViewport(phoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch))
		for _, mode := range []string{"light", "dark"} {
			b.open("/components", mode)
			b.expectReadable("component page on a phone, system in " + mode + " mode")
		}
	})

	t.Run("The component page is accessible", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		for _, mode := range []string{"light", "dark"} {
			b.open("/components", mode)
			b.expectAccessible("component page, system in " + mode + " mode")
		}
	})

	t.Run("The app's own pages are readable and accessible too", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		both := func(name, text string) {
			for _, mode := range []string{"light", "dark"} {
				b.open("/", mode)
				b.expectText(text)
				b.expectReadable(name + " in " + mode + " mode")
				b.expectAccessible(name + " in " + mode + " mode")
			}
		}
		both("login page", "Log in")
		b.logIn()
		both("home page", "Hello Ada")
	})

	t.Run("Without login, the component page does not open", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.do(chromedp.Navigate(b.server.URL + "/components"))
		b.expectText("Log in")
		if value[bool](b, `document.body.innerText.includes("Components") || document.querySelector(".mode") !== null`) {
			t.Error("the component page is shown without login")
		}
	})

	t.Run("The component page shows light and dark, whatever the system setting is", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		// How bright the background and the text of both parts are, from 0 to 765.
		type part struct {
			Title, Colours   string
			Background, Text int
		}
		look := func(system string) []part {
			b.open("/components", system)
			return value[[]part](b, `[...document.querySelectorAll(".mode")].filter(e => e.checkVisibility()).map(e => {
				const s = getComputedStyle(e), sum = c => c.match(/\d+/g).slice(0, 3).reduce((a, n) => a + +n, 0);
				return {
					title: e.querySelector("h2").textContent, background: sum(s.backgroundColor), text: sum(s.color),
					colours: [e, ...e.querySelectorAll("*")].map(x => { const s = getComputedStyle(x); return s.color + s.backgroundColor + s.borderColor + s.fill }).join(),
				};
			})`)
		}
		light, dark := look("light"), look("dark")
		if len(light) != 2 || light[0].Title != "Light mode" || light[1].Title != "Dark mode" {
			t.Fatalf("expected a light and a dark part, got %d parts", len(light))
		}
		if light[0].Background < 600 || light[0].Text > 200 {
			t.Errorf("the light part is not light: background %d, text %d", light[0].Background, light[0].Text)
		}
		if light[1].Background > 200 || light[1].Text < 600 {
			t.Errorf("the dark part is not dark: background %d, text %d", light[1].Background, light[1].Text)
		}
		if !slices.Equal(light, dark) {
			t.Error("the parts change with the system setting")
		}
	})

	t.Run("The login page with an error message is readable and accessible too", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, mode := range []string{"light", "dark"} {
			// A login that was not started in this browser is refused.
			b.open("/auth/callback", mode)
			b.expectText("This login has expired. Please log in again.")
			b.expectReadable("login page with error in " + mode + " mode")
			b.expectAccessible("login page with error in " + mode + " mode")
		}
	})

	t.Run("Everything can be used by keyboard", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.open("/", "light")
		b.expectKeyboard("login page")
		b.logIn()
		b.open("/", "light")
		b.expectKeyboard("home page")
		b.open("/components", "light")
		b.expectKeyboard("component page")
	})

	t.Run("Large text breaks nothing", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.do(
			chromedp.EmulateViewport(phoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch),
			send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
		)
		b.open("/", "light")
		b.expectNothingCutOff("login page", phoneWidth)
		b.logIn()
		b.open("/", "light")
		b.expectNothingCutOff("home page", phoneWidth)
		b.open("/components", "light")
		b.expectNothingCutOff("component page", phoneWidth)
	})

	t.Run("No fixed distances", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.open("/", "light")
		address := value[string](b, `document.querySelector("link[rel=stylesheet]").href`)
		res, err := http.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		text, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("read stylesheet: %s, %v", res.Status, err)
		}
		comments := regexp.MustCompile(`(?s)/\*.*?\*/`)
		variables := regexp.MustCompile(`--[\w-]+\s*:[^;}]*[;}]`)
		sizes := regexp.MustCompile(`(?i)[^;{}]*[\s(:,+*/-]\d*\.?\d+(px|r?em|r?lh|r?ch|r?ex|r?cap|r?ic|[sdl]?v(w|h|i|b|min|max)|cq(w|h|i|b|min|max)|cm|mm|q|in|pt|pc)\b[^;{}]*`)
		rest := comments.ReplaceAllString(string(text), "")
		if !sizes.MatchString(rest) {
			t.Fatal("the check finds no sizes at all, not even in the variables")
		}
		design, err := os.ReadFile("DESIGN.md")
		if err != nil {
			t.Fatal(err)
		}
		line := regexp.MustCompile(`(?m)^- Mobile-first breakpoints at .*$`).Find(design)
		breakpoints := regexp.MustCompile(`[\d.]+rem\b`).FindAllString(string(line), -1)
		if len(breakpoints) == 0 {
			t.Fatal("DESIGN.md names no breakpoints")
		}
		// Only a condition such as (width < 37.5rem) is allowed, and only with a named width.
		rest = regexp.MustCompile(`\(width (?:<|>=) ([\d.]+rem)\)`).ReplaceAllStringFunc(rest, func(condition string) string {
			if slices.Contains(breakpoints, strings.Trim(strings.Fields(condition)[2], ")")) {
				return ""
			}
			return condition
		})
		for _, found := range sizes.FindAllString(variables.ReplaceAllString(rest, ""), -1) {
			t.Errorf("fixed size outside a variable: %s", strings.TrimSpace(found))
		}
	})
}

const phoneWidth = 360

type browser struct {
	t      *testing.T
	ctx    context.Context
	server *httptest.Server
	workos *workos
	later  *atomic.Int64 // How far the app's clock is ahead.
}

var ada = map[string]any{"id": "user_01TEST", "email": "ada.with.a.long.address@example.com", "first_name": "Ada", "last_name": "Dunn"}

func openBrowser(t *testing.T) *browser {
	t.Helper()
	return openBrowserAs(t, ada)
}

// openBrowserAs starts the app and a browser. Whoever logs in there is the given WorkOS user.
func openBrowserAs(t *testing.T, user map[string]any) *browser {
	t.Helper()
	a, err := newApp("client_test", "key_test", "http://app.test")
	if err != nil {
		t.Fatal(err)
	}
	fake, later := &workos{user: user}, &atomic.Int64{}
	a.client = &http.Client{Transport: fake}
	a.now = func() time.Time { return time.Now().Add(time.Duration(later.Load())) }
	server := httptest.NewServer(a.routes())
	a.baseURL = server.URL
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
	return &browser{t: t, ctx: ctx, server: server, workos: fake, later: later}
}

// workos answers instead of the real WorkOS.
type workos struct {
	user    map[string]any
	refuses atomic.Bool
}

func (w *workos) RoundTrip(r *http.Request) (*http.Response, error) {
	if w.refuses.Load() {
		return &http.Response{StatusCode: http.StatusBadRequest, Status: "400 Bad Request", Body: http.NoBody, Request: r}, nil
	}
	token := base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"https://api.workos.com/user_management/client_test","sub":"user_01TEST","sid":"session_01TEST","exp":1767225600}`))
	body, err := json.Marshal(map[string]any{
		"user":                  w.user,
		"authentication_method": "GoogleOAuth",
		"access_token":          "e30." + token + ".signature",
	})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
}

// logIn goes through the app's login. Only the visit to the WorkOS page is left out.
func (b *browser) logIn() {
	b.t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		b.t.Fatal(err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Post(b.server.URL+"/login", "", nil)
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	to, err := res.Location()
	if err != nil {
		b.t.Fatal(err)
	}
	res, err = client.Get(b.server.URL + "/auth/callback?" + url.Values{"code": {"code"}, "state": {to.Query().Get("state")}}.Encode())
	if err != nil {
		b.t.Fatal(err)
	}
	_ = res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Name == sessionCookie {
			b.do(send(network.SetCookie, network.SetCookieParams{Name: c.Name, Value: c.Value, URL: b.server.URL}))
			return
		}
	}
	b.t.Fatalf("login failed: %s", res.Status)
}

func (b *browser) open(path, mode string) {
	b.t.Helper()
	b.do(
		send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}}}),
		chromedp.Navigate(b.server.URL+path),
	)
	if at := value[string](b, `location.pathname`); at != path {
		b.t.Fatalf("opened %s, but landed on %s", path, at)
	}
	if !value[bool](b, `getComputedStyle(document.documentElement).getPropertyValue("--primary") !== ""`) {
		b.t.Fatalf("%s has no stylesheet", path)
	}
}

func (b *browser) expectText(text string) {
	b.t.Helper()
	if all := value[string](b, `document.body.innerText`); !strings.Contains(all, text) {
		b.t.Fatalf("page does not show %q but:\n%s", text, all)
	}
}

// expectReadable measures the page as it is, and again with every link and button hovered,
// pressed and reached by keyboard.
func (b *browser) expectReadable(where string) {
	b.t.Helper()
	const look = `[...document.querySelectorAll("a, button")].map(e => { const s = getComputedStyle(e); return s.color + s.backgroundColor + s.outline }).join()`
	normal := value[string](b, look)
	for _, state := range []struct {
		name    string
		classes []string
	}{
		{"normal", nil},
		{"hovered", []string{"hover"}},
		{"pressed", []string{"hover", "active"}},
		{"keyboard", []string{"focus", "focus-visible"}},
	} {
		b.do(force(state.classes))
		value[bool](b, `document.body.offsetWidth, document.getAnimations().forEach(a => a.finish()), true`)
		if state.classes != nil && value[string](b, look) == normal {
			b.t.Fatalf("%s: nothing looks different when %s", where, state.name)
		}
		got := value[struct {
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
	b.do(force(nil))
}

// expectAccessible runs axe-core with all rules it has switched on.
func (b *browser) expectAccessible(where string) {
	b.t.Helper()
	value[bool](b, axe+"\n;true")
	type finding struct {
		ID, Help string
		Nodes    []struct {
			HTML           string
			FailureSummary string
		}
	}
	got := value[struct{ Violations, Incomplete, Passes []finding }](b, `axe.run(document)`, chromedp.EvalAwaitPromise)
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

func (b *browser) expectKeyboard(where string) {
	b.t.Helper()
	value[bool](b, `window.controls = [...document.querySelectorAll("a[href], button:enabled, input:enabled, select:enabled, textarea:enabled, summary")],
		window.ring = e => { const s = getComputedStyle(e); return s.outlineStyle + s.outlineWidth + s.outlineColor },
		window.before = controls.map(ring), true`)
	count := value[int](b, `controls.length`)
	if count == 0 {
		b.t.Fatalf("%s has nothing to reach", where)
	}
	reached := map[int]bool{}
	for range count {
		b.do(chromedp.KeyEvent(kb.Tab))
		got := value[struct {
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
			b.t.Errorf("%s: not reached: %s", where, value[string](b, fmt.Sprintf(`controls[%d].outerHTML`, i)))
		}
	}
}

func (b *browser) expectNothingCutOff(where string, width int) {
	b.t.Helper()
	if size := value[string](b, `getComputedStyle(document.documentElement).fontSize`); size != "32px" {
		b.t.Fatalf("%s: text is %s, not 200 %%", where, size)
	}
	for _, p := range value[[]string](b, fmt.Sprintf(`(() => {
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

func (b *browser) do(steps ...chromedp.Action[chromedp.Void]) {
	b.t.Helper()
	if err := chromedp.Do(b.ctx, steps...); err != nil {
		b.t.Fatal(err)
	}
}

func value[T any](b *browser, script string, opts ...chromedp.EvaluateOption) T {
	b.t.Helper()
	v, err := chromedp.Run(b.ctx, chromedp.Evaluate[T](script, opts...))
	if err != nil {
		b.t.Fatal(err)
	}
	return v
}

func send[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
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
