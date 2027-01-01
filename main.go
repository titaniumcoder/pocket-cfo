package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	workosURL     = "https://api.workos.com/user_management"
	stateCookie   = "login_state"
	sessionCookie = "session"
	sessionLength = 24 * time.Hour
)

// session is what the browser keeps, encrypted, in its cookie.
type session struct {
	Name     string
	Initials string
	ID       string
	Login    string
	Token    string
	Expires  time.Time
}

type app struct {
	clientID string
	apiKey   string
	baseURL  string
	cookies  cipher.AEAD
	client   *http.Client
	now      func() time.Time
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSession(r)
	if err != nil {
		showLogin(w, http.StatusOK, "/", "")
		return
	}
	show(w, http.StatusOK, "home", struct{ Session *session }{s})
}

// notFound is also for a record of another company, so nobody can tell it from a missing one.
func (a *app) notFound(w http.ResponseWriter, r *http.Request) {
	show(w, http.StatusNotFound, "not-found", struct{ Session *session }{sessionOf(r)})
}

type sessionKey struct{}

// requireLogin shows the login page instead of next, unless someone is logged in.
func (a *app) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := a.readSession(r)
		if err != nil {
			to := "/" // A form is not sent again after the login.
			if r.Method == http.MethodGet {
				to = r.URL.RequestURI()
			}
			showLogin(w, http.StatusUnauthorized, to, "")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, s)))
	})
}

// sessionOf works only behind requireLogin.
func sessionOf(r *http.Request) *session {
	return r.Context().Value(sessionKey{}).(*session)
}

// ownPage returns to if it is an address in this app, otherwise the start page.
func ownPage(to string) string {
	u, err := url.Parse(to)
	path, _, _ := strings.Cut(to, "?")
	// Browsers read a backslash like a slash, so "/\example.com" is another site too.
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//") || strings.Contains(path, `\`) {
		return "/"
	}
	// Nothing to see there, and whoever opens /login wants to log in.
	if u.Path == "/login" || u.Path == "/logout" {
		return "/"
	}
	return to
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	// The callback accepts only a login that was started in this browser.
	state := rand.Text()
	to := r.FormValue("to")
	if len(to) > 2000 { // A cookie holds about 4000 characters.
		to = "/"
	}
	a.setCookie(w, stateCookie, state+"."+base64.RawURLEncoding.EncodeToString([]byte(to)), 10*time.Minute)
	http.Redirect(w, r, workosURL+"/authorize?"+url.Values{
		"client_id":     {a.clientID},
		"redirect_uri":  {a.baseURL + "/auth/callback"},
		"response_type": {"code"},
		"provider":      {"authkit"},
		"state":         {state},
	}.Encode(), http.StatusSeeOther)
}

func (a *app) callback(w http.ResponseWriter, r *http.Request) {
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
		showLogin(w, http.StatusBadRequest, to, "This login has expired. Please log in again.")
		return
	}
	if query.Get("code") == "" {
		log.Printf("login refused: %q", query.Get("error"))
		showLogin(w, http.StatusBadRequest, to, "The login did not work. Please try again.")
		return
	}

	s, err := a.authenticate(r.Context(), query.Get("code"))
	if err != nil {
		log.Printf("login: %v", err)
		showLogin(w, http.StatusBadGateway, to, "The login did not work. Please try again.")
		return
	}
	value, err := a.seal(s)
	if err != nil {
		log.Printf("login: %v", err)
		showLogin(w, http.StatusInternalServerError, to, "The login did not work. Please try again.")
		return
	}
	a.setCookie(w, sessionCookie, value, sessionLength)
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSession(r)
	a.setCookie(w, sessionCookie, "", -1)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	// WorkOS has its own session. Without ending it, the next login would skip the login page.
	http.Redirect(w, r, workosURL+"/sessions/logout?"+url.Values{
		"session_id": {s.ID},
		"return_to":  {a.baseURL + "/"},
	}.Encode(), http.StatusSeeOther)
}

// authenticate exchanges the code from the callback for the user's data.
func (a *app) authenticate(ctx context.Context, code string) (*session, error) {
	body, err := json.Marshal(map[string]string{
		"client_id":     a.clientID,
		"client_secret": a.apiKey,
		"grant_type":    "authorization_code",
		"code":          code,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, workosURL+"/authenticate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("WorkOS answered %s", res.Status)
	}

	var answer struct {
		User        json.RawMessage `json:"user"`
		Method      string          `json:"authentication_method"`
		AccessToken string          `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("read WorkOS answer: %w", err)
	}
	var user struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := json.Unmarshal(answer.User, &user); err != nil {
		return nil, fmt.Errorf("read user: %w", err)
	}

	// The token comes straight from WorkOS over HTTPS, so its signature needs no check here.
	parts := strings.Split(answer.AccessToken, ".")
	if len(parts) != 3 {
		return nil, errors.New("access token is not a JWT")
	}
	token, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("read access token: %w", err)
	}
	var claims struct {
		SessionID string `json:"sid"`
	}
	if err := json.Unmarshal(token, &claims); err != nil {
		return nil, fmt.Errorf("read access token: %w", err)
	}

	login, err := json.MarshalIndent(map[string]any{
		"authentication_method": answer.Method,
		"user":                  answer.User,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	var prettyToken bytes.Buffer
	if err := json.Indent(&prettyToken, token, "", "  "); err != nil {
		return nil, err
	}
	name := user.FirstName
	if name == "" {
		name = user.Email
	}
	return &session{
		Name:     name,
		Initials: firstLetter(user.FirstName) + firstLetter(user.LastName),
		ID:       claims.SessionID,
		Login:    string(login),
		Token:    prettyToken.String(),
		Expires:  a.now().Add(sessionLength),
	}, nil
}

func (a *app) seal(s *session) (string, error) {
	plain, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(a.cookies.Seal(nil, nil, plain, nil)), nil
}

func (a *app) readSession(r *http.Request) (*session, error) {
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
	if !a.now().Before(s.Expires) {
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
func (a *app) setCookie(w http.ResponseWriter, name, value string, length time.Duration) {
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
		Secure:   strings.HasPrefix(a.baseURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	})
}

// showLogin shows the login page, which leads to the page to after the login.
func showLogin(w http.ResponseWriter, status int, to, message string) {
	show(w, status, "login", struct{ To, Error string }{to, message})
}

func show(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("write page: %v", err)
	}
}

func newApp(clientID, apiKey, baseURL string) (*app, error) {
	if clientID == "" || apiKey == "" {
		return nil, errors.New("WORKOS_CLIENT_ID and WORKOS_API_KEY must be set")
	}
	// The cookie key comes from the API key, so a new API key logs everyone out.
	key := sha256.Sum256([]byte("pocket-cfo session cookie:" + apiKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	cookies, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &app{
		clientID: clientID,
		apiKey:   apiKey,
		baseURL:  baseURL,
		cookies:  cookies,
		client:   &http.Client{Timeout: 10 * time.Second},
		now:      time.Now,
	}, nil
}

func (a *app) routes() http.Handler {
	private := http.NewServeMux()
	private.HandleFunc("GET /components", a.components)
	// Whoever is logged in already has nothing to do there.
	private.Handle("GET /login", http.RedirectHandler("/", http.StatusSeeOther))
	private.HandleFunc("/", a.notFound)

	public := http.NewServeMux()
	public.HandleFunc("GET /{$}", a.home)
	public.HandleFunc("GET /app.css", serveStylesheet)
	public.HandleFunc("POST /login", a.login)
	public.HandleFunc("GET /auth/callback", a.callback)
	public.HandleFunc("POST /logout", a.logout)
	public.Handle("/", a.requireLogin(private))
	return public
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	port := env("PORT", "8080")
	a, err := newApp(os.Getenv("WORKOS_CLIENT_ID"), os.Getenv("WORKOS_API_KEY"), env("BASE_URL", "http://localhost:"+port))
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           a.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
