package ui

import (
	"net/url"
	"strings"
)

func OwnPageOrStart(to string) string {
	u, err := url.Parse(to)
	path, _, _ := strings.Cut(to, "?")
	// An address in this app starts with exactly one slash. Browsers read a backslash like a slash
	// and remove characters such as tabs, which url.Parse refuses.
	if err != nil || !strings.HasPrefix(to, "/") || strings.HasPrefix(to, "//") || strings.Contains(path, `\`) {
		return "/"
	}
	if u.Path == "/login" || u.Path == "/logout" {
		return "/"
	}
	return to
}
