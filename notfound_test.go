package main

import (
	"testing"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// The test spec is in docs/plans/not-found-page.md. Each test has the title of its case.

func TestNotFound(t *testing.T) {
	const missing = "/does/not/exist"

	t.Run("An address that does not exist shows our own page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.open(missing, "light")
		b.expectText("Page not found")
		b.expectBar(missing, "Pocket CFO", "AD", "Log out")
		if got := value[int](b, `performance.getEntriesByType("navigation")[0].responseStatus`); got != 404 {
			t.Errorf("the browser is told %d, not 404", got)
		}
	})

	t.Run("From the not found page I get back to the start", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.open(missing, "light")
		if !value[bool](b, `(() => { const a = [...document.querySelectorAll("main a")].find(a => a.innerText.trim() === "Back to the start"); if (a) a.id = "back"; return !!a })()`) {
			t.Fatal(`there is no "Back to the start"`)
		}
		b.do(
			chromedp.Click(chromedp.CSS("#back")),
			chromedp.WaitNotPresent(chromedp.CSS("#back")),
			chromedp.WaitVisible(chromedp.CSS("main")),
		)
		b.expectAt("/")
		b.expectText("Hello Ada")
	})

	t.Run("Without a login, an address that does not exist shows the login page first", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		// Nothing before the login may differ from a page that exists, apart from the address itself.
		before := func(path string) string {
			b.visit(path)
			b.expectLoginPage(path)
			b.expectAt(path)
			return value[string](b, `(() => {
				const to = document.querySelector("[name=to]");
				if (to.value !== location.pathname) return "leads to " + to.value;
				to.value = "";
				return performance.getEntriesByType("navigation")[0].responseStatus + document.documentElement.outerHTML.replace(location.pathname, "");
			})()`)
		}
		if exists, not := before("/components"), before(missing); exists != not {
			t.Errorf("the two can be told apart:\n%s\n%s", exists, not)
		}
		b.visit(missing)
		b.clickLogIn("body > header")
		b.expectAt(missing)
		b.expectText("Page not found")
	})

	t.Run("The not found page is readable, accessible and usable by keyboard", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *browser{"desktop": openBrowser, "phone": openPhone} {
			b := open(t)
			b.logIn()
			for _, mode := range []string{"light", "dark"} {
				where := "not found page on a " + name + " in " + mode + " mode"
				b.open(missing, mode)
				b.expectText("Page not found")
				b.expectReadable(where)
				b.expectAccessible(where)
				b.open(missing, mode)
				b.expectKeyboard(where)
			}
		}
		for name, width := range map[string]int{"desktop": 1280, "phone": phoneWidth} {
			b := openBrowser(t)
			b.do(
				chromedp.EmulateViewport(int64(width), 740),
				send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
			)
			b.logIn()
			for _, mode := range []string{"light", "dark"} {
				b.open(missing, mode)
				b.expectText("Page not found")
				b.expectNothingCutOff("not found page on a "+name+" in "+mode+" mode", width)
			}
		}
	})

	t.Run("The not found page fits on the screen without scrolling", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *browser{"desktop": openBrowser, "phone": openPhone} {
			b := open(t)
			b.logIn()
			b.open(missing, "light")
			b.expectText("Page not found")
			if got := value[string](b, `(() => { const e = document.documentElement; return e.scrollHeight > e.clientHeight || e.scrollWidth > e.clientWidth ? e.scrollWidth + "x" + e.scrollHeight + " on " + e.clientWidth + "x" + e.clientHeight : "" })()`); got != "" {
				t.Errorf("%s: the page does not fit: %s", name, got)
			}
		}
	})

	t.Run("A form sent to an address that does not accept one shows the not found page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.visit("/")
		value[bool](b, `(() => {
			const form = document.createElement("form");
			form.id = "wrong"; form.method = "post"; form.action = "/components";
			form.append(Object.assign(document.createElement("button"), { textContent: "Save" }));
			document.querySelector("main").prepend(form);
			return true;
		})()`)
		b.do(chromedp.Click(chromedp.CSS("#wrong button")), chromedp.WaitNotPresent(chromedp.CSS("#wrong")), chromedp.WaitVisible(chromedp.CSS("main")))
		b.expectAt("/components")
		b.expectText("Page not found")
		b.expectBar("after the form", "Pocket CFO", "AD", "Log out")
	})

	t.Run("When I am logged in and open /login, I am on the start page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.visit("/login")
		b.expectAt("/")
		b.expectText("Hello Ada")
		b.expectText(ada["email"].(string))
		if value[bool](b, `document.body.innerText.includes("Page not found") || document.querySelector("form[action='/login']") !== null`) {
			t.Error(`"Page not found" or the login page is shown`)
		}
	})
}
