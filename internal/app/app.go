package app

import (
	_ "embed"
	"net/http"

	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/ui"
)

//go:embed pages.html
var pagesText string

var pages = ui.NewPages(pagesText)

type app struct {
	authenticator *auth.Authenticator
	database      *db.DB
}

func New(config auth.Config, database *db.DB) (http.Handler, error) {
	authenticator, err := auth.New(config)
	if err != nil {
		return nil, err
	}
	a := &app{authenticator: authenticator, database: database}

	private := http.NewServeMux()
	private.HandleFunc("GET /components", components)
	private.Handle("GET /login", http.RedirectHandler("/", http.StatusSeeOther))
	private.HandleFunc("/", notFound)

	public := http.NewServeMux()
	public.HandleFunc("GET /{$}", a.home)
	for _, file := range ui.Files {
		public.Handle("GET "+file.Path, file)
	}
	public.HandleFunc("POST /login", authenticator.Start)
	public.HandleFunc("GET /auth/callback", authenticator.Callback)
	public.HandleFunc("POST /logout", authenticator.Logout)
	public.Handle("/", authenticator.Require(private))
	// It lets every GET through, so a GET must never change anything.
	forms := http.NewCrossOriginProtection()
	forms.SetDenyHandler(http.HandlerFunc(refused))
	return withSecurityHeaders(config.BaseURL, forms.Handler(public)), nil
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

// refused has no top bar: a browser does not send the login cookie along from another site, so the
// app cannot tell who is asking.
func refused(w http.ResponseWriter, _ *http.Request) {
	pages.Show(w, http.StatusForbidden, "refused", nil)
}

func components(w http.ResponseWriter, r *http.Request) {
	ui.ShowComponents(w, auth.CurrentUser(r).Initials, r.URL.Query().Has("messages"))
}
