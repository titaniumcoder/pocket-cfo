package ui_test

import (
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/stylesheet.md. Each test has the title of its case.

func TestLook(t *testing.T) {
	t.Run("Everything on the component page is readable", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		for _, mode := range []string{"light", "dark"} {
			b.Open("/components", mode)
			b.ExpectReadable("component page, system in " + mode + " mode")
		}
		// Some parts look different on a phone.
		b.Do(chromedp.EmulateViewport(testkit.PhoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch))
		for _, mode := range []string{"light", "dark"} {
			b.Open("/components", mode)
			b.ExpectReadable("component page on a phone, system in " + mode + " mode")
		}
	})

	t.Run("The component page is accessible", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		for _, mode := range []string{"light", "dark"} {
			b.Open("/components", mode)
			b.ExpectAccessible("component page, system in " + mode + " mode")
		}
	})

	t.Run("The app's own pages are readable and accessible too", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		both := func(name, text string) {
			for _, mode := range []string{"light", "dark"} {
				b.Open("/", mode)
				b.ExpectText(text)
				b.ExpectReadable(name + " in " + mode + " mode")
				b.ExpectAccessible(name + " in " + mode + " mode")
			}
		}
		both("login page", "Log in")
		b.LogIn()
		both("home page", "Hello Ada")
	})

	t.Run("Without login, the component page does not open", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Do(chromedp.Navigate(b.URL + "/components"))
		b.ExpectText("Log in")
		if testkit.Value[bool](b, `document.body.innerText.includes("Components") || document.querySelector(".mode") !== null`) {
			t.Error("the component page is shown without login")
		}
	})

	t.Run("The component page shows light and dark, whatever the system setting is", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		// How bright the background and the text of both parts are, from 0 to 765.
		type part struct {
			Title, Colours   string
			Background, Text int
		}
		look := func(system string) []part {
			b.Open("/components", system)
			return testkit.Value[[]part](b, `[...document.querySelectorAll(".mode")].filter(e => e.checkVisibility()).map(e => {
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
		b := testkit.Open(t)
		for _, mode := range []string{"light", "dark"} {
			// A login that was not started in this browser is refused.
			b.Open("/auth/callback", mode)
			b.ExpectText("This login has expired. Please log in again.")
			b.ExpectReadable("login page with error in " + mode + " mode")
			b.ExpectAccessible("login page with error in " + mode + " mode")
		}
	})

	t.Run("Everything can be used by keyboard", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Open("/", "light")
		b.ExpectKeyboard("login page")
		b.LogIn()
		b.Open("/", "light")
		b.ExpectKeyboard("home page")
		b.Open("/components", "light")
		b.ExpectKeyboard("component page")
	})

	t.Run("Large text breaks nothing", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Do(
			chromedp.EmulateViewport(testkit.PhoneWidth, 740, chromedp.EmulateMobile, chromedp.EmulateTouch),
			testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}),
		)
		b.Open("/", "light")
		b.ExpectNothingCutOff("login page", testkit.PhoneWidth)
		b.LogIn()
		b.Open("/", "light")
		b.ExpectNothingCutOff("home page", testkit.PhoneWidth)
		b.Open("/components", "light")
		b.ExpectNothingCutOff("component page", testkit.PhoneWidth)
	})

	t.Run("No fixed distances", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Open("/", "light")
		address := testkit.Value[string](b, `document.querySelector("link[rel=stylesheet]").href`)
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
		design, err := os.ReadFile("../../DESIGN.md")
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
