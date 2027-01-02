package testkit

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/db/migrations"
	"github.com/titaniumcoder/pocket-cfo/internal/db/seeds"
)

const (
	testDatabaseApp   = "postgres://pocketcfo_app:local@localhost:5432/pocketcfo_test"
	testDatabaseOwner = "postgres://pocketcfo_owner:local@localhost:5432/pocketcfo_test"
)

var builtOnce = sync.OnceValue(func() error { return buildTestDatabase(context.Background()) })

var databases sync.Map

// Database has the demo data. What the test changes in it is rolled back at the end. All browsers
// of a test, and the test itself, use the same one.
func Database(t *testing.T) *db.DB {
	t.Helper()
	if database, ok := databases.Load(t); ok {
		return database.(*db.DB)
	}
	if err := builtOnce(); err != nil {
		t.Fatalf("The tests need Postgres. Start it with: sudo docker compose up -d --wait\n%v", err)
	}
	pool, err := db.Connect(context.Background(), testDatabaseApp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		databases.Delete(t)
		if err := tx.Rollback(context.Background()); err != nil {
			t.Errorf("roll back the test: %v", err)
		}
	})
	database := db.New(&oneAtATime{tx: tx})
	databases.Store(t, database)
	return database
}

// The app answers requests at the same time, but a transaction can do only one thing at a time.
type oneAtATime struct {
	busy sync.Mutex
	tx   pgx.Tx
}

func (o *oneAtATime) Begin(ctx context.Context) (pgx.Tx, error) {
	o.busy.Lock()
	tx, err := o.tx.Begin(ctx)
	if err != nil {
		o.busy.Unlock()
		return nil, err
	}
	return &turn{Tx: tx, done: sync.OnceFunc(o.busy.Unlock)}, nil
}

type turn struct {
	pgx.Tx
	done func()
}

func (t *turn) Commit(ctx context.Context) error {
	defer t.done()
	return t.Tx.Commit(ctx)
}

func (t *turn) Rollback(ctx context.Context) error {
	defer t.done()
	return t.Tx.Rollback(ctx)
}

func buildTestDatabase(ctx context.Context) error {
	owner, err := sql.Open("pgx", testDatabaseOwner)
	if err != nil {
		return err
	}
	defer func() { _ = owner.Close() }()
	// Go runs the tests of each package as its own program, at the same time. Closing the
	// connection gives the lock back.
	locked, err := owner.Conn(ctx)
	if err != nil {
		return err
	}
	if _, err := locked.ExecContext(ctx, "select pg_advisory_lock(1)"); err != nil {
		return err
	}

	wanted, err := contentHash(migrations.Files, seeds.Files)
	if err != nil {
		return err
	}
	var built sql.NullString
	if err := locked.QueryRowContext(ctx, "select obj_description('public'::regnamespace)").Scan(&built); err != nil {
		return err
	}
	if built.String == wanted {
		return nil
	}
	if _, err := locked.ExecContext(ctx, "drop schema public cascade; create schema public"); err != nil {
		return err
	}
	if _, err := migrations.Run(ctx, owner); err != nil {
		return err
	}
	if err := seeds.Load(ctx, owner); err != nil {
		return err
	}
	_, err = locked.ExecContext(ctx, fmt.Sprintf("comment on schema public is '%s'", wanted))
	return err
}

func contentHash(folders ...embed.FS) (string, error) {
	hash := sha256.New()
	for _, folder := range folders {
		names, err := fs.Glob(folder, "*.sql")
		if err != nil {
			return "", err
		}
		for _, name := range names {
			content, err := folder.ReadFile(name)
			if err != nil {
				return "", err
			}
			_, _ = fmt.Fprintf(hash, "%s %d\n%s", name, len(content), content)
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
