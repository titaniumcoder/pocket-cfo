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
	"html/template"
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

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>Pocket CFO</title>
<style>
:root { --bg: #f4f5f7; --panel: #ffffff; --line: #e3e5e9; --ink: #1a1a1a; --muted: #6b7684; --blue: #1a73e8; --on-blue: #ffffff; --red: #dd3333; }
@media (prefers-color-scheme: dark) {
  :root { --bg: #15171a; --panel: #1c1f23; --line: #2a2e33; --ink: #eaeaea; --muted: #8b96a5; --blue: #8ab0f2; --on-blue: #0d1b33; --red: #f87171; }
}
* { box-sizing: border-box; }
body { margin: 0; min-height: 100vh; min-height: 100dvh; display: grid; place-items: center; padding: 20px;
  background: var(--bg); color: var(--ink); font: 16px/1.5 system-ui, sans-serif; }
main { width: 100%; min-width: 0; max-width: 420px; padding: 32px 24px; text-align: center;
  background: var(--panel); border: 1px solid var(--line); border-radius: 14px; }
main.wide { max-width: 720px; }
h1 { margin: 0; font-size: 26px; line-height: 32px; letter-spacing: -0.01em; overflow-wrap: anywhere; }
h2 { margin: 28px 0 8px; font-size: 17px; line-height: 24px; text-align: left; }
p { margin: 8px 0 0; color: var(--muted); }
p.error { color: var(--red); }
pre { margin: 0; padding: 16px; overflow-x: auto; text-align: left; font-size: 13px;
  background: var(--bg); border: 1px solid var(--line); border-radius: 8px; }
form { margin: 24px 0 0; }
button { min-height: 44px; padding: 0 24px; font: inherit; font-weight: 600; cursor: pointer;
  color: var(--on-blue); background: var(--blue); border: 0; border-radius: 8px; }
span { display: block; width: 40px; height: 4px; margin: 0 auto 20px; border-radius: 9999px; background: var(--blue); }
</style>
</head>
<body>
{{if .Session}}
<main class="wide">
<span></span>
<h1>Hello {{.Session.Name}}</h1>
<p>This is what WorkOS told us about you.</p>
<form method="post" action="/logout"><button>Log out</button></form>
<h2>Login</h2>
<pre>{{.Session.Login}}</pre>
<h2>Access token</h2>
<pre>{{.Session.Token}}</pre>
</main>
{{else}}
<main>
<span></span>
<h1>Pocket CFO</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}
<form method="post" action="/login"><button>Log in</button></form>
</main>
{{end}}
</body>
</html>
`))

// session is what the browser keeps, encrypted, in its cookie.
type session struct {
	Name    string
	ID      string
	Login   string
	Token   string
	Expires time.Time
}

type app struct {
	clientID string
	apiKey   string
	baseURL  string
	cookies  cipher.AEAD
	client   *http.Client
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	s, _ := a.readSession(r)
	render(w, http.StatusOK, s, "")
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	// The callback accepts only a login that was started in this browser.
	state := rand.Text()
	a.setCookie(w, stateCookie, state, 10*time.Minute)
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
	state, err := r.Cookie(stateCookie)
	a.setCookie(w, stateCookie, "", -1)
	if err != nil || state.Value == "" || state.Value != query.Get("state") {
		render(w, http.StatusBadRequest, nil, "This login has expired. Please log in again.")
		return
	}
	if query.Get("code") == "" {
		log.Printf("login refused: %q", query.Get("error"))
		render(w, http.StatusBadRequest, nil, "The login did not work. Please try again.")
		return
	}

	s, err := a.authenticate(r.Context(), query.Get("code"))
	if err != nil {
		log.Printf("login: %v", err)
		render(w, http.StatusBadGateway, nil, "The login did not work. Please try again.")
		return
	}
	value, err := a.seal(s)
	if err != nil {
		log.Printf("login: %v", err)
		render(w, http.StatusInternalServerError, nil, "The login did not work. Please try again.")
		return
	}
	a.setCookie(w, sessionCookie, value, sessionLength)
	http.Redirect(w, r, "/", http.StatusSeeOther)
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
		Name:    name,
		ID:      claims.SessionID,
		Login:   string(login),
		Token:   prettyToken.String(),
		Expires: time.Now().Add(sessionLength),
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
	if time.Now().After(s.Expires) {
		return nil, errors.New("session has expired")
	}
	return &s, nil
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

func render(w http.ResponseWriter, status int, s *session, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	err := page.Execute(w, struct {
		Session *session
		Error   string
	}{s, message})
	if err != nil {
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
	}, nil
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

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /auth/callback", a.callback)
	mux.HandleFunc("POST /logout", a.logout)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
