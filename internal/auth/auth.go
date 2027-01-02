package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/ui"
)

const (
	sessionLength = 24 * time.Hour

	// A cookie holds about 4000 characters.
	maxPathInCookie = 2000
)

//go:embed login.html
var pagesText string

var pages = ui.NewPages(pagesText)

// The session cookie holds these field names, so renaming one loses its value for everyone who is
// logged in.
type User struct {
	Name     string
	Initials string
	Avatar   string
	Login    string
	Token    string
}

type session struct {
	User
	ID      string
	Expires time.Time
}

type Config struct {
	ClientID string
	APIKey   string
	BaseURL  string
	Client   *http.Client
	Now      func() time.Time
}

type Authenticator struct {
	config        Config
	database      *db.DB
	cookies       cipher.AEAD
	secure        bool
	sessionCookie string
	stateCookie   string
}

func New(config Config, database *db.DB) (*Authenticator, error) {
	if config.ClientID == "" || config.APIKey == "" {
		return nil, errors.New("WORKOS_CLIENT_ID and WORKOS_API_KEY must be set")
	}
	// The cookie key comes from the API key, so a new API key logs everyone out.
	key := sha256.Sum256([]byte("pocket-cfo session cookie:" + config.APIKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	cookies, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	a := &Authenticator{config: config, database: database, cookies: cookies, sessionCookie: "session", stateCookie: "login_state"}
	// Another app under titaniumcoder.com can set cookies for all of it. A browser takes a __Host-
	// cookie only from this very address over HTTPS. Not on localhost: not every browser accepts
	// Secure cookies there.
	if strings.HasPrefix(config.BaseURL, "https://") {
		a.secure = true
		a.sessionCookie, a.stateCookie = "__Host-"+a.sessionCookie, "__Host-"+a.stateCookie
	}
	return a, nil
}

type userKey struct{}

func (a *Authenticator) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := a.readSession(r)
		if err != nil {
			to := "/" // A form is not sent again after the login.
			if r.Method == http.MethodGet {
				to = r.URL.RequestURI()
			}
			ShowLoginPage(w, http.StatusUnauthorized, to, "")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, s.User)))
	})
}

func CurrentUser(r *http.Request) User {
	return r.Context().Value(userKey{}).(User)
}

func (a *Authenticator) User(r *http.Request) (User, bool) {
	s, err := a.readSession(r)
	if err != nil {
		return User{}, false
	}
	return s.User, true
}

func ownPageOrStart(to string) string {
	u, err := url.Parse(to)
	path, _, _ := strings.Cut(to, "?")
	// An address in this app starts with exactly one slash. Browsers read a backslash like a slash
	// and remove characters such as tabs, which url.Parse refuses.
	if err != nil || !strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//") || strings.Contains(path, `\`) {
		return "/"
	}
	if u.Path == "/login" || u.Path == "/logout" {
		return "/"
	}
	return to
}

func (a *Authenticator) Start(w http.ResponseWriter, r *http.Request) {
	state := rand.Text()
	to := r.FormValue("to")
	if len(to) > maxPathInCookie {
		to = "/"
	}
	a.setCookie(w, a.stateCookie, state+"."+base64.RawURLEncoding.EncodeToString([]byte(to)), 10*time.Minute)
	http.Redirect(w, r, a.authorizeURL(state), http.StatusSeeOther)
}

func (a *Authenticator) Callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	state, to := a.startedLogin(r)
	a.deleteCookie(w, a.stateCookie)
	if state == "" || state != query.Get("state") {
		ShowLoginPage(w, http.StatusBadRequest, to, "This login has expired. Please log in again.")
		return
	}
	if query.Get("code") == "" {
		log.Printf("login refused: %q", query.Get("error"))
		ShowLoginPage(w, http.StatusBadRequest, to, "The login did not work. Please try again.")
		return
	}

	s, err := a.authenticate(r.Context(), query.Get("code"))
	if err != nil {
		log.Printf("login: %v", err)
		ShowLoginPage(w, http.StatusBadGateway, to, "The login did not work. Please try again.")
		return
	}
	value, err := a.seal(s)
	if err != nil {
		log.Printf("login: %v", err)
		ShowLoginPage(w, http.StatusInternalServerError, to, "The login did not work. Please try again.")
		return
	}
	a.setCookie(w, a.sessionCookie, value, sessionLength)
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (a *Authenticator) startedLogin(r *http.Request) (state, to string) {
	cookie, err := r.Cookie(a.stateCookie)
	if err != nil {
		return "", "/"
	}
	state, encoded, _ := strings.Cut(cookie.Value, ".")
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return state, "/"
	}
	return state, ownPageOrStart(string(decoded))
}

func (a *Authenticator) Logout(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSession(r)
	a.deleteCookie(w, a.sessionCookie)
	// Never "cookies": that would delete the cookies of all of titaniumcoder.com. Not "cache": it can
	// hold up the logout for seconds, and our pages are never cached.
	w.Header().Set("Clear-Site-Data", `"storage"`)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	// WorkOS has its own session. Without ending it, the next login would skip the login page.
	http.Redirect(w, r, a.logoutURL(s.ID), http.StatusSeeOther)
}

func (a *Authenticator) seal(s *session) (string, error) {
	plain, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(a.cookies.Seal(nil, nil, plain, nil)), nil
}

func (a *Authenticator) readSession(r *http.Request) (*session, error) {
	cookie, err := r.Cookie(a.sessionCookie)
	if err != nil {
		return nil, err
	}
	sealed, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return nil, err
	}
	plain, err := a.cookies.Open(nil, nil, sealed, nil)
	if err != nil {
		return nil, err
	}
	var s session
	if err := json.Unmarshal(plain, &s); err != nil {
		return nil, err
	}
	if !a.config.Now().Before(s.Expires) {
		return nil, errors.New("session has expired")
	}
	if s.Initials == "" {
		s.Initials = firstLetter(s.Name)
	}
	return &s, nil
}

func firstLetter(text string) string {
	for _, r := range strings.TrimSpace(text) {
		return strings.ToUpper(string(r))
	}
	return ""
}

func (a *Authenticator) setCookie(w http.ResponseWriter, name, value string, length time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(length.Seconds()),
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *Authenticator) deleteCookie(w http.ResponseWriter, name string) {
	a.setCookie(w, name, "", -time.Second)
}

func ShowLoginPage(w http.ResponseWriter, status int, to, message string) {
	pages.Show(w, status, "login", struct{ To, Error string }{to, message})
}
