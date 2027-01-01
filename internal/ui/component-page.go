package ui

import (
	_ "embed"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"

	"github.com/titaniumcoder/pocket-cfo/web"
)

//go:embed component-page.html
var componentPageText string

var componentPage = NewPages(componentPageText)

// ShowComponents shows every state for good. A message that disappears cannot be one of them, so
// real ones are shown only when asked for.
func ShowComponents(w http.ResponseWriter, initials string, withMessages bool) {
	var messages []Message
	if withMessages {
		messages = []Message{
			{Kind: "success", Text: "Saved."},
			{Kind: "warning", Text: "Your access token expires in three days."},
			{Kind: "failure", Text: "Not saved. Please try again."},
		}
	}
	componentPage.Show(w, http.StatusOK, "components", struct {
		Initials string
		Modes    []mode
		Messages []Message
	}{initials, modes, messages})
}

type mode struct {
	Name, Class string
	Colours     []colour
	Fields      []Field
	Tables      []Table
}

type colour struct {
	Name, Use, Value, Contrast string
}

var palette = []struct {
	name, use     string
	contrastsWith []string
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

var modes = func() []mode {
	light, dark := map[string]string{}, map[string]string{}
	for _, m := range regexp.MustCompile(`--([\w-]+): light-dark\((#\w{6}), (#\w{6})\);`).FindAllStringSubmatch(string(web.Stylesheet), -1) {
		light[m[1]], dark[m[1]] = m[2], m[3]
	}
	describe := func(values map[string]string) []colour {
		var colours []colour
		for _, p := range palette {
			c := colour{Name: p.name, Use: p.use, Value: values[p.name]}
			lowest := math.Inf(1)
			for _, other := range p.contrastsWith {
				lowest = min(lowest, contrast(values[p.name], values[other]))
			}
			if len(p.contrastsWith) > 0 {
				// Rounded down, so the page never promises more than there is.
				c.Contrast = fmt.Sprintf("%.1f:1", math.Floor(lowest*10)/10)
			}
			colours = append(colours, c)
		}
		return colours
	}
	example := func(name, class string, values map[string]string) mode {
		return mode{name, class, describe(values), exampleFields(class), exampleTables()}
	}
	return []mode{example("Light mode", "light", light), example("Dark mode", "dark", dark)}
}()

// The page shows everything twice, so each id starts with its mode.
func exampleFields(mode string) []Field {
	fields := []Field{
		{Name: "client", Label: "Client name", Help: "As it is on invoices."},
		{Name: "email", Label: "Email", Type: "email", Value: "ada@acme.ch"},
		{Name: "keyboard", Label: "Reached by keyboard", Value: "Acme", State: "focus"},
		{Name: "rate", Label: "Hourly rate", Value: "ninety", Help: "In euros.", Error: "Enter a number, such as 95."},
		{Name: "fee", Label: "Wrong, reached by keyboard", Value: "-5", Error: "Enter more than zero.", State: "focus"},
		{Name: "number", Label: "Switched off", Value: "2027-001", Off: true},
	}
	for i := range fields {
		fields[i].ID = mode + "-" + fields[i].Name
	}
	return fields
}

func exampleTables() []Table {
	row := func(texts ...string) Row {
		var r Row
		for _, text := range texts {
			r.Cells = append(r.Cells, Cell{Text: text})
		}
		return r
	}
	invoice := func(number, client, status, amount string) Row {
		return Row{Cells: []Cell{{Text: number}, {Text: client}, {Status: status}, {Text: amount}}}
	}
	net := func(tone string, r Row) Row {
		r.Tone = tone
		return r
	}
	return []Table{
		{
			Caption: "Invoices",
			Columns: []Column{{Label: "Invoice"}, {Label: "Client"}, {Label: "Status"}, {Label: "Amount", Numeric: true}},
			Rows: []Row{
				invoice("2027-004", "Acme", "draft", "950.00 €"),
				invoice("2027-003", "Birch", "issued", "1,234.50 €"),
				invoice("2027-002", "Acme", "paid", "12,400.00 €"),
				invoice("2027-001", "Cedar", "overdue", "80.00 €"),
			},
			Totals: []Row{row("Total", "", "", "14,664.50 €")},
		},
		{
			Caption: "Profit and loss",
			Columns: []Column{{Label: "Item"}, {Label: "Hours", Numeric: true, Muted: true}, {Label: "Amount", Numeric: true}},
			Rows:    []Row{row("Income", "96 h", "9,120.00 €"), row("Expenses", "", "−1,310.40 €")},
			Totals: []Row{
				net("positive", row("Net, January", "96 h", "7,809.60 €")),
				net("negative", row("Net, February", "8 h", "−550.40 €")),
			},
		},
	}
}

// contrast follows the definition in WCAG 2.
func contrast(a, b string) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func luminance(hex string) float64 {
	rgb, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		panic(err)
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
