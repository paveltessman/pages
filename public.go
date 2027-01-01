package main

import (
	"io"
	"net/http"
)

func (a app) hosted(w http.ResponseWriter, r *http.Request) {
	version, err := a.db.LatestVersion(r.Context(), r.PathValue("slug"))
	if err != nil {
		pageError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	// The sandbox gives hosted scripts an opaque origin.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if version.Format == "markdown" {
		serveMarkdown(w, r.PathValue("slug"), version.Source)
		return
	}
	_, _ = io.WriteString(w, version.Source)
}
