package migrations

import (
	"context"
	"database/sql"
	"embed"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed *.sql
var Files embed.FS

func Run(ctx context.Context, database *sql.DB) (int, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return 0, err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, database, Files, goose.WithSessionLocker(locker))
	if err != nil {
		return 0, err
	}
	done, err := provider.Up(ctx)
	return len(done), err
}
