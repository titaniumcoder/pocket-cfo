package main

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/accessibility"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// The test spec is in docs/plans/page-layout.md. Each test has the title of its case.

func TestLayout(t *testing.T) {
	t.Run("Every page after the login has the top bar", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		for _, path := range []string{"/", "/components"} {
			b.open(path, "light")
			b.expectBar(path, "Pocket CFO", "AD", "Log out")
		}
	})

	t.Run("The product name leads to the start", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.open("/components", "light")
		value[bool](b, `[...document.querySelectorAll("body > header a")].find(a => a.innerText.trim() === "Pocket CFO").id = "name", true`)
		b.do(
			chromedp.Click(chromedp.CSS("#name")),
			chromedp.WaitNotPresent(chromedp.CSS(".mode")),
		)
		b.expectText("Hello Ada")
		if at := value[string](b, `location.pathname`); at != "/" {
			t.Errorf("landed on %s", at)
		}
	})

	t.Run("I can log out from every page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, path := range []string{"/", "/components"} {
			b.logIn()
			b.open(path, "light")
			ended := b.logOut()
			if got := ended.Query().Get("session_id"); ended.Path != "/user_management/sessions/logout" || got != "session_01TEST" {
				t.Errorf("%s: WorkOS was asked for %s with session %q", path, ended.Path, got)
			}
			if at := value[string](b, `location.href`); at != b.server.URL+"/" {
				t.Errorf("%s: after logging out I am on %s", path, at)
			}
			b.open("/", "light")
			b.expectText("Log in")
			if all := value[string](b, `document.body.innerText`); strings.Contains(all, "Hello") {
				t.Errorf("%s: still logged in", path)
			}
		}
	})

	t.Run("The login page has no top bar", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.open("/", "light")
		b.expectText("Log in")
		if value[bool](b, `document.querySelector("header, .initials, [action='/logout']") !== null || document.body.textContent.includes("Log out")`) {
			t.Error("the login page shows the top bar or parts of it")
		}
		if n := value[int](b, `[...document.body.children].filter(e => e.tagName !== "MAIN" && e.checkVisibility()).length + document.querySelectorAll("main > *").length`); n != 1 {
			t.Errorf("the login page shows %d things, not only the card", n)
		}
	})

	t.Run("Someone without a name has an initial too", func(t *testing.T) {
		t.Parallel()
		b := openBrowserAs(t, map[string]any{"id": "user_02TEST", "email": "ada@example.com", "first_name": nil, "last_name": nil})
		b.logIn()
		b.open("/", "light")
		b.expectBar("home page", "Pocket CFO", "A", "Log out")
	})

	t.Run(`On the phone, "Log out" is only an icon, and the text appears as a tooltip`, func(t *testing.T) {
		t.Parallel()
		b := openPhone(t)
		b.logIn()
		b.open("/", "light")
		expect := func(when string, text bool) {
			t.Helper()
			if !value[bool](b, `(() => { const r = document.querySelector("body > header button svg").getBoundingClientRect(); return r.width > 0 && r.height > 0 })()`) {
				t.Errorf("%s: the icon is missing", when)
			}
			if got := value[bool](b, `document.querySelector("body > header").innerText.includes("Log out")`); got != text {
				t.Errorf("%s: text shown: %v, want %v", when, got, text)
			}
		}
		expect("at first", false)
		at := value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector("body > header button").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.do(chromedp.MouseEvent("mouseMoved", at.X, at.Y))
		expect("pointing at it", true)
		b.do(chromedp.MouseEvent("mouseMoved", 5, 500))
		expect("pointing elsewhere", false)
		for range 2 { // the product name, then the button
			b.do(chromedp.KeyEvent(kb.Tab))
		}
		expect("reached by keyboard", true)
		b.do(chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(chromedp.ModifierShift)))
		expect("left by keyboard", false)
	})

	t.Run(`A screen reader says "Log out" on the phone too`, func(t *testing.T) {
		t.Parallel()
		b := openPhone(t)
		b.logIn()
		b.open("/", "light")
		nodes, err := chromedp.Run(b.ctx, chromedp.Nodes(chromedp.CSS("body > header button")))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := chromedp.Run(b.ctx, chromedp.Action[accessibility.GetPartialAXTreeResult](func(ctx context.Context, target *chromedp.Target) (accessibility.GetPartialAXTreeResult, error) {
			return cdp.Call(ctx, target, accessibility.GetPartialAXTree, accessibility.GetPartialAXTreeParams{BackendNodeID: nodes[0].BackendNodeID})
		}))
		if err != nil {
			t.Fatal(err)
		}
		button := tree.Nodes[0]
		if button.Ignored || string(button.Role.Value) != `"button"` || string(button.Name.Value) != `"Log out"` {
			t.Errorf("announced as role %s, name %s, skipped: %v", button.Role.Value, button.Name.Value, button.Ignored)
		}
	})

	t.Run("The automatic accessibility check also runs at phone width", func(t *testing.T) {
		t.Parallel()
		b := openPhone(t)
		check := func(path string) {
			t.Helper()
			for _, mode := range []string{"light", "dark"} {
				b.open(path, mode)
				b.expectAccessible(path + " on a phone in " + mode + " mode")
			}
		}
		check("/")
		b.expectText("Log in")
		b.logIn()
		check("/")
		b.expectText("Hello Ada")
		check("/components")
	})
}

// openPhone is openBrowser with a screen as narrow as a phone.
func openPhone(t *testing.T) *browser {
	t.Helper()
	b := openBrowser(t)
	b.do(chromedp.EmulateViewport(phoneWidth, 740))
	return b
}

// expectBar checks what the bar shows, and that it is at the top of the page.
func (b *browser) expectBar(where string, want ...string) {
	b.t.Helper()
	got := value[struct {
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

// logOut clicks "Log out" and answers in place of WorkOS, which sends the browser back to the
// app. It returns the address that WorkOS was asked for.
func (b *browser) logOut() *url.URL {
	b.t.Helper()
	return b.viaWorkOS("body > header button", `form[action="/login"]`, func(asked *url.URL) string {
		return asked.Query().Get("return_to")
	})
}

// viaWorkOS clicks something that leads to WorkOS and sends the browser to the answer instead. It
// waits until the page there shows arrived, and returns the address that WorkOS was asked for.
func (b *browser) viaWorkOS(click, arrived string, answer func(asked *url.URL) string) *url.URL {
	b.t.Helper()
	b.do(send(fetch.Enable, fetch.EnableParams{Patterns: []*fetch.RequestPattern{{URLPattern: "https://api.workos.com/*"}}}))
	requests := chromedp.Events(b.ctx, fetch.RequestPaused)
	b.do(chromedp.Click(chromedp.CSS(click)))
	for request, err := range requests {
		if err != nil {
			b.t.Fatalf("WorkOS was not asked: %v", err)
		}
		asked, err := url.Parse(request.Request.URL)
		if err != nil {
			b.t.Fatal(err)
		}
		b.do(
			send(fetch.FulfillRequest, fetch.FulfillRequestParams{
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
