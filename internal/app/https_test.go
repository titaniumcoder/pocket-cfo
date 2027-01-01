package app_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/https-only.md. Each test has the title of its case.

func TestHTTPSOnly(t *testing.T) {
	// rules asks for a page, a page after the login, errors, redirects and the stylesheet, and
	// returns the HTTPS rule that each answer gives to the browser.
	rules := func(t *testing.T, b *testkit.Browser) map[string][]string {
		session := b.LogIn()
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		got := map[string][]string{}
		for _, ask := range []struct {
			name, method, path string
			loggedIn           bool
			status             int
		}{
			{"the start page", "GET", "/", false, 200},
			{"the component page", "GET", "/components", true, 200},
			{"the login page in place of a page", "GET", "/components", false, 401},
			{"the not found page", "GET", "/does/not/exist", true, 404},
			{"a login that has expired", "GET", "/auth/callback", false, 400},
			{"log in", "POST", "/login", false, 303},
			{"log out", "POST", "/logout", true, 303},
			{"an address with a double slash", "GET", "//components", false, 307},
			{"the stylesheet", "GET", "/app.css", false, 200},
		} {
			request, err := http.NewRequestWithContext(t.Context(), ask.method, b.URL+ask.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if ask.loggedIn {
				request.AddCookie(session)
			}
			answer, err := client.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			_ = answer.Body.Close()
			if answer.StatusCode != ask.status {
				t.Errorf("%s answers %d, not %d", ask.name, answer.StatusCode, ask.status)
			}
			got[ask.name] = answer.Header.Values("Strict-Transport-Security")
		}
		return got
	}

	t.Run("The live app tells my browser to use only HTTPS for one year", func(t *testing.T) {
		t.Parallel()
		for name, rule := range rules(t, testkit.OpenLive(t)) {
			if len(rule) != 1 || rule[0] != "max-age=31536000" {
				t.Errorf("%s: the browser is told %q", name, rule)
			}
		}
	})

	t.Run("The rule is only for the address of the app", func(t *testing.T) {
		t.Parallel()
		for name, rule := range rules(t, testkit.OpenLive(t)) {
			for _, r := range rule {
				if r := strings.ToLower(r); strings.Contains(r, "includesubdomains") || strings.Contains(r, "preload") {
					t.Errorf("%s: the rule reaches further: %q", name, r)
				}
			}
		}
	})

	t.Run("On my own computer the app stays on HTTP", func(t *testing.T) {
		t.Parallel()
		for name, rule := range rules(t, testkit.Open(t)) {
			if len(rule) != 0 {
				t.Errorf("%s: the browser is told %q", name, rule)
			}
		}
	})
}
