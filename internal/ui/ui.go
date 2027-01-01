package ui

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/titaniumcoder/pocket-cfo/web"
)

//go:embed components.html
var componentsText string

var components = template.Must(template.New("").Funcs(template.FuncMap{
	"stylesheet":      func() File { return stylesheet },
	"printStylesheet": func() File { return printStylesheet },
	"script":          func() File { return script },
	"kinds": func() []button {
		return []button{{Kind: "primary", Label: "Main"}, {Kind: "secondary", Label: "Secondary"}, {Kind: "danger", Label: "Dangerous"}}
	},
	"button":     func(kind, label string) button { return button{Kind: kind, Label: label} },
	"buttonIn":   func(state, kind, label string) button { return button{Kind: kind, Label: label, State: state} },
	"buttonOff":  func(kind, label string) button { return button{Kind: kind, Label: label, Off: true} },
	"link":       func(to, label string) link { return link{To: to, Label: label} },
	"bar":        func(initials string) bar { return bar{Initials: initials} },
	"barExample": func(initials string) bar { return bar{Initials: initials, Example: true} },
	"message":    func(kind, text string) Message { return Message{Kind: kind, Text: text} },
	"linkIn":     func(state, label string) link { return link{To: "#", Label: label, State: state} },
}).Parse(web.Icons + componentsText))

type Pages struct {
	templates *template.Template
}

func NewPages(text string) Pages {
	return Pages{template.Must(template.Must(components.Clone()).Parse(text))}
}

func (p Pages) Show(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := p.templates.ExecuteTemplate(w, name, data); err != nil {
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

type bar struct {
	Initials string
	Example  bool
}
