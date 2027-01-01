package app_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/plans/https-only.md. Each test has the title of its case.

func TestHTTPSOnly(t *testing.T) {
	rules := func(t *testing.T, b *testkit.Browser) map[string][]string {
		got := map[string][]string{}
		for name, headers := range answers(t, b) {
			got[name] = headers.Values("Strict-Transport-Security")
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

func answers(t *testing.T, b *testkit.Browser) map[string]http.Header {
	t.Helper()
	session := b.LogIn()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	got := map[string]http.Header{}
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
		request, err := http.NewRequestWithContext(t.Context(), ask.method, b.Server+ask.path, nil)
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
		got[ask.name] = answer.Header
	}

	// The end of a login, which needs what its start has set.
	for _, end := range []struct {
		name    string
		refuses bool
		status  int
	}{{"the end of a login", false, 303}, {"a login that WorkOS refuses", true, 502}} {
		start, err := client.Post(b.Server+"/login", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = start.Body.Close()
		to, err := start.Location()
		if err != nil {
			t.Fatal(err)
		}
		request, err := http.NewRequestWithContext(t.Context(), "GET", b.Server+"/auth/callback?"+url.Values{"code": {"code"}, "state": {to.Query().Get("state")}}.Encode(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, cookie := range start.Cookies() {
			request.AddCookie(cookie)
		}
		b.SetWorkOSRefuses(end.refuses)
		answer, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_ = answer.Body.Close()
		if answer.StatusCode != end.status {
			t.Errorf("%s answers %d, not %d", end.name, answer.StatusCode, end.status)
		}
		got[end.name] = answer.Header
	}
	return got
}
