package main

import (
	"cmp"
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/db/migrations"
)

func main() {
	ctx := context.Background()
	owner, err := sql.Open("pgx", cmp.Or(os.Getenv("MIGRATION_DATABASE_URL"), db.LocalOwner))
	if err != nil {
		log.Fatal(err)
	}
	done, err := migrations.Run(ctx, owner)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("migrations done: %d", done)

	// A wrong address for the app stops the deployment here, while the old version still runs.
	app, err := db.Connect(ctx, cmp.Or(os.Getenv("DATABASE_URL"), db.LocalApp))
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Ping(ctx); err != nil {
		log.Fatalf("the app cannot use the database: %v", err)
	}
}
