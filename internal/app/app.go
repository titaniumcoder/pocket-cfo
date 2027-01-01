package app

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/ui"
)

//go:embed pages.html
var pagesText string

var pages = ui.NewPages(pagesText)

type app struct {
	authenticator *auth.Authenticator
}

func New(config auth.Config) (http.Handler, error) {
	authenticator, err := auth.New(config)
	if err != nil {
		return nil, err
	}
	a := &app{authenticator: authenticator}

	colorScheme := ui.NewColorSchemeCookie(strings.HasPrefix(config.BaseURL, "https://"))

	private := http.NewServeMux()
	private.HandleFunc("GET /components", components)
	private.Handle("GET /login", http.RedirectHandler("/", http.StatusSeeOther))
	private.HandleFunc("/", notFound)

	public := http.NewServeMux()
	public.HandleFunc("GET /{$}", a.home)
	public.HandleFunc("GET /app.css", ui.ServeStylesheet)
	public.HandleFunc("POST /login", authenticator.Start)
	public.HandleFunc("GET /auth/callback", authenticator.Callback)
	public.HandleFunc("POST /logout", authenticator.Logout)
	// Without a login, so that it also works from a tab that was open when the login expired. It only
	// stores a choice in this browser.
	public.HandleFunc("POST /color-scheme", colorScheme.Choose)
	public.Handle("/", authenticator.Require(private))
	// It lets every GET through, so a GET must never change anything.
	forms := http.NewCrossOriginProtection()
	forms.SetDenyHandler(http.HandlerFunc(refused))
	return withSecurityHeaders(config.BaseURL, colorScheme.Remember(forms.Handler(public))), nil
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	user, ok := a.authenticator.User(r)
	if !ok {
		auth.ShowLoginPage(w, r, http.StatusOK, "/", "")
		return
	}
	pages.Show(w, r, http.StatusOK, "home", struct {
		Bar  ui.Bar
		User auth.User
	}{ui.NewBar(r, user.Initials), user})
}

// notFound is also for a record of another company, so nobody can tell it from a missing one.
func notFound(w http.ResponseWriter, r *http.Request) {
	pages.Show(w, r, http.StatusNotFound, "not-found", ui.NewBar(r, auth.CurrentUser(r).Initials))
}

// refused has no top bar: a browser does not send the login cookie along from another site, so the
// app cannot tell who is asking.
func refused(w http.ResponseWriter, r *http.Request) {
	pages.Show(w, r, http.StatusForbidden, "refused", nil)
}

func components(w http.ResponseWriter, r *http.Request) {
	ui.ShowComponents(w, r, auth.CurrentUser(r).Initials)
}
