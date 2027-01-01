package main

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/markdown"
)

type reader struct {
	Description                                string
	Title, Slug, Language, Tag, Article, Frame string
	Pages                                      []db.ListPagesRow
	Tags, Languages                            []string
}

func (a app) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	slug, err := a.db.MainPage(r.Context())
	if err == nil {
		http.Redirect(w, r, "/public/"+slug, http.StatusFound)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		internalError(w, err)
		return
	}
	entries, err := a.db.ListPages(r.Context(), "")
	if err != nil {
		internalError(w, err)
		return
	}
	a.renderPublic(w, r, reader{Title: "Pages", Pages: entries})
}

func (a app) tag(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	if tag == "" {
		http.NotFound(w, r)
		return
	}
	detail, err := a.db.GetTag(r.Context(), tag)
	if err != nil {
		pageError(w, r, err)
		return
	}
	entries, err := a.db.ListPages(r.Context(), tag)
	if err != nil {
		internalError(w, err)
		return
	}
	a.renderPublic(w, r, reader{Title: tag, Tag: tag, Description: detail.Description, Pages: entries})
}

func (a app) publicPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	ctx := r.Context()
	v, err := a.db.LatestVersion(ctx, db.LatestVersionParams{Slug: slug, Language: r.URL.Query().Get("language")})
	if err != nil {
		pageError(w, r, err)
		return
	}
	page := reader{Title: cmp.Or(v.Title, slug), Slug: slug, Language: v.Language}
	page.Languages, err = a.db.ListLanguages(ctx, slug)
	if err != nil {
		internalError(w, err)
		return
	}
	if v.Format == "markdown" {
		page.Article, err = markdown.Render(v.Source)
		if err != nil {
			internalError(w, err)
			return
		}
	} else {
		page.Frame = "/public/" + slug + "/document?language=" + url.QueryEscape(v.Language)
	}
	a.renderPublic(w, r, page)
}

func (a app) document(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	v, err := a.db.LatestVersion(r.Context(), db.LatestVersionParams{Slug: r.PathValue("slug"), Language: q.Get("language")})
	if err != nil {
		pageError(w, r, err)
		return
	}
	if v.Format != "html" {
		http.NotFound(w, r)
		return
	}
	publicHeaders(w)
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; frame-ancestors 'self'")
	_, _ = io.WriteString(w, v.Source)
}

func publicHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func (a app) renderPublic(w http.ResponseWriter, r *http.Request, page reader) {
	var err error
	page.Tags, err = a.db.ListVisibleTags(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	nonce := rand.Text()
	var body bytes.Buffer
	if err := publicDocument(page, nonce).Render(r.Context(), &body); err != nil {
		internalError(w, err)
		return
	}
	publicHeaders(w)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; frame-src 'self'; frame-ancestors 'none'; img-src https: data:; base-uri 'none'; form-action 'none'")
	_, _ = body.WriteTo(w)
}
