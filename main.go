package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const page = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>Pocket CFO</title>
<style>
:root { --bg: #f4f5f7; --panel: #ffffff; --line: #e3e5e9; --ink: #1a1a1a; --muted: #6b7684; --blue: #1a73e8; }
@media (prefers-color-scheme: dark) {
  :root { --bg: #15171a; --panel: #1c1f23; --line: #2a2e33; --ink: #eaeaea; --muted: #8b96a5; --blue: #8ab0f2; }
}
* { box-sizing: border-box; }
body { margin: 0; min-height: 100vh; min-height: 100dvh; display: grid; place-items: center; padding: 20px;
  background: var(--bg); color: var(--ink); font: 16px/1.5 system-ui, sans-serif; }
main { width: 100%; max-width: 420px; padding: 32px 24px; text-align: center;
  background: var(--panel); border: 1px solid var(--line); border-radius: 14px; }
h1 { margin: 0; font-size: 26px; line-height: 32px; letter-spacing: -0.01em; }
p { margin: 8px 0 0; color: var(--muted); }
span { display: block; width: 40px; height: 4px; margin: 0 auto 20px; border-radius: 9999px; background: var(--blue); }
</style>
</head>
<body>
<main>
<span></span>
<h1>Pocket CFO</h1>
<p>Will come soon.</p>
</main>
</body>
</html>
`

func home(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := io.WriteString(w, page); err != nil {
		log.Printf("write page: %v", err)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
