// Package seeds holds the demo data, which is never live.
package seeds

import (
	"context"
	"database/sql"
	"embed"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var Files embed.FS

func Load(ctx context.Context, database *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, database, Files, goose.WithDisableVersioning(true))
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
