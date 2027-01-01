package app_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/safe-forms-and-cookies.md. Each test has the title of its case.

func TestSafeFormsAndCookies(t *testing.T) {
	const (
		loggedIn  = "form[action='/logout']"
		loginForm = "form[action='/login']"
		// Another app under titaniumcoder.test counts as the same site: my browser sends my cookies
		// along with its forms.
		neighbour = "other-app.titaniumcoder.test"
		stranger  = "elsewhere.example"
	)
	sendForm := func(b *testkit.Browser, from, to string) {
		b.Serve(from, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<form method="post" action="` + b.URL + to + `"><button id="prize">Win a prize</button></form>`))
		})
		b.Do(
			chromedp.Navigate("https://"+from+"/"),
			chromedp.Click(chromedp.CSS("#prize")),
			chromedp.WaitVisible(chromedp.CSS("main .title")),
		)
	}

	t.Run("Another site cannot log me out", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		b.LogIn()
		for _, from := range []string{stranger, neighbour} {
			sendForm(b, from, "/logout")
			b.ExpectText("Form not accepted")
			b.Visit("/")
			b.ExpectText("Hello Ada")
		}
	})

	t.Run("Another site cannot send a form in my name", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		for _, login := range []bool{false, true} {
			if login {
				b.LogIn()
			}
			for _, from := range []string{stranger, neighbour} {
				for _, to := range []string{"/login", "/components", "/does/not/exist"} {
					sendForm(b, from, to)
					b.ExpectText("Form not accepted")
					b.ExpectAt(to)
				}
			}
		}
	})

	t.Run("On the live address my own forms work", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		b.Visit("/components")
		b.ClickLogIn(loggedIn)
		b.ExpectAt("/components")
		b.Visit("/")
		b.ExpectText("Hello Ada")
		b.LogOut()
		b.Visit("/components")
		b.ExpectLoginPage("the component page after logging out")
	})

	t.Run("In an older browser my own forms work, and those of other sites do not", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		// Such a browser only says where a form comes from, and the proxy in front of the app passes
		// on the name I opened.
		for from, want := range map[string]int{
			b.URL:                  http.StatusSeeOther,
			"https://" + stranger:  http.StatusForbidden,
			"https://" + neighbour: http.StatusForbidden,
			"null":                 http.StatusForbidden,
		} {
			for _, path := range []string{"/login", "/logout"} {
				request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, b.Server+path, nil)
				if err != nil {
					t.Fatal(err)
				}
				request.Host = strings.TrimPrefix(b.URL, "https://")
				request.Header.Set("Origin", from)
				answer, err := client.Do(request)
				if err != nil {
					t.Fatal(err)
				}
				_ = answer.Body.Close()
				if answer.StatusCode != want {
					t.Errorf("%s from %s answers %d, not %d", path, from, answer.StatusCode, want)
				}
				if want == http.StatusForbidden && (answer.Header.Get("Content-Security-Policy") == "" || len(answer.Cookies()) != 0) {
					t.Errorf("%s from %s: no security headers, or cookies: %v", path, from, answer.Header)
				}
			}
		}
	})

	t.Run("A refused form shows a page of Pocket CFO that leads back", func(t *testing.T) {
		t.Parallel()
		refused := func(b *testkit.Browser, mode string) {
			b.Do(testkit.Send(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}}}))
			sendForm(b, neighbour, "/logout")
			b.ExpectText("It did not come from Pocket CFO itself, so nothing was done.")
		}
		for name, width := range map[string]int{"desktop": 1280, "phone": testkit.PhoneWidth} {
			b := testkit.OpenLive(t)
			b.Do(chromedp.EmulateViewport(int64(width), 740))
			b.LogIn()
			for _, mode := range []string{"light", "dark"} {
				where := "refused form on a " + name + " in " + mode + " mode"
				refused(b, mode)
				if got := testkit.Value[int](b, `performance.getEntriesByType("navigation")[0].responseStatus`); got != 403 {
					t.Errorf("%s: the browser is told %d, not 403", where, got)
				}
				b.ExpectReadableLinks(where)
				b.ExpectAccessible(where)
				refused(b, mode)
				b.ExpectKeyboard(where)
			}
			b.Do(testkit.Send(page.SetFontSizes, page.SetFontSizesParams{FontSizes: &page.FontSizes{Standard: 32, Fixed: 26}}))
			for _, mode := range []string{"light", "dark"} {
				refused(b, mode)
				b.ExpectNothingCutOff("refused form on a "+name+" in "+mode+" mode with large text", width)
			}
			b.Do(chromedp.Click(chromedp.CSS("main a")), chromedp.WaitVisible(chromedp.CSS(loggedIn)))
			b.ExpectAt("/")
			b.ExpectText("Hello Ada")
		}
	})

	t.Run("A cookie that another app planted does not log me in", func(t *testing.T) {
		t.Parallel()
		mallory := testkit.OpenAs(t, map[string]any{"id": "user_02TEST", "email": "mallory@example.com", "first_name": "Mallory"}).LogIn()
		b := testkit.OpenLive(t)
		state := "planted." + base64.RawURLEncoding.EncodeToString([]byte("/"))
		b.Serve(neighbour, func(w http.ResponseWriter, _ *http.Request) {
			for name, value := range map[string]string{"session": mallory.Value, "login_state": state} {
				for _, name := range []string{name, "__Host-" + name} {
					http.SetCookie(w, &http.Cookie{Name: name, Value: value, Domain: "titaniumcoder.test", Path: "/", Secure: true})
				}
			}
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<p>planted</p>`))
		})
		b.Do(chromedp.Navigate("https://"+neighbour+"/"), chromedp.WaitVisible(chromedp.CSS("p")))
		b.Visit("/")
		b.ExpectLoginPage("the start page with planted cookies")
		b.Visit("/auth/callback?code=code&state=planted")
		b.ExpectText("This login has expired. Please log in again.")
		b.Visit("/components")
		b.ClickLogIn(loggedIn)
		b.Visit("/")
		b.ExpectText("Hello Ada")
	})

	t.Run("The cookies of the live app belong to its address alone", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenLive(t)
		check := func(when, name string) {
			t.Helper()
			got, err := chromedp.Run(b.Ctx, chromedp.Action[network.GetCookiesResult](func(ctx context.Context, t *chromedp.Target) (network.GetCookiesResult, error) {
				return cdp.Call(ctx, t, network.GetCookies, network.GetCookiesParams{URLs: []string{b.URL + "/"}})
			}))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Cookies) != 1 {
				t.Fatalf("%s: %d cookies", when, len(got.Cookies))
			}
			// A domain without a leading dot means this address and no other.
			if c := got.Cookies[0]; c.Name != name || c.Domain != "pocket-cfo.titaniumcoder.test" || c.Path != "/" || !c.Secure || !c.HTTPOnly {
				t.Errorf("%s: %+v", when, c)
			}
		}
		b.Visit("/")
		b.ViaWorkOS(loginForm+" button", loggedIn, func(asked *url.URL) string {
			check("while logging in", "__Host-login_state")
			return b.URL + "/auth/callback?code=code&state=" + asked.Query().Get("state")
		})
		check("logged in", "__Host-session")
	})
}
