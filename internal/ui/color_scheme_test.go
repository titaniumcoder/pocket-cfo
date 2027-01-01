package ui_test

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/light-dark-switch.md. Each test has the title of its case.

func TestColorScheme(t *testing.T) {
	const neighbour = "other-app.titaniumcoder.test"

	system := func(b *testkit.Browser, mode string) {
		b.Do(testkit.Send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}}}))
	}
	// press presses a choice in the top bar and waits for the next page.
	press := func(b *testkit.Browser, value string) {
		t.Helper()
		testkit.Value[bool](b, `document.querySelector("body > header button[value=`+value+`]").id = "pressing", true`)
		b.Do(chromedp.Click(chromedp.CSS("#pressing")), chromedp.WaitNotPresent(chromedp.CSS("#pressing")), chromedp.WaitVisible(chromedp.CSS("main")))
	}
	// shown is what the background of the page looks like.
	shown := func(b *testkit.Browser) string {
		t.Helper()
		return testkit.Value[string](b, `(() => {
			const sum = getComputedStyle(document.documentElement).backgroundColor.match(/\d+/g).slice(0, 3).reduce((a, n) => a + +n, 0);
			return sum > 600 ? "light" : sum < 150 ? "dark" : "neither: " + sum;
		})()`)
	}
	chosen := func(b *testkit.Browser) string {
		t.Helper()
		return testkit.Value[string](b, `[...document.querySelectorAll("body > header [aria-pressed=true]")].map(e => e.value).join()`)
	}
	expect := func(b *testkit.Browser, when, mode, choice string) {
		t.Helper()
		if got, marked := shown(b), chosen(b); got != mode || marked != choice {
			t.Errorf("%s: the page is %s with %q marked, want %s with %q", when, got, marked, mode, choice)
		}
	}
	loggedIn := func(t *testing.T) *testkit.Browser {
		t.Helper()
		b := testkit.Open(t)
		b.LogIn()
		b.Open("/", "light")
		return b
	}

	t.Run("Until I choose, the app follows my system setting", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		for _, mode := range []string{"light", "dark"} {
			b.Open("/", mode)
			expect(b, "system in "+mode+" mode", mode, "system")
		}
		// Without reloading, as when the system changes in the evening.
		system(b, "light")
		expect(b, "system changes to light", "light", "system")
	})

	t.Run("In the top bar I switch between light and dark with one press, and stay on my page", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		for _, path := range []string{"/?from=mail&to=%2Fx", "/components", "/does/not/exist"} {
			b.Visit(path)
			for _, mode := range []string{"dark", "light"} {
				press(b, mode)
				expect(b, mode+" on "+path, mode, mode)
				b.ExpectAt(path)
			}
		}
		system(b, "dark")
		expect(b, "light chosen, system in dark mode", "light", "light")
		system(b, "light")
		b.Visit("/")
		b.Visit("/components")
		press(b, "dark")
		// Two steps back is the start page. Not chromedp.NavigateBack: it waits for a load that never
		// happens when the browser brings a page back from memory.
		testkit.Value[bool](b, `history.go(-2), true`)
		for {
			at, err := chromedp.Run(b.Ctx, chromedp.Evaluate[string](`document.querySelector("main") ? location.pathname : ""`))
			if err == nil && at == "/" {
				break
			}
			if b.Ctx.Err() != nil {
				t.Fatalf("did not get back to the start page: %v", b.Ctx.Err())
			}
			time.Sleep(20 * time.Millisecond)
		}
		expect(b, "an earlier page after going back", "dark", "dark")
	})

	t.Run("I can always go back to the system setting", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		press(b, "dark")
		press(b, "system")
		expect(b, "back to the system, which is light", "light", "system")
		system(b, "dark")
		expect(b, "system changes to dark", "dark", "system")
	})

	t.Run("After my login has expired, the switch still works and I come back to my page", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		b.Open("/components", "light")
		b.SetClockAhead(24*time.Hour + time.Second)
		press(b, "dark")
		b.ExpectLoginPage("after pressing a button with an expired login")
		b.ExpectAt("/components")
		if got := shown(b); got != "dark" {
			t.Errorf("the login page is %s", got)
		}
		b.ClickLogIn("body > header")
		b.ExpectAt("/components")
		expect(b, "after logging in again", "dark", "dark")
	})

	t.Run("My choice is still there after I close the browser", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenToRestart(t)
		b.LogIn()
		b.Open("/", "light")
		press(b, "dark")
		b.Restart()
		b.Open("/", "light")
		if got := shown(b); got != "dark" {
			t.Errorf("after closing the browser the page is %s", got)
		}
		b.LogIn()
		b.Open("/", "light")
		expect(b, "after closing the browser and logging in", "dark", "dark")
		b.LogOut()
		b.LogIn()
		b.Open("/", "light")
		expect(b, "after logging out and in", "dark", "dark")
	})

	t.Run("Every page is shown in the mode I chose", func(t *testing.T) {
		t.Parallel()
		for chosenMode, systemMode := range map[string]string{"dark": "light", "light": "dark"} {
			b := testkit.OpenLive(t)
			b.LogIn()
			b.Open("/", systemMode)
			press(b, chosenMode)
			check := func(where, text string) {
				t.Helper()
				b.ExpectText(text)
				if got := shown(b); got != chosenMode {
					t.Errorf("%s with %s chosen is %s", where, chosenMode, got)
				}
			}
			b.Visit("/")
			check("the start page", "Hello Ada")
			b.Visit("/does/not/exist")
			check("the not found page", "Page not found")
			b.Serve(neighbour, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(`<form method="post" action="` + b.URL + `/logout"><button id="prize">Win a prize</button></form>`))
			})
			b.Do(chromedp.Navigate("https://"+neighbour+"/"), chromedp.Click(chromedp.CSS("#prize")), chromedp.WaitVisible(chromedp.CSS("main .title")))
			check("the refused form", "Form not accepted")
			b.Visit("/")
			b.LogOut()
			check("the login page", "Log in")
			b.Visit("/auth/callback")
			check("the login page with an error", "This login has expired.")
		}
	})

	t.Run("The page arrives in my mode, without a flash of the other one", func(t *testing.T) {
		t.Parallel()
		for chosenMode, systemMode := range map[string]string{"dark": "light", "light": "dark"} {
			b := testkit.Open(t)
			b.LogIn()
			system(b, systemMode)
			// What the browser paints while the stylesheet is not there: the changed one is refused.
			b.Alter("/app.css*", func(string) string { return "changed" })
			b.Visit("/")
			press(b, chosenMode)
			if testkit.Value[bool](b, `getComputedStyle(document.documentElement).getPropertyValue("--primary") !== ""`) {
				t.Fatal("the stylesheet is there")
			}
			shot, err := chromedp.Run(b.Ctx, chromedp.Action[page.CaptureScreenshotResult](func(ctx context.Context, target *chromedp.Target) (page.CaptureScreenshotResult, error) {
				return cdp.Call(ctx, target, page.CaptureScreenshot, page.CaptureScreenshotParams{})
			}))
			if err != nil {
				t.Fatal(err)
			}
			picture, err := png.Decode(bytes.NewReader(shot.Data))
			if err != nil {
				t.Fatal(err)
			}
			corner := picture.Bounds().Max
			red, green, blue, _ := picture.At(corner.X-2, corner.Y-2).RGBA()
			if dark := red+green+blue < 3*0x8000; dark != (chosenMode == "dark") {
				t.Errorf("%s chosen: before the stylesheet the page is painted %d %d %d", chosenMode, red>>8, green>>8, blue>>8)
			}
		}
	})

	t.Run("The switch works by keyboard and tells a screen reader what is chosen", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *testkit.Browser{"desktop": testkit.Open, "phone": testkit.OpenPhone} {
			b := open(t)
			b.LogIn()
			b.Open("/", "light")
			if got := heard(t, b, "body > header [role=group]"); got.role != "group" || got.name != "Colour mode" {
				t.Errorf("%s: the switch is heard as %+v", name, got)
			}
			marked := func(chosenNow string) {
				t.Helper()
				for value, label := range map[string]string{"light": "Light", "dark": "Dark", "system": "System setting"} {
					got := heard(t, b, "body > header button[value="+value+"]")
					if got.role != "button" || got.name != label || got.pressed != fmt.Sprint(value == chosenNow) {
						t.Errorf("%s, %s chosen: %s is heard as %+v", name, chosenNow, value, got)
					}
					line := testkit.Value[bool](b, `getComputedStyle(document.querySelector("body > header button[value=`+value+`]"), "::after").borderBottomStyle === "solid"`)
					if line != (value == chosenNow) {
						t.Errorf("%s, %s chosen: %s has a line: %v", name, chosenNow, value, line)
					}
				}
			}
			marked("system")
			// What the browser shows when the mouse rests on a button.
			if got := testkit.Value[string](b, `[...document.querySelectorAll("body > header [role=group] button")].map(e => e.title).join()`); got != "Light,Dark,System setting" {
				t.Errorf("%s: pointing at the buttons shows %q", name, got)
			}
			// The product name, "Log out", "Light", "Dark".
			for _, key := range []string{kb.Enter, " "} {
				b.Open("/", "light")
				for range 4 {
					b.Do(chromedp.KeyEvent(kb.Tab))
				}
				testkit.Value[bool](b, `document.activeElement.id = "reached", true`)
				b.Do(chromedp.KeyEvent(key), chromedp.WaitNotPresent(chromedp.CSS("#reached")), chromedp.WaitVisible(chromedp.CSS("main")))
				expect(b, name+": after the key "+fmt.Sprintf("%q", key), "dark", "dark")
				marked("dark")
				press(b, "system")
			}
		}
	})

	t.Run("In the chosen mode the switch is easy to hit and everything stays readable", func(t *testing.T) {
		t.Parallel()
		for name, open := range map[string]func(*testing.T) *testkit.Browser{"desktop": testkit.Open, "phone": testkit.OpenPhone} {
			for chosenMode, systemMode := range map[string]string{"dark": "light", "light": "dark"} {
				b := open(t)
				b.LogIn()
				b.Open("/", systemMode)
				press(b, chosenMode)
				where := "home page on a " + name + " with " + chosenMode + " chosen"
				if !testkit.Value[bool](b, `[...document.querySelectorAll("body > header [role=group] button")].every(e => {
					const r = e.getBoundingClientRect(), needed = 2.5 * parseFloat(getComputedStyle(document.documentElement).fontSize);
					return e.checkVisibility() && r.width >= needed && r.height >= needed;
				})`) {
					t.Errorf("%s: a choice is smaller than 2.5rem", where)
				}
				b.ExpectReadable(where)
				b.ExpectAccessible(where)
				b.Open("/", systemMode)
				b.ExpectKeyboard(where)
			}
		}
		b := testkit.OpenPhone(t)
		b.Do(testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}))
		b.LogIn()
		b.Open("/", "light")
		press(b, "dark")
		b.ExpectNothingCutOff("home page with large text", testkit.PhoneWidth)
	})

	t.Run("The component page shows light and dark, whatever I chose", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		for _, choice := range []string{"light", "dark", "system"} {
			press(b, choice)
			b.Open("/components", "light")
			if got := testkit.Value[string](b, `[...document.querySelectorAll(".mode")].map(e => getComputedStyle(e).backgroundColor).join("; ")`); got != "rgb(243, 246, 246); rgb(15, 23, 25)" {
				t.Errorf("%s chosen: the two parts have the backgrounds %s", choice, got)
			}
			for _, example := range []string{"light", "dark"} {
				b.Do(chromedp.Click(chromedp.CSS(".mode header button[value=" + example + "]")))
				time.Sleep(200 * time.Millisecond)
				b.ExpectAt("/components")
				if got := chosen(b); got != choice {
					t.Errorf("the example switch changed my choice from %q to %q", choice, got)
				}
			}
		}
	})

	t.Run("Switching never leads to another site", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		for _, to := range []string{
			"https://example.com", "//example.com", `/\example.com`, `\\example.com`, "/\t/example.com",
			"https:example.com", "example.com", "javascript:alert(1)",
		} {
			b.Visit("/components")
			testkit.Value[bool](b, fmt.Sprintf(`document.querySelector("body > header [role=group]").closest("form").setAttribute("action", %q), true`, "/color-scheme?to="+url.QueryEscape(to)))
			press(b, "dark")
			b.ExpectAt("/")
			b.ExpectText("Hello Ada")
		}
	})

	t.Run("Nothing but light, dark and the system setting can be chosen", func(t *testing.T) {
		t.Parallel()
		b := loggedIn(t)
		press(b, "dark")
		for _, value := range []string{"purple", "", "DARK"} {
			testkit.Value[bool](b, fmt.Sprintf(`document.querySelector("body > header button[value=light]").value = %q, true`, value))
			testkit.Value[bool](b, `document.querySelector("body > header [role=group] button").id = "odd", true`)
			b.Do(chromedp.Click(chromedp.CSS("#odd")), chromedp.WaitNotPresent(chromedp.CSS("#odd")), chromedp.WaitVisible(chromedp.CSS("main")))
			expect(b, fmt.Sprintf("after sending %q", value), "dark", "dark")
		}
		b.Do(testkit.Send(network.SetCookie, network.SetCookieParams{Name: "color_scheme", Value: "purple", URL: b.URL, Path: "/"}))
		b.Visit("/")
		expect(b, "with a made-up value in the browser", "light", "system")
	})

	t.Run("On the live address, another app cannot choose the mode for me", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		b.Serve(neighbour, func(w http.ResponseWriter, _ *http.Request) {
			for _, name := range []string{"color_scheme", "__Host-color_scheme"} {
				http.SetCookie(w, &http.Cookie{Name: name, Value: "dark", Domain: "titaniumcoder.test", Path: "/", Secure: true})
			}
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<p>planted</p>`))
		})
		b.Do(chromedp.Navigate("https://"+neighbour+"/"), chromedp.WaitVisible(chromedp.CSS("p")))
		b.LogIn()
		b.Open("/", "light")
		expect(b, "with planted cookies", "light", "system")

		press(b, "dark")
		got, err := chromedp.Run(b.Ctx, chromedp.Action[network.GetCookiesResult](func(ctx context.Context, target *chromedp.Target) (network.GetCookiesResult, error) {
			return cdp.Call(ctx, target, network.GetCookies, network.GetCookiesParams{URLs: []string{b.URL + "/"}})
		}))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, c := range got.Cookies {
			if c.Name != "__Host-color_scheme" {
				continue
			}
			found = true
			inAYear := time.Now().AddDate(1, 0, 0)
			if c.Domain != "pocket-cfo.titaniumcoder.test" || c.Path != "/" || !c.Secure || !c.HTTPOnly || c.SameSite != "Lax" ||
				time.Unix(int64(c.Expires), 0).Sub(inAYear).Abs() > 48*time.Hour {
				t.Errorf("the choice is kept as %+v", c)
			}
		}
		if !found {
			t.Errorf("the choice is not kept under the name of the live app: %+v", got.Cookies)
		}
	})
}
