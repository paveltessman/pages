package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/pages"
)

func (a app) manage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	title := ""
	if slug != "" {
		ctx := r.Context()
		language := r.URL.Query().Get("language")
		var err error
		if version := r.URL.Query().Get("version"); version != "" {
			number, parseErr := strconv.ParseInt(version, 10, 64)
			if parseErr != nil || number < 1 {
				http.NotFound(w, r)
				return
			}
			var v db.GetVersionRow
			v, err = a.db.GetVersion(ctx, db.GetVersionParams{Slug: slug, Language: language, Version: number})
			title = v.Title
		} else {
			var v db.LatestVersionRow
			v, err = a.db.LatestVersion(ctx, db.LatestVersionParams{Slug: slug, Language: language})
			title = v.Title
		}
		if err != nil {
			pageError(w, r, err)
			return
		}
	}
	var body bytes.Buffer
	if err := manageDocument(slug, title, pages.MaxSourceSize).Render(r.Context(), &body); err != nil {
		internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; frame-src 'self'; img-src data: https:; script-src 'self'; style-src 'self' 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	_, _ = body.WriteTo(w)
}

func (a app) publish(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 3*pages.MaxSourceSize+4096)
	if err := r.ParseForm(); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			http.Error(w, "Source must be 2 MiB or smaller.", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	slug := r.PathValue("slug")
	source := r.PostForm.Get("source")
	creating := slug == ""
	if creating {
		slug = strings.TrimSpace(r.PostForm.Get("slug"))
	}
	format := r.PostForm.Get("format")
	if format == "" {
		format = "html"
	}
	language := r.PostForm.Get("language")

	ctx := r.Context()
	input := pages.PublishInput{Slug: slug, Language: language, Source: source, Format: format}
	if r.PostForm.Has("title") {
		title := r.PostForm.Get("title")
		input.Title = &title
	}
	var err error
	action := "updated"
	if creating {
		action = "created"
		err = a.publisher.Create(ctx, input)
	} else {
		err = a.publisher.Publish(ctx, input)
	}
	var invalid pages.ValidationError
	switch {
	case err == nil:
		location := "/manage/" + slug + "?published=" + action
		if language != "" {
			location += "&language=" + url.QueryEscape(language)
		}
		http.Redirect(w, r, location, http.StatusSeeOther)
	case errors.Is(err, pages.ErrSlugTaken):
		http.Error(w, "That path is already published. Open it from the page list to edit it.", http.StatusConflict)
	case errors.Is(err, pages.ErrPageNotFound):
		http.NotFound(w, r)
	case errors.As(err, &invalid):
		if !creating {
			versions, err := a.db.ListVersions(ctx, db.ListVersionsParams{Slug: slug, Language: language})
			if err != nil {
				internalError(w, err)
				return
			}
			if len(versions) == 0 {
				http.NotFound(w, r)
				return
			}
		}

		http.Error(w, invalid.Error(), http.StatusUnprocessableEntity)
	default:
		internalError(w, err)
	}
}
