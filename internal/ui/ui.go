package ui

import (
	"crypto/sha256"
	"crypto/sha512"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/web"
)

//go:embed components.html
var componentsText string

var stylesheetVersion = func() string {
	sum := sha256.Sum256(web.Stylesheet)
	return hex.EncodeToString(sum[:6])
}()

var stylesheetIntegrity = func() string {
	sum := sha512.Sum384(web.Stylesheet)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}()

var components = template.Must(template.New("").Funcs(template.FuncMap{
	// The version is part of the address, so a browser never shows an old stylesheet.
	"stylesheet": func() string { return "/app.css?v=" + stylesheetVersion },
	"integrity":  func() string { return stylesheetIntegrity },
	"kinds": func() []button {
		return []button{{Kind: "primary", Label: "Main"}, {Kind: "secondary", Label: "Secondary"}, {Kind: "danger", Label: "Dangerous"}}
	},
	"button":     func(kind, label string) button { return button{Kind: kind, Label: label} },
	"buttonIn":   func(state, kind, label string) button { return button{Kind: kind, Label: label, State: state} },
	"buttonOff":  func(kind, label string) button { return button{Kind: kind, Label: label, Off: true} },
	"link":       func(to, label string) link { return link{To: to, Label: label} },
	"barExample": func(initials string) Bar { return Bar{Initials: initials, Example: true} },
	"choices":    choices,
	"choiceIn": func(state string, value ColorScheme, chosen bool) choice {
		c := choiceOf(value)
		c.State, c.Chosen = state, chosen
		return c
	},
	"colorScheme": func() string { return string(system) },
	"message":     func(kind, text string) Message { return Message{Kind: kind, Text: text} },
	"linkIn":      func(state, label string) link { return link{To: "#", Label: label, State: state} },
}).Parse(web.Icons + componentsText))

// Pages holds its templates once for each colour mode, because every page needs the mode, whatever
// its data is.
type Pages struct {
	templates map[ColorScheme]*template.Template
}

func NewPages(text string) Pages {
	pages := Pages{map[ColorScheme]*template.Template{}}
	for _, scheme := range []ColorScheme{system, light, dark} {
		set := template.Must(components.Clone()).Funcs(template.FuncMap{"colorScheme": func() string { return string(scheme) }})
		pages.templates[scheme] = template.Must(set.Parse(text))
	}
	return pages
}

func (p Pages) Show(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := p.templates[chosenColorScheme(r)].ExecuteTemplate(w, name, data); err != nil {
		log.Printf("write page: %v", err)
	}
}

type Field struct {
	ID, Name, Label, Type, Value, Help, Error, State string
	Off                                              bool
}

func (f Field) DescribedBy() string {
	var ids []string
	if f.Help != "" {
		ids = append(ids, f.ID+"-help")
	}
	if f.Error != "" {
		ids = append(ids, f.ID+"-error")
	}
	return strings.Join(ids, " ")
}

type Table struct {
	Caption      string
	Columns      []Column
	Rows, Totals []Row
}

type Column struct {
	Label          string
	Numeric, Muted bool
}

type Row struct {
	Tone  string
	Cells []Cell
}

type Cell struct {
	Text, Status string
}

type namedCell struct {
	Column
	Cell
	Names bool
}

func (t Table) Named(row Row) []namedCell {
	cells := make([]namedCell, len(row.Cells))
	for i, cell := range row.Cells {
		cells[i] = namedCell{t.Columns[i], cell, i == 0}
	}
	return cells
}

type Message struct {
	Kind, Text string
}

type button struct {
	Kind, Label, State string
	Off                bool
}

type link struct {
	To, Label, State string
}

type Bar struct {
	Initials string
	// Path is where the user is, to come back to after switching the colours.
	Path    string
	Example bool
}

func NewBar(r *http.Request, initials string) Bar {
	return Bar{Initials: initials, Path: r.URL.RequestURI()}
}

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
