package app

import (
	_ "embed"
	"net/http"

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
	public.Handle("/", authenticator.Require(private))
	return withSecurityHeaders(config.BaseURL, public), nil
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	user, ok := a.authenticator.User(r)
	if !ok {
		auth.ShowLoginPage(w, http.StatusOK, "/", "")
		return
	}
	pages.Show(w, http.StatusOK, "home", struct{ User auth.User }{user})
}

// notFound is also for a record of another company, so nobody can tell it from a missing one.
func notFound(w http.ResponseWriter, r *http.Request) {
	pages.Show(w, http.StatusNotFound, "not-found", struct{ User auth.User }{auth.CurrentUser(r)})
}

func components(w http.ResponseWriter, r *http.Request) {
	ui.ShowComponents(w, auth.CurrentUser(r).Initials)
}
