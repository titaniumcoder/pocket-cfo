// Package app puts the business areas together and decides which addresses are public.
package app

import (
	_ "embed"
	"net/http"

	"github.com/titaniumcoder/pocket-cfo/internal/login"
	"github.com/titaniumcoder/pocket-cfo/internal/ui"
)

//go:embed pages.html
var pagesText string

var pages = ui.NewPages(pagesText)

type app struct {
	login *login.Login
}

// New returns the whole app.
func New(config login.Config) (http.Handler, error) {
	l, err := login.New(config)
	if err != nil {
		return nil, err
	}
	a := &app{login: l}

	private := http.NewServeMux()
	private.HandleFunc("GET /components", components)
	// Whoever is logged in already has nothing to do there.
	private.Handle("GET /login", http.RedirectHandler("/", http.StatusSeeOther))
	private.HandleFunc("/", notFound)

	public := http.NewServeMux()
	public.HandleFunc("GET /{$}", a.home)
	public.HandleFunc("GET /app.css", ui.ServeStylesheet)
	public.HandleFunc("POST /login", l.Start)
	public.HandleFunc("GET /auth/callback", l.Callback)
	public.HandleFunc("POST /logout", l.Logout)
	public.Handle("/", l.Require(private))
	return public, nil
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	user, ok := a.login.User(r)
	if !ok {
		login.ShowPage(w, http.StatusOK, "/", "")
		return
	}
	pages.Show(w, http.StatusOK, "home", struct{ User login.User }{user})
}

// notFound is also for a record of another company, so nobody can tell it from a missing one.
func notFound(w http.ResponseWriter, r *http.Request) {
	pages.Show(w, http.StatusNotFound, "not-found", struct{ User login.User }{login.CurrentUser(r)})
}

func components(w http.ResponseWriter, r *http.Request) {
	ui.ShowComponents(w, login.CurrentUser(r).Initials)
}
