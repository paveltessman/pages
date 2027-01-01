package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"html/template"
	"net/http"

	"github.com/paveltessman/oneliners/internal/markdown"
)

//go:embed markdown.html
var markdownHTML string

var markdownTemplate = template.Must(template.New("document").Parse(markdownHTML))

func serveMarkdown(w http.ResponseWriter, slug, source string) {
	var page bytes.Buffer
	article, err := markdown.Render(source)
	if err != nil {
		internalError(w, err)
		return
	}
	nonce := rand.Text()
	// Only Goldmark output may bypass template escaping.
	data := struct {
		Title, Nonce string
		Article      template.HTML
	}{slug, nonce, template.HTML(article)}
	if err := markdownTemplate.Execute(&page, data); err != nil {
		internalError(w, err)
		return
	}
	// Printing requires allow-modals. Only the reader controls can run scripts.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-modals; default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; img-src https: data:; base-uri 'none'")
	_, _ = page.WriteTo(w)
}
