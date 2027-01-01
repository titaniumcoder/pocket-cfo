package web

import _ "embed"

//go:embed app.css
var Stylesheet []byte

//go:embed print.css
var PrintStylesheet []byte

//go:embed app.js
var Script []byte

//go:embed icons.html
var Icons string
