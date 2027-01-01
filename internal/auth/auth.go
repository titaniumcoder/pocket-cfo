// Package auth is for authentication and authorization: who is logged in, and later what they may
// do. Other areas learn from it only that.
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

	"github.com/titaniumcoder/pocket-cfo/internal/ui"
)

const (
	stateCookie   = "login_state"
	sessionCookie = "session"
	sessionLength = 24 * time.Hour
)

//go:embed login.html
var pagesText string

var pages = ui.NewPages(pagesText)

// User is who is logged in. It is kept in the session cookie under these field names, so renaming
// one loses its value for everyone who is logged in.
type User struct {
	Name     string
	Initials string
	Avatar   string // The address of their picture, or empty.
	Login    string // What WorkOS said about the login, as JSON.
	Token    string // The content of the access token, as JSON.
}

// session is what the browser keeps, encrypted, in its cookie.
type session struct {
	User
	ID      string
	Expires time.Time
}

// Config is what Auth needs from outside. Tests replace Client and Now.
type Config struct {
	ClientID string
	APIKey   string
	BaseURL  string
	Client   *http.Client // Asks WorkOS.
	Now      func() time.Time
}

// Auth logs people in and out through WorkOS.
type Auth struct {
	config  Config
	cookies cipher.AEAD
}

// New checks the config and prepares everything for the login.
func New(config Config) (*Auth, error) {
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
	return &Auth{config: config, cookies: cookies}, nil
}

type userKey struct{}

// Require shows the login page instead of next, unless someone is logged in.
func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := a.readSession(r)
		if err != nil {
			to := "/" // A form is not sent again after the login.
			if r.Method == http.MethodGet {
				to = r.URL.RequestURI()
			}
			ShowPage(w, http.StatusUnauthorized, to, "")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, s.User)))
	})
}

// CurrentUser works only behind Require.
func CurrentUser(r *http.Request) User {
	return r.Context().Value(userKey{}).(User)
}

// User is for pages that are open to everybody. It says whether someone is logged in, and who.
func (a *Auth) User(r *http.Request) (User, bool) {
	s, err := a.readSession(r)
	if err != nil {
		return User{}, false
	}
	return s.User, true
}

// ownPage returns to if it is an address in this app, otherwise the start page.
func ownPage(to string) string {
	u, err := url.Parse(to)
	path, _, _ := strings.Cut(to, "?")
	// An address in this app starts with exactly one slash. Browsers read a backslash like a slash
	// and remove characters such as tabs, which url.Parse refuses.
	if err != nil || !strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//") || strings.Contains(path, `\`) {
		return "/"
	}
	// Nothing to see there, and whoever opens /login wants to log in.
	if u.Path == "/login" || u.Path == "/logout" {
		return "/"
	}
	return to
}

// Start sends the browser to WorkOS.
func (a *Auth) Start(w http.ResponseWriter, r *http.Request) {
	// The callback accepts only a login that was started in this browser.
	state := rand.Text()
	to := r.FormValue("to")
	if len(to) > 2000 { // A cookie holds about 4000 characters.
		to = "/"
	}
	a.setCookie(w, stateCookie, state+"."+base64.RawURLEncoding.EncodeToString([]byte(to)), 10*time.Minute)
	http.Redirect(w, r, a.authorizeURL(state), http.StatusSeeOther)
}

// Callback is where WorkOS sends the browser back to.
func (a *Auth) Callback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	var state string
	to := "/"
	if cookie, err := r.Cookie(stateCookie); err == nil {
		var encoded string
		state, encoded, _ = strings.Cut(cookie.Value, ".")
		if decoded, err := base64.RawURLEncoding.DecodeString(encoded); err == nil {
			to = ownPage(string(decoded))
		}
	}
	a.setCookie(w, stateCookie, "", -1)
	if state == "" || state != query.Get("state") {
		ShowPage(w, http.StatusBadRequest, to, "This login has expired. Please log in again.")
		return
	}
	if query.Get("code") == "" {
		log.Printf("login refused: %q", query.Get("error"))
		ShowPage(w, http.StatusBadRequest, to, "The login did not work. Please try again.")
		return
	}

	s, err := a.authenticate(r.Context(), query.Get("code"))
	if err != nil {
		log.Printf("login: %v", err)
		ShowPage(w, http.StatusBadGateway, to, "The login did not work. Please try again.")
		return
	}
	value, err := a.seal(s)
	if err != nil {
		log.Printf("login: %v", err)
		ShowPage(w, http.StatusInternalServerError, to, "The login did not work. Please try again.")
		return
	}
	a.setCookie(w, sessionCookie, value, sessionLength)
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// Logout ends the login here and at WorkOS.
func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSession(r)
	a.setCookie(w, sessionCookie, "", -1)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	// WorkOS has its own session. Without ending it, the next login would skip the login page.
	http.Redirect(w, r, a.logoutURL(s.ID), http.StatusSeeOther)
}

func (a *Auth) seal(s *session) (string, error) {
	plain, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(a.cookies.Seal(nil, nil, plain, nil)), nil
}

func (a *Auth) readSession(r *http.Request) (*session, error) {
	cookie, err := r.Cookie(sessionCookie)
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
	// Someone without a name, or a session from before there were initials.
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

// setCookie deletes the cookie when length is negative.
func (a *Auth) setCookie(w http.ResponseWriter, name, value string, length time.Duration) {
	maxAge := int(length.Seconds())
	if length < 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   strings.HasPrefix(a.config.BaseURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	})
}

// ShowPage shows the login page, which leads to the page to after the login.
func ShowPage(w http.ResponseWriter, status int, to, message string) {
	pages.Show(w, status, "login", struct{ To, Error string }{to, message})
}
