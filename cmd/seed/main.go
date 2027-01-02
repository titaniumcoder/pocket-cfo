package main

import (
	"context"
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/titaniumcoder/pocket-cfo/internal/db"
	"github.com/titaniumcoder/pocket-cfo/internal/db/seeds"
)

func main() {
	owner, err := sql.Open("pgx", db.LocalOwner)
	if err != nil {
		log.Fatal(err)
	}
	if err := seeds.Load(context.Background(), owner); err != nil {
		log.Fatal(err)
	}
	log.Print("demo data loaded")
}
