package ui

import (
	"context"
	"net/http"
	"time"
)

// ColorScheme is named like the CSS property. Every colour of the app follows it.
type ColorScheme string

const (
	system ColorScheme = ""
	light  ColorScheme = "light"
	dark   ColorScheme = "dark"
	// followSystem is what the form sends to forget a choice. No page is ever in this mode.
	followSystem ColorScheme = "system"
)

// Browsers keep a cookie for 400 days at most.
const colorSchemeMemory = 365 * 24 * time.Hour

type choice struct {
	Value  ColorScheme
	Label  string
	Chosen bool
	State  string
}

func choiceOf(value ColorScheme) choice {
	labels := map[ColorScheme]string{light: "Light", dark: "Dark", followSystem: "System setting"}
	return choice{Value: value, Label: labels[value]}
}

func choices(chosen string) []choice {
	all := []choice{choiceOf(light), choiceOf(dark), choiceOf(followSystem)}
	for i, c := range all {
		all[i].Chosen = c.Value == ColorScheme(chosen) || c.Value == followSystem && ColorScheme(chosen) == system
	}
	return all
}

// The server reads the cookie, so a page arrives in the right colours at once and needs no script.
type ColorSchemeCookie struct {
	name   string
	secure bool
}

func NewColorSchemeCookie(https bool) ColorSchemeCookie {
	// As for the login cookies: another app under titaniumcoder.com cannot set a __Host- cookie.
	if https {
		return ColorSchemeCookie{"__Host-color_scheme", true}
	}
	return ColorSchemeCookie{"color_scheme", false}
}

type colorSchemeKey struct{}

func (c ColorSchemeCookie) Remember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie(c.name); err == nil {
			if scheme := ColorScheme(cookie.Value); scheme == light || scheme == dark {
				r = r.WithContext(context.WithValue(r.Context(), colorSchemeKey{}, scheme))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func chosenColorScheme(r *http.Request) ColorScheme {
	scheme, _ := r.Context().Value(colorSchemeKey{}).(ColorScheme)
	return scheme
}

func (c ColorSchemeCookie) Choose(w http.ResponseWriter, r *http.Request) {
	switch scheme := ColorScheme(r.FormValue("color-scheme")); scheme {
	case light, dark:
		c.set(w, string(scheme), colorSchemeMemory)
	case followSystem:
		c.set(w, "", -time.Second)
	}
	http.Redirect(w, r, OwnPageOrStart(r.FormValue("to")), http.StatusSeeOther)
}

func (c ColorSchemeCookie) set(w http.ResponseWriter, value string, length time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     c.name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(length.Seconds()),
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteLaxMode,
	})
}
