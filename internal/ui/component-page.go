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

// ShowComponents shows the page with every component. The initials are for the top bar.
func ShowComponents(w http.ResponseWriter, initials string) {
	componentPage.Show(w, http.StatusOK, "components", struct {
		Initials string
		Modes    []mode
	}{initials, modes})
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
	for _, m := range regexp.MustCompile(`--([\w-]+): light-dark\((#\w{6}), (#\w{6})\);`).FindAllStringSubmatch(string(web.Stylesheet), -1) {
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
