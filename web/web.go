// Package web holds the files that all areas share.
package web

import _ "embed"

// Stylesheet is the only stylesheet of the app.
//
//go:embed app.css
var Stylesheet []byte

// Icons has one template per icon.
//
//go:embed icons.html
var Icons string
