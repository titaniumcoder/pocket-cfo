package app_test

import (
	"context"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/accessibility"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/specs/pages.md and auth.md. Each test has the title of its case.

func TestLayout(t *testing.T) {
	t.Run("Every page after the login has the top bar", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		for _, path := range []string{"/", "/components"} {
			b.Open(path, "light")
			b.ExpectBar(path, "Pocket CFO", "AD", "Log out")
		}
		phone := testkit.OpenPhone(t)
		phone.LogIn()
		for _, path := range []string{"/", "/components"} {
			phone.Open(path, "light")
			phone.ExpectBar(path+" on a phone", "Pocket CFO", "AD")
			if !testkit.Value[bool](phone, `(() => { const r = document.querySelector("body > header button svg").getBoundingClientRect(); return r.width > 0 && r.height > 0 })()`) {
				t.Errorf("%s on a phone: the icon to log out is missing", path)
			}
		}
	})

	t.Run("The product name leads to the start", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/components", "light")
		testkit.Value[bool](b, `[...document.querySelectorAll("body > header a")].find(a => a.innerText.trim() === "Pocket CFO").id = "name", true`)
		b.Do(
			chromedp.Click(chromedp.CSS("#name")),
			chromedp.WaitNotPresent(chromedp.CSS(".mode")),
		)
		b.ExpectText("Hello Ada")
		if at := testkit.Value[string](b, `location.pathname`); at != "/" {
			t.Errorf("landed on %s", at)
		}
	})

	t.Run("I can log out from every page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		for _, path := range []string{"/", "/components", "/does/not/exist"} {
			b.LogIn()
			b.Open(path, "light")
			ended := b.LogOut()
			if got := ended.Query().Get("session_id"); ended.Path != "/user_management/sessions/logout" || got != "session_01TEST" {
				t.Errorf("%s: WorkOS was asked for %s with session %q", path, ended.Path, got)
			}
			if at := testkit.Value[string](b, `location.href`); at != b.URL+"/" {
				t.Errorf("%s: after logging out I am on %s", path, at)
			}
			b.Open("/", "light")
			b.ExpectText("Log in")
			if all := testkit.Value[string](b, `document.body.innerText`); strings.Contains(all, "Hello") {
				t.Errorf("%s: still logged in", path)
			}
		}
	})

	t.Run("The login page has no top bar", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Open("/", "light")
		b.ExpectText("Log in")
		if testkit.Value[bool](b, `document.querySelector("header, .initials, [action='/logout']") !== null || document.body.textContent.includes("Log out")`) {
			t.Error("the login page shows the top bar or parts of it")
		}
		if n := testkit.Value[int](b, `[...document.body.children].filter(e => e.tagName !== "MAIN" && e.checkVisibility()).length + document.querySelectorAll("main > *").length`); n != 1 {
			t.Errorf("the login page shows %d things, not only the card", n)
		}
	})

	t.Run("Someone without a name has an initial too", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenAs(t, map[string]any{"id": "user_02TEST", "email": "ada@example.com", "first_name": nil, "last_name": nil})
		b.LogIn()
		b.Open("/", "light")
		b.ExpectBar("home page", "Pocket CFO", "A", "Log out")
	})

	t.Run(`On the phone, "Log out" is only an icon, and the text appears as a tooltip`, func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenPhone(t)
		b.LogIn()
		b.Open("/", "light")
		expect := func(when string, text bool) {
			t.Helper()
			if !testkit.Value[bool](b, `(() => { const r = document.querySelector("body > header button svg").getBoundingClientRect(); return r.width > 0 && r.height > 0 })()`) {
				t.Errorf("%s: the icon is missing", when)
			}
			if got := testkit.Value[bool](b, `document.querySelector("body > header").innerText.includes("Log out")`); got != text {
				t.Errorf("%s: text shown: %v, want %v", when, got, text)
			}
		}
		expect("at first", false)
		at := testkit.Value[struct{ X, Y float64 }](b, `(() => { const r = document.querySelector("body > header button").getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
		b.Do(chromedp.MouseEvent("mouseMoved", at.X, at.Y))
		expect("pointing at it", true)
		b.Do(chromedp.MouseEvent("mouseMoved", 5, 500))
		expect("pointing elsewhere", false)
		for range 2 { // the product name, then the button
			b.Do(chromedp.KeyEvent(kb.Tab))
		}
		expect("reached by keyboard", true)
		b.Do(chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(chromedp.ModifierShift)))
		expect("left by keyboard", false)
	})

	t.Run(`A screen reader says "Log out" on the phone too`, func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenPhone(t)
		b.LogIn()
		b.Open("/", "light")
		nodes, err := chromedp.Run(b.Ctx, chromedp.Nodes(chromedp.CSS("body > header button")))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := chromedp.Run(b.Ctx, chromedp.Action[accessibility.GetPartialAXTreeResult](func(ctx context.Context, target *chromedp.Target) (accessibility.GetPartialAXTreeResult, error) {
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
		b := testkit.OpenPhone(t)
		check := func(path string) {
			t.Helper()
			for _, mode := range []string{"light", "dark"} {
				b.Open(path, mode)
				b.ExpectAccessible(path + " on a phone in " + mode + " mode")
			}
		}
		check("/")
		b.ExpectText("Log in")
		b.LogIn()
		check("/")
		b.ExpectText("Hello Ada")
		check("/components")
	})
}
