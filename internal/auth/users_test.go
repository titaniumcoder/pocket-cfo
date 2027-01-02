package auth_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

func TestSavedUsers(t *testing.T) {
	onlyEmail := map[string]any{"id": "user_01TEST", "email": "ada@example.com"}
	everything := map[string]any{
		"id": "user_01TEST", "email": "ada@example.com", "first_name": "Ada", "last_name": "Dunn",
		"profile_picture_url": "https://example.com/ada.png",
	}

	t.Run("When I log in for the first time, I am saved as a user", func(t *testing.T) {
		t.Parallel()
		testkit.OpenAs(t, everything).LogIn()
		expectOnlyUser(t, savedUser{Email: "ada@example.com", Picture: "https://example.com/ada.png"}, time.Now())
	})

	t.Run("When I log in again, I am still the same user", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenAs(t, everything)
		b.LogIn()
		b.Visit("/")
		b.LogOut()
		b.ChangeAtWorkOS("email", "ada@example.org")
		b.ChangeAtWorkOS("profile_picture_url", "https://example.com/new.png")
		b.SetClockAhead(3 * time.Hour)
		b.LogIn()
		expectOnlyUser(t, savedUser{Email: "ada@example.org", Picture: "https://example.com/new.png"}, time.Now().Add(3*time.Hour))
	})

	t.Run("Someone without a picture can log in and is saved", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenAs(t, onlyEmail)
		b.LogIn()
		b.Visit("/")
		b.ExpectText("Hello ada@example.com")
		expectOnlyUser(t, savedUser{Email: "ada@example.com"}, time.Now())
	})
}

type savedUser struct{ Email, FirstName, LastName, Picture string }

func expectOnlyUser(t *testing.T, want savedUser, lastLogin time.Time) {
	t.Helper()
	type row struct {
		savedUser
		LastLogin time.Time
	}
	var saved []row
	err := testkit.Database(t).Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) error {
		rows, err := tx.Query(t.Context(), `
			select email, coalesce(first_name, ''), coalesce(last_name, ''), coalesce(avatar_url, ''), last_login_at
			from users`)
		if err != nil {
			return err
		}
		saved, err = pgx.CollectRows(rows, pgx.RowToStructByPos[row])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || saved[0].savedUser != want {
		t.Fatalf("saved users: %+v, want only %+v", saved, want)
	}
	if away := lastLogin.Sub(saved[0].LastLogin).Abs(); away > time.Minute {
		t.Errorf("the last login is %v, want about %v", saved[0].LastLogin, lastLogin)
	}
}
