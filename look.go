package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"
)

//go:embed app.css
var stylesheet []byte

//go:embed templates.html
var templateText string

var stylesheetVersion = func() string {
	sum := sha256.Sum256(stylesheet)
	return hex.EncodeToString(sum[:6])
}()

var templates = template.Must(template.New("").Funcs(template.FuncMap{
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
}).Parse(templateText))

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

func serveStylesheet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	if r.URL.Query().Get("v") == stylesheetVersion {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if _, err := w.Write(stylesheet); err != nil {
		log.Printf("write stylesheet: %v", err)
	}
}

type mode struct {
	Name, Class string
	Colours     []colour
}

type colour struct {
	Name, Use, Value, Contrast string
}

// palette says what each colour is for, and which colours it is used on or carries.
var palette = []struct {
	name, use string
	with      []string
}{
	{"background", "Page", nil},
	{"surface", "Panels", nil},
	{"surface-container", "Hovered rows, data", nil},
	{"on-surface", "Text", []string{"background", "surface", "surface-container"}},
	{"on-surface-variant", "Secondary text", []string{"background", "surface", "surface-container"}},
	{"outline", "Borders of controls", []string{"background", "surface"}},
	{"outline-variant", "Borders of panels", nil},
	{"primary", "Main buttons, links, keyboard ring", []string{"background", "surface"}},
	{"primary-hover", "Hovered", []string{"background", "surface", "on-primary"}},
	{"primary-pressed", "Pressed", []string{"background", "surface", "on-primary"}},
	{"on-primary", "Text on main buttons", []string{"primary"}},
	{"primary-container", "Issued", nil},
	{"on-primary-container", "Text on issued", []string{"primary-container"}},
	{"success", "Income, paid", []string{"background", "surface", "success-container"}},
	{"success-container", "Behind success", nil},
	{"error", "Errors, overdue, dangerous", []string{"background", "surface", "error-container"}},
	{"on-error", "Text on solid red", []string{"error"}},
	{"error-container", "Behind errors", nil},
	{"warning", "Warnings", []string{"background", "surface", "warning-container"}},
	{"warning-container", "Behind warnings", nil},
}

// modes reads the colours from the stylesheet, so the component page cannot differ from it.
var modes = func() []mode {
	light, dark := map[string]string{}, map[string]string{}
	for _, m := range regexp.MustCompile(`--([\w-]+): light-dark\((#\w{6}), (#\w{6})\);`).FindAllStringSubmatch(string(stylesheet), -1) {
		light[m[1]], dark[m[1]] = m[2], m[3]
	}
	describe := func(values map[string]string) []colour {
		var colours []colour
		for _, p := range palette {
			c := colour{Name: p.name, Use: p.use, Value: values[p.name]}
			lowest := math.Inf(1)
			for _, other := range p.with {
				lowest = min(lowest, contrast(values[p.name], values[other]))
			}
			if len(p.with) > 0 {
				// Rounded down, so the page never promises more than there is.
				c.Contrast = fmt.Sprintf("%.1f:1", math.Floor(lowest*10)/10)
			}
			colours = append(colours, c)
		}
		return colours
	}
	return []mode{{"Light mode", "light", describe(light)}, {"Dark mode", "dark", describe(dark)}}
}()

// contrast follows the definition in WCAG 2.
func contrast(a, b string) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func luminance(hex string) float64 {
	rgb, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		panic(err) // The colours are built in, so this shows at the first start.
	}
	part := func(shift int) float64 {
		v := float64(rgb>>shift&0xff) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*part(16) + 0.7152*part(8) + 0.0722*part(0)
}

func (a *app) components(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSession(r)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	show(w, http.StatusOK, "components", struct {
		Session *session
		Modes   []mode
	}{s, modes})
}
