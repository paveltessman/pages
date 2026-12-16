package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"html/template"
	"net/http"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed markdown.html
var markdownHTML string

var markdownTemplate = template.Must(template.New("document").Parse(markdownHTML))
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func serveMarkdown(w http.ResponseWriter, slug, source string) {
	var article, page bytes.Buffer
	if err := markdown.Convert([]byte(source), &article); err != nil {
		internalError(w, err)
		return
	}
	nonce := rand.Text()
	// Keep Goldmark's safe defaults. Raw HTML and dangerous URLs are disabled.
	data := struct {
		Title, Nonce string
		Article      template.HTML
	}{slug, nonce, template.HTML(article.String())}
	if err := markdownTemplate.Execute(&page, data); err != nil {
		internalError(w, err)
		return
	}
	// Printing requires allow-modals. Only the reader controls can run scripts.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-modals; default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; img-src https: data:; base-uri 'none'")
	_, _ = page.WriteTo(w)
}
