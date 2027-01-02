package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	LocalApp   = "postgres://pocketcfo_app:local@localhost:5432/pocketcfo_dev"
	LocalOwner = "postgres://pocketcfo_owner:local@localhost:5432/pocketcfo_dev"
)

const NoCompany = ""

type DB struct {
	source Source
}

// Source is a pool, or in the tests a transaction that is rolled back at the end.
type Source interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

func New(source Source) *DB {
	return &DB{source}
}

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 5
	// Neon goes to sleep only when nothing is connected.
	config.MaxConnIdleTime = time.Minute
	config.AfterConnect = refuseRoleAroundTenantLocks
	return pgxpool.NewWithConfig(ctx, config)
}

// Transaction always sets the company, also to none: in a test, many transactions share one outer
// transaction, and the company of an earlier one would still be set.
func (d *DB) Transaction(ctx context.Context, company string, work func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, d.source, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "select set_config('app.company_id', $1, true)", company); err != nil {
			return err
		}
		return work(tx)
	})
}

func refuseRoleAroundTenantLocks(ctx context.Context, connection *pgx.Conn) error {
	var unsafe bool
	err := connection.QueryRow(ctx, `
		select exists (
			select from pg_roles
			where (rolsuper or rolbypassrls) and pg_has_role(current_user, oid, 'member')
		) or exists (
			select from pg_class
			where relkind in ('r', 'p') and pg_has_role(current_user, relowner, 'member')
		)`).Scan(&unsafe)
	if err != nil {
		return err
	}
	if unsafe {
		return errors.New("this database role can get around the tenant locks, use pocketcfo_app")
	}
	return nil
}
