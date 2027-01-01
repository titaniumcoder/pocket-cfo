// Package app puts the business areas together and decides which addresses are public.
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
	auth *auth.Auth
}

// New returns the whole app.
func New(config auth.Config) (http.Handler, error) {
	au, err := auth.New(config)
	if err != nil {
		return nil, err
	}
	a := &app{auth: au}

	private := http.NewServeMux()
	private.HandleFunc("GET /components", components)
	// Whoever is logged in already has nothing to do there.
	private.Handle("GET /login", http.RedirectHandler("/", http.StatusSeeOther))
	private.HandleFunc("/", notFound)

	public := http.NewServeMux()
	public.HandleFunc("GET /{$}", a.home)
	public.HandleFunc("GET /app.css", ui.ServeStylesheet)
	public.HandleFunc("POST /login", au.Start)
	public.HandleFunc("GET /auth/callback", au.Callback)
	public.HandleFunc("POST /logout", au.Logout)
	public.Handle("/", au.Require(private))
	return public, nil
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	user, ok := a.auth.User(r)
	if !ok {
		auth.ShowPage(w, http.StatusOK, "/", "")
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
