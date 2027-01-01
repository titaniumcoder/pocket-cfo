package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const workosURL = "https://api.workos.com/user_management"

// authorizeURL is the login page of WorkOS. It sends state back with the answer.
func (a *Auth) authorizeURL(state string) string {
	return workosURL + "/authorize?" + url.Values{
		"client_id":     {a.config.ClientID},
		"redirect_uri":  {a.config.BaseURL + "/auth/callback"},
		"response_type": {"code"},
		"provider":      {"authkit"},
		"state":         {state},
	}.Encode()
}

// logoutURL ends the session at WorkOS and leads back to the start page.
func (a *Auth) logoutURL(sessionID string) string {
	return workosURL + "/sessions/logout?" + url.Values{
		"session_id": {sessionID},
		"return_to":  {a.config.BaseURL + "/"},
	}.Encode()
}

// authenticate exchanges the code from the callback for the user's data.
func (a *Auth) authenticate(ctx context.Context, code string) (*session, error) {
	body, err := json.Marshal(map[string]string{
		"client_id":     a.config.ClientID,
		"client_secret": a.config.APIKey,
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
	res, err := a.config.Client.Do(req)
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
		Picture   string `json:"profile_picture_url"`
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
		User: User{
			Name:     name,
			Initials: firstLetter(user.FirstName) + firstLetter(user.LastName),
			Avatar:   user.Picture,
			Login:    string(login),
			Token:    prettyToken.String(),
		},
		ID:      claims.SessionID,
		Expires: a.config.Now().Add(sessionLength),
	}, nil
}
