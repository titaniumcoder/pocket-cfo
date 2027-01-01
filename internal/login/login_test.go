package login_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/login-redirect.md. Each test has the title of its case.

func TestLogin(t *testing.T) {
	const loggedIn, loginPage = "body > header", `form[action="/login"]`

	t.Run("After logging in I am on the page I wanted", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Visit("/components?from=mail")
		b.ExpectLoginPage("component page")
		b.ClickLogIn(loggedIn)
		b.ExpectAt("/components?from=mail")
		b.ExpectText("Components")
	})

	t.Run("When my login has expired, I log in and go on", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.SetClockAhead(24*time.Hour - time.Minute)
		b.Visit("/components")
		b.ExpectText("Components")
		b.SetClockAhead(24*time.Hour + time.Second)
		b.Visit("/components")
		b.ExpectLoginPage("component page after 24 hours")
		b.ClickLogIn(loggedIn)
		b.ExpectAt("/components")
		b.ExpectText("Components")
	})

	t.Run("The way back never leads to another site", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		for _, to := range []string{
			"https://example.com", "//example.com", `/\example.com`, `\\example.com`, "/\t/example.com",
			"https:example.com", "example.com", "javascript:alert(1)",
		} {
			b.Visit("/")
			if set := testkit.Value[string](b, fmt.Sprintf(`document.querySelector("[name=to]").value = %q`, to)); set != to {
				t.Fatalf("prepared %q instead of %q", set, to)
			}
			b.ClickLogIn(loggedIn)
			b.ExpectAt("/")
			b.ExpectText("Hello Ada")
			b.LogOut()
		}
	})

	t.Run("Every address needs a login, unless it is public", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		for _, path := range []string{"/components", "/does/not/exist"} {
			b.Visit(path)
			b.ExpectLoginPage(path)
			b.ExpectAt(path)
		}
		b.Visit("/")
		b.ExpectText("Log in")
		if got := testkit.Value[int](b, `fetch("/").then(r => r.status)`, chromedp.EvalAwaitPromise); got != 200 {
			t.Errorf("the start page answers %d, as if it needed a login", got)
		}
		if got := testkit.Value[string](b, `fetch(document.querySelector("link[rel=stylesheet]").href).then(r => r.status + " " + r.headers.get("Content-Type"))`, chromedp.EvalAwaitPromise); got != "200 text/css; charset=utf-8" {
			t.Errorf("the stylesheet answers %s", got)
		}
	})

	t.Run("When the login fails, I can try again and still get to my page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		// WorkOS can refuse by sending the browser back with an error, or when the app asks it.
		for name, refused := range map[string]func(){
			"sent back with an error": func() {
				b.ViaWorkOS(`form[action="/login"] button`, ".error", func(asked *url.URL) string {
					return asked.Query().Get("redirect_uri") + "?" + url.Values{"error": {"access_denied"}, "state": {asked.Query().Get("state")}}.Encode()
				})
			},
			"refused when asked": func() {
				b.SetWorkOSRefuses(true)
				b.ClickLogIn(".error")
				b.SetWorkOSRefuses(false)
			},
		} {
			b.Visit("/components")
			refused()
			b.ExpectText("The login did not work. Please try again.")
			b.ExpectLoginPage(name)
			b.ClickLogIn(loggedIn)
			b.ExpectAt("/components")

			// The refused attempt alone must not log anybody in.
			b.LogOut()
			b.Visit("/components")
			refused()
			b.Visit("/components")
			b.ExpectLoginPage("the component page, " + name)
		}
	})

	t.Run("A login that was not started in this browser is refused", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		for _, link := range []string{"/auth/callback?code=code&state=sent", "/auth/callback?code=code&state=", "/auth/callback?code=code"} {
			b.Visit(link)
			b.ExpectText("This login has expired. Please log in again.")
			b.ExpectLoginPage(link)
			b.Visit("/components")
			b.ExpectLoginPage("the component page after " + link)
		}
	})

	t.Run("A form sent without a login does nothing", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Visit("/")
		testkit.Value[bool](b, `(() => {
			const form = document.createElement("form");
			form.id = "late"; form.method = "post"; form.action = "/components?late";
			form.append(Object.assign(document.createElement("button"), { textContent: "Save" }));
			document.body.append(form);
			return true;
		})()`)
		b.Do(chromedp.Click(chromedp.CSS("#late button")), chromedp.WaitNotPresent(chromedp.CSS("#late")), chromedp.WaitVisible(chromedp.CSS(loginPage)))
		b.ExpectAt("/components?late")
		b.ExpectLoginPage("the sent form")
		b.ClickLogIn(loggedIn)
		b.ExpectAt("/")
		b.ExpectText("Hello Ada")
	})

	t.Run("After opening /login or /logout directly, I log in and am on the start page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		for _, path := range []string{"/login", "/logout"} {
			b.Visit(path)
			b.ExpectLoginPage(path)
			b.ClickLogIn(loggedIn)
			b.ExpectAt("/")
			b.ExpectText("Hello Ada")
			b.LogOut()
		}
	})
}
