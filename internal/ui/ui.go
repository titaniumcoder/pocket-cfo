// Package ui holds the components that all pages are made of, and the page that shows them.
package ui

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"

	"github.com/titaniumcoder/pocket-cfo/web"
)

//go:embed components.html
var componentsText string

var stylesheetVersion = func() string {
	sum := sha256.Sum256(web.Stylesheet)
	return hex.EncodeToString(sum[:6])
}()

var components = template.Must(template.New("").Funcs(template.FuncMap{
	// The version is part of the address, so a browser never shows an old stylesheet.
	"stylesheet": func() string { return "/app.css?v=" + stylesheetVersion },
	"kinds": func() []button {
		return []button{{Kind: "primary", Label: "Main"}, {Kind: "secondary", Label: "Secondary"}, {Kind: "danger", Label: "Dangerous"}}
	},
	"button":     func(kind, label string) button { return button{Kind: kind, Label: label} },
	"buttonIn":   func(state, kind, label string) button { return button{Kind: kind, Label: label, State: state} },
	"buttonOff":  func(kind, label string) button { return button{Kind: kind, Label: label, Off: true} },
	"link":       func(to, label string) link { return link{To: to, Label: label} },
	"bar":        func(initials string) bar { return bar{Initials: initials} },
	"barExample": func(initials string) bar { return bar{Initials: initials, Example: true} },
	"linkIn":     func(state, label string) link { return link{To: "#", Label: label, State: state} },
}).Parse(web.Icons + componentsText))

// Pages are the pages of one area.
type Pages struct {
	templates *template.Template
}

// NewPages reads pages that may use all components. It is for pages that are built in, so a
// mistake in them shows at the first start.
func NewPages(text string) Pages {
	return Pages{template.Must(template.Must(components.Clone()).Parse(text))}
}

// Show writes the page with this name.
func (p Pages) Show(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := p.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("write page: %v", err)
	}
}

// State shows a button or link as hover, pressed or focus. Only the component page sets it.
type button struct {
	Kind, Label, State string
	Off                bool
}

type link struct {
	To, Label, State string
}

// Example is a bar that only shows how it looks: its button does not log out.
type bar struct {
	Initials string
	Example  bool
}

// ServeStylesheet answers with the stylesheet.
func ServeStylesheet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	if r.URL.Query().Get("v") == stylesheetVersion {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if _, err := w.Write(web.Stylesheet); err != nil {
		log.Printf("write stylesheet: %v", err)
	}
}
