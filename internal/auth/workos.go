package auth

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/titaniumcoder/pocket-cfo/internal/companies"
	"github.com/titaniumcoder/pocket-cfo/internal/db"
)

const workosURL = "https://api.workos.com/user_management"

func (a *Authenticator) authorizeURL(state string) string {
	return workosURL + "/authorize?" + url.Values{
		"client_id":     {a.config.ClientID},
		"redirect_uri":  {a.config.BaseURL + "/auth/callback"},
		"response_type": {"code"},
		"provider":      {"authkit"},
		"state":         {state},
	}.Encode()
}

func (a *Authenticator) logoutURL(sessionID string) string {
	return workosURL + "/sessions/logout?" + url.Values{
		"session_id": {sessionID},
		"return_to":  {a.config.BaseURL + "/"},
	}.Encode()
}

func (a *Authenticator) authenticate(ctx context.Context, code string) (*session, error) {
	answer, err := a.exchangeCode(ctx, code)
	if err != nil {
		return nil, err
	}
	var user struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Picture   string `json:"profile_picture_url"`
	}
	if err := json.Unmarshal(answer.User, &user); err != nil {
		return nil, fmt.Errorf("read user: %w", err)
	}
	if err := a.saveLogin(ctx, user.ID, user.Email, user.Picture); err != nil {
		return nil, fmt.Errorf("save login: %w", err)
	}
	token, err := tokenContent(answer.AccessToken)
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
	return &session{
		User: User{
			Name:     cmp.Or(user.FirstName, user.Email),
			Initials: firstLetter(user.FirstName) + firstLetter(user.LastName),
			Avatar:   user.Picture,
			Login:    string(login),
			Token:    prettyToken.String(),
		},
		ID:      claims.SessionID,
		Expires: a.config.Now().Add(sessionLength),
	}, nil
}

// saveLogin does not take over the name: the user enters it in the app, and WorkOS should know as
// little as possible. Who may log in is decided by WorkOS.
func (a *Authenticator) saveLogin(ctx context.Context, workosID, email, picture string) error {
	return a.database.Transaction(ctx, db.NoCompany, func(tx pgx.Tx) error {
		users := companies.New(tx)
		if _, err := users.AddUser(ctx, companies.AddUserParams{WorkosID: workosID, Email: email}); err != nil {
			return err
		}
		return users.SaveLogin(ctx, companies.SaveLoginParams{
			WorkosID:  workosID,
			Email:     email,
			AvatarUrl: picture,
			At:        pgtype.Timestamptz{Time: a.config.Now(), Valid: true},
		})
	})
}

type workosAnswer struct {
	User        json.RawMessage `json:"user"`
	Method      string          `json:"authentication_method"`
	AccessToken string          `json:"access_token"`
}

func (a *Authenticator) exchangeCode(ctx context.Context, code string) (*workosAnswer, error) {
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
	var answer workosAnswer
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("read WorkOS answer: %w", err)
	}
	return &answer, nil
}

// The token comes straight from WorkOS over HTTPS, so its signature needs no check here.
func tokenContent(token string) ([]byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("not a JWT")
	}
	return base64.RawURLEncoding.DecodeString(parts[1])
}
