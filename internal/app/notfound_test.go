package app_test

import (
	"testing"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/specs/pages.md and auth.md. Each test has the title of its case.

func TestNotFound(t *testing.T) {
	const missing = "/does/not/exist"

	t.Run("An address that does not exist shows our own page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Open(missing, "light")
		b.ExpectText("Page not found")
		b.ExpectBar(missing, "Pocket CFO", "AD", "Log out")
		if got := testkit.Value[int](b, `performance.getEntriesByType("navigation")[0].responseStatus`); got != 404 {
			t.Errorf("the browser is told %d, not 404", got)
		}
	})

	t.Run("From the not found page I get back to the start", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Open(missing, "light")
		if !testkit.Value[bool](b, `(() => { const a = [...document.querySelectorAll("main a")].find(a => a.innerText.trim() === "Back to the start"); if (a) a.id = "back"; return !!a })()`) {
			t.Fatal(`there is no "Back to the start"`)
		}
		b.Do(
			chromedp.Click(chromedp.CSS("#back")),
			chromedp.WaitNotPresent(chromedp.CSS("#back")),
			chromedp.WaitVisible(chromedp.CSS("main")),
		)
		b.ExpectAt("/")
		b.ExpectText("Hello Ada")
	})

	t.Run("Without a login, an address that does not exist shows the login page first", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		// Nothing before the login may differ from a page that exists, apart from the address itself.
		before := func(path string) string {
			b.Visit(path)
			b.ExpectLoginPage(path)
			b.ExpectAt(path)
			return testkit.Value[string](b, `(() => {
				const to = document.querySelector("[name=to]");
				if (to.value !== location.pathname) return "leads to " + to.value;
				to.value = "";
				return performance.getEntriesByType("navigation")[0].responseStatus + document.documentElement.outerHTML.replace(location.pathname, "");
			})()`)
		}
		if exists, not := before("/components"), before(missing); exists != not {
			t.Errorf("the two can be told apart:\n%s\n%s", exists, not)
		}
		b.Visit(missing)
		b.ClickLogIn("body > header")
		b.ExpectAt(missing)
		b.ExpectText("Page not found")
	})

	t.Run("The not found page is readable, accessible and usable by keyboard", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *testkit.Browser{"desktop": testkit.Open, "phone": testkit.OpenPhone} {
			b := open(t)
			b.LogIn()
			for _, mode := range []string{"light", "dark"} {
				where := "not found page on a " + name + " in " + mode + " mode"
				b.Open(missing, mode)
				b.ExpectText("Page not found")
				b.ExpectReadable(where)
				b.ExpectAccessible(where)
				b.Open(missing, mode)
				b.ExpectKeyboard(where)
			}
		}
		for name, width := range map[string]int{"desktop": 1280, "phone": testkit.PhoneWidth} {
			b := testkit.Open(t)
			b.Do(
				chromedp.EmulateViewport(int64(width), 740),
				testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
			)
			b.LogIn()
			for _, mode := range []string{"light", "dark"} {
				b.Open(missing, mode)
				b.ExpectText("Page not found")
				b.ExpectNothingCutOff("not found page on a "+name+" in "+mode+" mode", width)
			}
		}
	})

	t.Run("The not found page fits on the screen without scrolling", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *testkit.Browser{"desktop": testkit.Open, "phone": testkit.OpenPhone} {
			b := open(t)
			b.LogIn()
			b.Open(missing, "light")
			b.ExpectText("Page not found")
			if got := testkit.Value[string](b, `(() => { const e = document.documentElement; return e.scrollHeight > e.clientHeight || e.scrollWidth > e.clientWidth ? e.scrollWidth + "x" + e.scrollHeight + " on " + e.clientWidth + "x" + e.clientHeight : "" })()`); got != "" {
				t.Errorf("%s: the page does not fit: %s", name, got)
			}
		}
	})

	t.Run("A form sent to an address that does not accept one shows the not found page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Visit("/")
		testkit.Value[bool](b, `(() => {
			const form = document.createElement("form");
			form.id = "wrong"; form.method = "post"; form.action = "/components";
			form.append(Object.assign(document.createElement("button"), { textContent: "Save" }));
			document.querySelector("main").prepend(form);
			return true;
		})()`)
		b.Do(chromedp.Click(chromedp.CSS("#wrong button")), chromedp.WaitNotPresent(chromedp.CSS("#wrong")), chromedp.WaitVisible(chromedp.CSS("main")))
		b.ExpectAt("/components")
		b.ExpectText("Page not found")
		b.ExpectBar("after the form", "Pocket CFO", "AD", "Log out")
	})

	t.Run("When I am logged in and open /login, I am on the start page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Visit("/login")
		b.ExpectAt("/")
		b.ExpectText("Hello Ada")
		b.ExpectText(testkit.Ada["email"].(string))
		if testkit.Value[bool](b, `document.body.innerText.includes("Page not found") || document.querySelector("form[action='/login']") !== null`) {
			t.Error(`"Page not found" or the login page is shown`)
		}
	})
}
