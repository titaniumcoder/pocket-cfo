package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/specs/security.md and auth.md. Each test has the title of its case.

func TestSecurityHeaders(t *testing.T) {
	const (
		loggedIn   = "form[action='/logout']"
		stylesheet = `getComputedStyle(document.documentElement).getPropertyValue("--primary") !== ""`
	)
	watch := func(b *testkit.Browser) {
		b.Do(testkit.Send(page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{
			Source: `window.blocked = []; document.addEventListener("securitypolicyviolation", e => blocked.push(e.effectiveDirective + " " + e.blockedURI))`,
		}))
	}
	blocked := func(b *testkit.Browser) string {
		// The browser tells about a blocked thing a moment later.
		return testkit.Value[string](b, `new Promise(done => setTimeout(() => done(blocked.join(", ")), 100))`, chromedp.EvalAwaitPromise)
	}
	elsewhere := func(t *testing.T, app string) (address string, sent *atomic.Bool) {
		sent = &atomic.Bool{}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/script.js":
				w.Header().Set("Content-Type", "text/javascript")
				_, _ = w.Write([]byte(`window.foreign = true`))
			case "/style.css":
				w.Header().Set("Content-Type", "text/css")
				_, _ = w.Write([]byte(`h1 { word-spacing: 7px }`))
			case "/take":
				sent.Store(true)
				_, _ = w.Write([]byte(`<p id="taken">taken</p>`))
			default:
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(`<iframe src="` + app + `/"></iframe>`))
			}
		}))
		t.Cleanup(server.Close)
		return server.URL, sent
	}

	t.Run("Every answer of the app carries the security headers", func(t *testing.T) {
		t.Parallel()
		want := map[string]string{
			"Content-Security-Policy": "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; " +
				"form-action 'self' https://api.workos.com https://*.authkit.app; " +
				"base-uri 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'",
			"Integrity-Policy":             "blocked-destinations=(script style)",
			"X-Content-Type-Options":       "nosniff",
			"X-Frame-Options":              "DENY",
			"Referrer-Policy":              "strict-origin-when-cross-origin",
			"Cross-Origin-Opener-Policy":   "same-origin",
			"Cross-Origin-Embedder-Policy": "require-corp",
			"Cross-Origin-Resource-Policy": "same-origin",
		}
		b := testkit.Open(t)
		for name, headers := range answers(t, b) {
			for header, value := range want {
				if got := headers.Values(header); len(got) != 1 || got[0] != value {
					t.Errorf("%s: %s is %q", name, header, got)
				}
			}
			for _, off := range []string{"camera=()", "microphone=()", "geolocation=()", "payment=()", "usb=()"} {
				if got := headers.Get("Permissions-Policy"); !strings.Contains(got, off) {
					t.Errorf("%s: %s is missing in %q", name, off, got)
				}
			}
		}
		// Chrome ignores the whole list if it has a typing error.
		b.Visit("/")
		if on := testkit.Value[string](b, `["camera", "microphone", "geolocation"].filter(f => document.featurePolicy.allowsFeature(f)).join()`); on != "" {
			t.Errorf("my browser still allows %s", on)
		}
	})

	t.Run("My browser blocks nothing of the app itself", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		watch(b)
		check := func(where string) {
			t.Helper()
			if got := blocked(b); got != "" {
				t.Errorf("%s: the browser blocked %s", where, got)
			}
			if !testkit.Value[bool](b, stylesheet) {
				t.Errorf("%s: no stylesheet", where)
			}
		}
		// A browser that insists on checksums refuses a stylesheet that is not asked for in "cors"
		// mode. Chrome does not insist for stylesheets yet, so only its request shows the mode.
		ctx, cancel := context.WithTimeout(b.Ctx, 5*time.Second)
		defer cancel()
		requests := chromedp.Events(ctx, network.RequestWillBeSentExtraInfo)
		b.Visit("/")
		for request, err := range requests {
			if err != nil {
				t.Fatalf("the stylesheet was not asked for: %v", err)
			}
			if request.Headers["Sec-Fetch-Dest"] != "style" {
				continue
			}
			if mode := request.Headers["Sec-Fetch-Mode"]; mode != "cors" {
				t.Errorf("the stylesheet is asked for in %q mode", mode)
			}
			break
		}
		for _, path := range []string{"/", "/components", "/auth/callback"} {
			b.Visit(path)
			check(path + " without a login")
		}
		b.Visit("/components")
		b.ClickLogIn(loggedIn)
		check("after logging in")
		for _, path := range []string{"/", "/components", "/components?messages", "/does/not/exist"} {
			b.Visit(path)
			check(path)
		}
		b.LogOut()
		check("after logging out")
	})

	t.Run("A script or style that somebody smuggles into a page does nothing", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		other, _ := elsewhere(t, b.URL)
		// Chrome asks before a changed page may load from this computer, where the other site runs
		// in this test. Without this it would block the other site whatever the app says.
		b.Do(testkit.Send(browser.SetPermission, browser.SetPermissionParams{
			Permission: &browser.PermissionDescriptor{Name: "loopback-network"}, Setting: browser.PermissionSettingGranted,
		}))
		watch(b)
		b.LogIn()
		b.Alter("/", func(body string) string {
			return strings.Replace(body, `<main class="page">`, `<main class="page">
				<script>window.inline = true</script>
				<img src="/nothing" onerror="window.handler = true">
				<script src="`+other+`/script.js"></script>
				<style>h1 { text-indent: 7px }</style>
				<link rel="stylesheet" href="`+other+`/style.css">
				<p id="styled" style="text-indent: 7px">Styled</p>`, 1)
		})
		b.Visit("/")
		b.ExpectText("Styled")
		if got := blocked(b); got == "" {
			t.Error("the browser blocked nothing")
		}
		for name, happened := range map[string]string{
			"a script in the page":       `window.inline === true`,
			"a script on an element":     `window.handler === true`,
			"a script from another site": `window.foreign === true`,
			"a style in the page":        `getComputedStyle(document.querySelector("h1")).textIndent !== "0px"`,
			"a style from another site":  `getComputedStyle(document.querySelector("h1")).wordSpacing === "7px"`,
			"a style on an element":      `getComputedStyle(document.querySelector("#styled")).textIndent !== "0px"`,
		} {
			if testkit.Value[bool](b, happened) {
				t.Errorf("%s had an effect", name)
			}
		}
	})

	t.Run("A script cannot turn text into parts of the page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Visit("/")
		for _, attempt := range []string{
			`document.body.innerHTML = "<b id=made>made</b>"`,
			`document.body.insertAdjacentHTML("beforeend", "<b id=made>made</b>")`,
		} {
			if testkit.Value[bool](b, `(() => { try { `+attempt+` } catch {} return document.querySelector("#made") !== null })()`) {
				t.Errorf("%s worked", attempt)
			}
		}
	})

	t.Run("A form on my pages cannot be sent to another site", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		other, sent := elsewhere(t, b.URL)
		watch(b)
		b.LogIn()
		b.Alter("/", func(body string) string {
			return strings.Replace(body, `<main class="page">`, `<main class="page"><form method="post" action="`+other+`/take"><button id="take">Send</button></form>`, 1)
		})
		b.Visit("/")
		b.Do(chromedp.Click(chromedp.CSS("#take")))
		if got := blocked(b); !strings.HasPrefix(got, "form-action ") {
			t.Errorf("the browser blocked %q, not the form", got)
		}
		if sent.Load() {
			t.Error("the other site got the form")
		}
		b.ExpectAt("/")
	})

	t.Run("Another site cannot show my app inside its page", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		other, _ := elsewhere(t, b.URL)
		ctx, cancel := context.WithTimeout(b.Ctx, 5*time.Second)
		defer cancel()
		failures := chromedp.Events(ctx, network.LoadingFailed)
		b.Do(chromedp.Navigate(other))
		for failed, err := range failures {
			if err != nil {
				t.Fatalf("the browser showed the app inside the other site: %v", err)
			}
			if failed.ErrorText != "net::ERR_BLOCKED_BY_RESPONSE" {
				t.Errorf("the app was not loaded because of %s", failed.ErrorText)
			}
			break
		}
	})

	t.Run("A stylesheet that was changed on the way is not used", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.Alter("/app.css*", func(body string) string { return body + "\nh1 { text-indent: 7px }" })
		b.Visit("/")
		b.ExpectText("Log in")
		if testkit.Value[bool](b, stylesheet) {
			t.Error("the changed stylesheet is used")
		}
	})

	t.Run("Log in and log out work when WorkOS leads me through its login page", func(t *testing.T) {
		t.Parallel()
		// The hosts of the login page of WorkOS, for the live app and for local work.
		for _, loginPage := range []string{"https://compassionate-sprite-85.authkit.app", "https://inclusive-travel-18-staging.authkit.app"} {
			b := testkit.Open(t)
			var callback string
			workos := func(known bool) func(*url.URL) (string, string) {
				return func(asked *url.URL) (string, string) {
					switch {
					case asked.Path == "/user_management/authorize":
						callback = asked.Query().Get("redirect_uri") + "?" + url.Values{"code": {"code"}, "state": {asked.Query().Get("state")}}.Encode()
						return loginPage + "/bootstrap", ""
					case asked.Path == "/bootstrap" && known:
						return callback, ""
					case asked.Path == "/bootstrap":
						return loginPage + "/", ""
					case asked.Path == "/":
						return "", `<a id="sign-in" href="` + callback + `">Sign in</a>`
					case asked.Path == "/user_management/sessions/logout":
						return loginPage + "/logout?" + url.Values{"to": {asked.Query().Get("return_to")}}.Encode(), ""
					default:
						return asked.Query().Get("to"), ""
					}
				}
			}
			b.Visit("/components")
			b.ThroughWorkOS(`form[action="/login"] button`, "#sign-in", workos(false))
			b.Do(chromedp.Click(chromedp.CSS("#sign-in")), chromedp.WaitVisible(chromedp.CSS(loggedIn)))
			b.ExpectAt("/components")

			b.ThroughWorkOS("body > header button", `form[action="/login"]`, workos(false))
			b.ExpectAt("/")

			// WorkOS remembers me, and sends me straight back.
			b.ThroughWorkOS(`form[action="/login"] button`, loggedIn, workos(true))
			b.ExpectAt("/")
			b.ExpectText("Hello Ada")
		}
	})

	t.Run("After I log out, nothing that the app stored stays in my browser", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		// Stands for the cookies that other addresses under titaniumcoder.com rely on.
		b.Do(testkit.Send(network.SetCookie, network.SetCookieParams{Name: "other", Value: "kept", URL: b.URL}))
		b.Visit("/")
		testkit.Value[bool](b, `localStorage.setItem("note", "private"), caches.open("pages").then(c => c.put("/note", new Response("private"))).then(() => true)`, chromedp.EvalAwaitPromise)
		b.LogOut()
		if got := testkit.Value[string](b, `caches.keys().then(names => [localStorage.getItem("note"), ...names].filter(Boolean).join())`, chromedp.EvalAwaitPromise); got != "" {
			t.Errorf("the browser still keeps %q", got)
		}
		if got := testkit.Value[string](b, `document.cookie`); got != "other=kept" {
			t.Errorf("the cookies are %q", got)
		}
	})
}
