package auth_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

func TestSavedUsers(t *testing.T) {
	t.Run("When I log in for the first time, I am saved as a user", func(t *testing.T) {
		t.Parallel()
		testkit.OpenAs(t, map[string]any{
			"id": "user_01TEST", "email": "ada@example.com", "first_name": "Ada", "last_name": "Dunn",
			"profile_picture_url": "https://example.com/ada.png",
		}).LogIn()
		expectUsers(t, savedUser{"ada@example.com", "Ada", "Dunn", "https://example.com/ada.png"})
	})

	t.Run("When I log in again, I am still the same user", func(t *testing.T) {
		t.Parallel()
		b := testkit.Open(t)
		b.LogIn()
		b.Visit("/")
		b.LogOut()
		b.LogIn()
		expectUsers(t, savedUser{"ada.with.a.long.address@example.com", "Ada", "Dunn", "nothing"})
	})

	t.Run("Someone without a name and a picture can log in and is saved", func(t *testing.T) {
		t.Parallel()
		b := testkit.OpenAs(t, map[string]any{"id": "user_01TEST", "email": "ada@example.com", "first_name": nil, "last_name": nil})
		b.LogIn()
		b.Visit("/")
		b.ExpectText("Hello ada@example.com")
		expectUsers(t, savedUser{"ada@example.com", "nothing", "nothing", "nothing"})
	})
}

type savedUser struct{ Email, FirstName, LastName, Avatar string }

func expectUsers(t *testing.T, want savedUser) {
	t.Helper()
	err := testkit.Database(t).Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) error {
		rows, err := tx.Query(t.Context(), `
			select email, coalesce(first_name, 'nothing'), coalesce(last_name, 'nothing'), coalesce(avatar_url, 'nothing')
			from users`)
		if err != nil {
			return err
		}
		saved, err := pgx.CollectRows(rows, pgx.RowToStructByPos[savedUser])
		if err != nil {
			return err
		}
		if len(saved) != 1 || saved[0] != want {
			t.Errorf("saved users: %q, want only %q", saved, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
