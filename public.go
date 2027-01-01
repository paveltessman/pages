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
	"strings"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/i18n"
	"github.com/paveltessman/oneliners/internal/markdown"
)

type reader struct {
	Labels                                     i18n.Labels
	Description                                string
	Title, Slug, Language, Tag, Article, Frame string
	Pages                                      []db.PublicPagesRow
	Tags                                       []db.LocalTagsRow
	Languages                                  []locale
	Locale                                     string
}

func (a app) localized(next func(http.ResponseWriter, *http.Request, reader)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		languages, err := a.db.SiteLanguages(ctx)
		if err != nil {
			internalError(w, err)
			return
		}
		var p reader
		explicit := r.URL.Query().Get("language")
		code := explicit
		if cookie, err := r.Cookie("pages.language"); code == "" && err == nil {
			code = cookie.Value
		}
		var selected db.Language
		for _, l := range languages {
			if !l.Enabled {
				continue
			}
			p.Languages = append(p.Languages, asLocale(l))
			if selected.Code == "" || strings.EqualFold(code, l.Code) {
				selected = l
			}
		}
		if explicit != "" && !strings.EqualFold(explicit, selected.Code) {
			http.NotFound(w, r)
			return
		}
		p.Locale = selected.Code
		p.Labels = i18n.Catalog[p.Locale]
		if explicit != "" && r.Pattern != "GET /public/{slug}/document" {
			http.SetCookie(w, &http.Cookie{Name: "pages.language", Value: p.Locale, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
		}
		p.Tags, err = a.db.LocalTags(ctx, selected.Code)
		if err != nil {
			internalError(w, err)
			return
		}
		next(w, r, p)
	}
}

func (a app) publicVersion(r *http.Request, p reader) (db.LatestVersionRow, error) {
	slug := r.PathValue("slug")
	code, err := a.db.ReaderLanguage(r.Context(), db.ReaderLanguageParams{Slug: slug, Language: p.Locale})
	if err != nil {
		return db.LatestVersionRow{}, err
	}
	return a.db.LatestVersion(r.Context(), db.LatestVersionParams{Slug: slug, Language: code})
}

func (a app) home(w http.ResponseWriter, r *http.Request, page reader) {
	w.Header().Set("Cache-Control", "no-store")
	slug, err := a.db.MainPage(r.Context())
	if err == nil {
		_, err = a.db.ReaderLanguage(r.Context(), db.ReaderLanguageParams{Slug: slug, Language: page.Locale})
	}
	if err == nil {
		http.Redirect(w, r, "/public/"+slug, http.StatusFound)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		internalError(w, err)
		return
	}
	entries, err := a.db.PublicPages(r.Context(), db.PublicPagesParams{Language: page.Locale})
	if err != nil {
		internalError(w, err)
		return
	}
	page.Title, page.Pages = page.Labels.Pages, entries
	a.renderPublic(w, r, page)
}

func (a app) tag(w http.ResponseWriter, r *http.Request, page reader) {
	tag := r.URL.Query().Get("tag")
	if tag == "" {
		http.NotFound(w, r)
		return
	}
	for _, t := range page.Tags {
		if t.Original == tag {
			page.Tag, page.Title, page.Description = tag, t.Name, t.Description
			break
		}
	}
	if page.Tag == "" {
		http.NotFound(w, r)
		return
	}
	entries, err := a.db.PublicPages(r.Context(), db.PublicPagesParams{Language: page.Locale, Tag: tag})
	if err != nil {
		internalError(w, err)
		return
	}
	page.Pages = entries
	a.renderPublic(w, r, page)
}

func (a app) publicPage(w http.ResponseWriter, r *http.Request, page reader) {
	slug := r.PathValue("slug")
	v, err := a.publicVersion(r, page)
	if err != nil {
		pageError(w, r, err)
		return
	}
	page.Title, page.Slug, page.Language = cmp.Or(v.Title, slug), slug, v.Language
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

func (a app) document(w http.ResponseWriter, r *http.Request, page reader) {
	v, err := a.publicVersion(r, page)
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
	nonce := rand.Text()
	var body bytes.Buffer
	if err := publicDocument(page, nonce).Render(r.Context(), &body); err != nil {
		internalError(w, err)
		return
	}
	publicHeaders(w)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'unsafe-inline'; frame-src 'self'; frame-ancestors 'none'; img-src https: data:; base-uri 'none'; form-action 'self'")
	_, _ = body.WriteTo(w)
}
