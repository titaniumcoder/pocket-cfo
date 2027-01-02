package companies_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/titaniumcoder/pocket-cfo/internal/companies"
	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/testkit"
)

// The test spec is in docs/specs/companies.md. Each test has the title of its case.

func TestCompanies(t *testing.T) {
	t.Run("A company that I add is there when I look for it", func(t *testing.T) {
		t.Parallel()
		database := testkit.Database(t)
		added := addCompany(t, database, "Initech")
		found := companiesNamed(t, database, "Initech")
		if len(found) != 1 || found[0] != added {
			t.Errorf("found %v, want only %v", found, added)
		}
	})

	t.Run("A company without a name is refused", func(t *testing.T) {
		t.Parallel()
		database := testkit.Database(t)
		const onlySpaces = "   "
		err := database.Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) error {
			_, err := companies.New(tx).AddCompany(t.Context(), onlySpaces)
			return err
		})
		expectRefusedBy(t, err, "companies_name_check")
		if found := companiesNamed(t, database, onlySpaces); len(found) != 0 {
			t.Errorf("the company was added: %v", found)
		}
	})
}

func TestUsers(t *testing.T) {
	t.Run("The same login cannot become two users", func(t *testing.T) {
		t.Parallel()
		database := testkit.Database(t)
		if !addUser(t, database, companies.AddUserParams{WorkosID: "user_ada", Email: "ada@example.com", FirstName: "Ada"}) {
			t.Fatal("Ada was not added")
		}
		ada := userWithLogin(t, database, "user_ada")
		if addUser(t, database, companies.AddUserParams{WorkosID: "user_ada", Email: "eve@example.com", FirstName: "Eve"}) {
			t.Error("the second user was added")
		}
		if now := userWithLogin(t, database, "user_ada"); now != ada {
			t.Errorf("Ada is now %v, was %v", now, ada)
		}
	})
}

func addCompany(t *testing.T, database *db.DB, name string) (added companies.Company) {
	t.Helper()
	err := database.Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) (err error) {
		added, err = companies.New(tx).AddCompany(t.Context(), name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return added
}

func companiesNamed(t *testing.T, database *db.DB, name string) (found []companies.Company) {
	t.Helper()
	err := database.Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) (err error) {
		found, err = companies.New(tx).CompaniesByName(t.Context(), name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func addUser(t *testing.T, database *db.DB, user companies.AddUserParams) bool {
	t.Helper()
	var added int64
	err := database.Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) (err error) {
		added, err = companies.New(tx).AddUser(t.Context(), user)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return added == 1
}

func userWithLogin(t *testing.T, database *db.DB, workosID string) (found companies.User) {
	t.Helper()
	err := database.Transaction(t.Context(), db.NoCompany, func(tx pgx.Tx) (err error) {
		found, err = companies.New(tx).UserByWorkOSID(t.Context(), workosID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func expectRefusedBy(t *testing.T, err error, rule string) {
	t.Helper()
	var refused *pgconn.PgError
	if !errors.As(err, &refused) || refused.ConstraintName != rule {
		t.Errorf("got %v, want it refused by %s", err, rule)
	}
}
