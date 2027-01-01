// Command pocketcfo is the web app.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/app"
	"github.com/titaniumcoder/pocket-cfo/internal/login"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	port := env("PORT", "8080")
	handler, err := app.New(login.Config{
		ClientID: os.Getenv("WORKOS_CLIENT_ID"),
		APIKey:   os.Getenv("WORKOS_API_KEY"),
		BaseURL:  env("BASE_URL", "http://localhost:"+port),
		Client:   &http.Client{Timeout: 10 * time.Second},
		Now:      time.Now,
	})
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
