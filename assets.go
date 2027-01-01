package main

import (
	_ "embed"
	"io"
	"net/http"
)

//go:embed web/dist/styles.css
var sharedCSS string

//go:embed web/dist/editor.css
var editorCSS string

//go:embed web/dist/article.css
var articleCSS string

//go:embed web/dist/reader.js
var readerJS string

//go:embed web/dist/manage.js
var manageJS string

func asset(contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType+"; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = io.WriteString(w, body)
	}
}
