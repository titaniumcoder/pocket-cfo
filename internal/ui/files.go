package ui

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"log"
	"net/http"

	"github.com/titaniumcoder/pocket-cfo/web"
)

type File struct {
	Path, Integrity      string
	contentType, version string
	content              []byte
}

var (
	stylesheet      = newFile("/app.css", "text/css; charset=utf-8", web.Stylesheet)
	printStylesheet = newFile("/print.css", "text/css; charset=utf-8", web.PrintStylesheet)
	script          = newFile("/app.js", "text/javascript; charset=utf-8", web.Script)

	Files = []File{stylesheet, printStylesheet, script}
)

func newFile(path, contentType string, content []byte) File {
	short, long := sha256.Sum256(content), sha512.Sum384(content)
	return File{
		Path:        path,
		Integrity:   "sha384-" + base64.StdEncoding.EncodeToString(long[:]),
		contentType: contentType,
		version:     hex.EncodeToString(short[:6]),
		content:     content,
	}
}

// Address holds the version, so a browser never shows an old file.
func (f File) Address() string {
	return f.Path + "?v=" + f.version
}

func (f File) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", f.contentType)
	if r.URL.Query().Get("v") == f.version {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if _, err := w.Write(f.content); err != nil {
		log.Printf("write %s: %v", f.Path, err)
	}
}
