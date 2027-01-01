package main

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// The test spec is in docs/plans/login-redirect.md. Each test has the title of its case.

func TestLogin(t *testing.T) {
	const loggedIn, loginPage = "body > header", `form[action="/login"]`

	t.Run("After logging in I am on the page I wanted", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.visit("/components?from=mail")
		b.expectLoginPage("component page")
		b.clickLogIn(loggedIn)
		b.expectAt("/components?from=mail")
		b.expectText("Components")
	})

	t.Run("When my login has expired, I log in and go on", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.logIn()
		b.later.Store(int64(24*time.Hour - time.Minute))
		b.visit("/components")
		b.expectText("Components")
		b.later.Store(int64(24*time.Hour + time.Second))
		b.visit("/components")
		b.expectLoginPage("component page after 24 hours")
		b.clickLogIn(loggedIn)
		b.expectAt("/components")
		b.expectText("Components")
	})

	t.Run("The way back never leads to another site", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, to := range []string{
			"https://example.com", "//example.com", `/\example.com`, `\\example.com`, "/\t/example.com",
			"https:example.com", "example.com", "javascript:alert(1)",
		} {
			b.visit("/")
			if set := value[string](b, fmt.Sprintf(`document.querySelector("[name=to]").value = %q`, to)); set != to {
				t.Fatalf("prepared %q instead of %q", set, to)
			}
			b.clickLogIn(loggedIn)
			b.expectAt("/")
			b.expectText("Hello Ada")
			b.logOut()
		}
	})

	t.Run("Every address needs a login, unless it is public", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, path := range []string{"/components", "/does/not/exist"} {
			b.visit(path)
			b.expectLoginPage(path)
			b.expectAt(path)
		}
		b.visit("/")
		b.expectText("Log in")
		if got := value[int](b, `fetch("/").then(r => r.status)`, chromedp.EvalAwaitPromise); got != 200 {
			t.Errorf("the start page answers %d, as if it needed a login", got)
		}
		if got := value[string](b, `fetch(document.querySelector("link[rel=stylesheet]").href).then(r => r.status + " " + r.headers.get("Content-Type"))`, chromedp.EvalAwaitPromise); got != "200 text/css; charset=utf-8" {
			t.Errorf("the stylesheet answers %s", got)
		}
	})

	t.Run("When the login fails, I can try again and still get to my page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		// WorkOS can refuse by sending the browser back with an error, or when the app asks it.
		for name, refused := range map[string]func(){
			"sent back with an error": func() {
				b.viaWorkOS(`form[action="/login"] button`, ".error", func(asked *url.URL) string {
					return asked.Query().Get("redirect_uri") + "?" + url.Values{"error": {"access_denied"}, "state": {asked.Query().Get("state")}}.Encode()
				})
			},
			"refused when asked": func() {
				b.workos.refuses.Store(true)
				b.clickLogIn(".error")
				b.workos.refuses.Store(false)
			},
		} {
			b.visit("/components")
			refused()
			b.expectText("The login did not work. Please try again.")
			b.expectLoginPage(name)
			b.clickLogIn(loggedIn)
			b.expectAt("/components")

			// The refused attempt alone must not log anybody in.
			b.logOut()
			b.visit("/components")
			refused()
			b.visit("/components")
			b.expectLoginPage("the component page, " + name)
		}
	})

	t.Run("A login that was not started in this browser is refused", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, link := range []string{"/auth/callback?code=code&state=sent", "/auth/callback?code=code&state=", "/auth/callback?code=code"} {
			b.visit(link)
			b.expectText("This login has expired. Please log in again.")
			b.expectLoginPage(link)
			b.visit("/components")
			b.expectLoginPage("the component page after " + link)
		}
	})

	t.Run("A form sent without a login does nothing", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		b.visit("/")
		value[bool](b, `(() => {
			const form = document.createElement("form");
			form.id = "late"; form.method = "post"; form.action = "/components?late";
			form.append(Object.assign(document.createElement("button"), { textContent: "Save" }));
			document.body.append(form);
			return true;
		})()`)
		b.do(chromedp.Click(chromedp.CSS("#late button")), chromedp.WaitNotPresent(chromedp.CSS("#late")), chromedp.WaitVisible(chromedp.CSS(loginPage)))
		b.expectAt("/components?late")
		b.expectLoginPage("the sent form")
		b.clickLogIn(loggedIn)
		b.expectAt("/")
		b.expectText("Hello Ada")
	})

	t.Run("After opening /login or /logout directly, I log in and am on the start page", func(t *testing.T) {
		t.Parallel()
		b := openBrowser(t)
		for _, path := range []string{"/login", "/logout"} {
			b.visit(path)
			b.expectLoginPage(path)
			b.clickLogIn(loggedIn)
			b.expectAt("/")
			b.expectText("Hello Ada")
			b.logOut()
		}
	})
}

// visit opens a page without checking anything on it.
func (b *browser) visit(path string) {
	b.t.Helper()
	b.do(chromedp.Navigate(b.server.URL + path))
}

// clickLogIn clicks "Log in" and answers in place of WorkOS.
func (b *browser) clickLogIn(arrived string) {
	b.t.Helper()
	b.viaWorkOS(`form[action="/login"] button`, arrived, func(asked *url.URL) string {
		return asked.Query().Get("redirect_uri") + "?" + url.Values{"code": {"code"}, "state": {asked.Query().Get("state")}}.Encode()
	})
}

func (b *browser) expectAt(path string) {
	b.t.Helper()
	if at := value[string](b, `location.href`); at != b.server.URL+path {
		b.t.Errorf("I am on %s, want %s", at, path)
	}
}

// expectLoginPage checks that there is the login, and nothing that needs one.
func (b *browser) expectLoginPage(where string) {
	b.t.Helper()
	if !value[bool](b, `document.querySelector("form[action='/login'] button")?.innerText === "Log in" && !document.querySelector("header, .mode, .data")`) {
		b.t.Errorf("%s: this is not the login page: %s", where, value[string](b, `document.body.innerText.slice(0, 200)`))
	}
}
