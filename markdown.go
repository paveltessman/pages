package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"net/http"

	"github.com/paveltessman/oneliners/internal/markdown"
)

func serveMarkdown(ctx context.Context, w http.ResponseWriter, slug, source string) {
	var page bytes.Buffer
	article, err := markdown.Render(source)
	if err != nil {
		internalError(w, err)
		return
	}
	nonce := rand.Text()
	// Only Goldmark output may bypass escaping in the article.
	if err := markdownDocument(slug, nonce, article).Render(ctx, &page); err != nil {
		internalError(w, err)
		return
	}
	// Printing requires allow-modals. Only the reader controls can run scripts.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-modals; default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; img-src https: data:; base-uri 'none'")
	_, _ = page.WriteTo(w)
}
