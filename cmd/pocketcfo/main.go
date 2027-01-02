package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/app"
	"github.com/titaniumcoder/pocket-cfo/internal/auth"
	"github.com/titaniumcoder/pocket-cfo/internal/db"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	database, err := db.Connect(ctx, env("DATABASE_URL", db.LocalApp))
	if err != nil {
		log.Fatal(err)
	}
	if err := database.Ping(ctx); err != nil {
		log.Fatalf("the app cannot use the database: %v", err)
	}

	port := env("PORT", "8080")
	handler, err := app.New(auth.Config{
		ClientID: os.Getenv("WORKOS_CLIENT_ID"),
		APIKey:   os.Getenv("WORKOS_API_KEY"),
		BaseURL:  env("BASE_URL", "http://localhost:"+port),
		Client:   &http.Client{Timeout: 10 * time.Second},
		Now:      time.Now,
	}, db.New(database))
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
