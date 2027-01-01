package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/markdown"
	"github.com/paveltessman/oneliners/internal/pages"
)

func (a app) registerAPI(mux *http.ServeMux) {
	mux.HandleFunc("GET /manage/api/pages", a.catalog)
	mux.HandleFunc("GET /manage/api/pages/{slug}", a.readPage)
	mux.HandleFunc("POST /manage/api/pages", a.writePage)
	mux.HandleFunc("POST /manage/api/pages/{slug}/versions", a.writePage)
	mux.HandleFunc("PUT /manage/api/home", a.setHome)
	mux.HandleFunc("POST /manage/api/preview", previewMarkdown)
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}

func problem(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func apiError(w http.ResponseWriter, err error) {
	var invalid pages.ValidationError
	switch {
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, pages.ErrPageNotFound):
		problem(w, 404, "Page or revision not found.")
	case errors.Is(err, pages.ErrSlugTaken):
		problem(w, 409, "That path is already published.")
	case errors.As(err, &invalid):
		problem(w, 422, invalid.Error())
	default:
		log.Print(err)
		problem(w, 500, "Something went wrong.")
	}
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request, dst *T) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		problem(w, 415, "Expected application/json.")
		return false
	}
	// A source byte may take six bytes when escaped as a JSON Unicode sequence.
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*pages.MaxSourceSize+65536))
	dec.DisallowUnknownFields()
	err = dec.Decode(&dst)
	if err == nil && dst != nil {
		err = dec.Decode(new(any))
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		problem(w, 413, "Request too large.")
	} else {
		problem(w, 400, "Expected one JSON object with known fields.")
	}
	return false
}

type pageSummary struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

func (a app) catalog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	entries, err := a.db.ListPages(ctx, "")
	if err != nil {
		apiError(w, err)
		return
	}
	tags, err := a.db.ListTags(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	home, err := a.db.MainPage(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		apiError(w, err)
		return
	}
	items := make([]pageSummary, len(entries))
	for i, entry := range entries {
		items[i] = pageSummary{Slug: entry.Slug, Title: entry.Title}
	}
	respond(w, 200, map[string]any{"pages": items, "tags": append([]string{}, tags...), "home": home})
}

type revision struct {
	Version     int64  `json:"version"`
	PublishedAt string `json:"publishedAt"`
}

type editorPage struct {
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Language        string     `json:"language"`
	DefaultLanguage string     `json:"defaultLanguage"`
	Languages       []string   `json:"languages"`
	Tags            []string   `json:"tags"`
	Version         int64      `json:"version"`
	Source          string     `json:"source"`
	Format          string     `json:"format"`
	Versions        []revision `json:"versions"`
}

func (a app) readPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug, lang := r.PathValue("slug"), r.URL.Query().Get("language")
	page := editorPage{Slug: slug}
	var number int64
	if v := r.URL.Query().Get("version"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			problem(w, 400, "Expected a positive version number.")
			return
		}
		number = n
	}
	versions, err := a.db.ListVersions(ctx, db.ListVersionsParams{Slug: slug, Language: lang})
	if err != nil {
		apiError(w, err)
		return
	}
	if len(versions) == 0 {
		apiError(w, sql.ErrNoRows)
		return
	}
	if number == 0 {
		number = versions[0].Version
	}
	row, err := a.db.GetVersion(ctx, db.GetVersionParams{Slug: slug, Language: lang, Version: number})
	if err != nil {
		apiError(w, err)
		return
	}
	page.Title = row.Title
	page.Version, page.Source, page.Format = row.Version, row.Source, row.Format
	page.Language, page.DefaultLanguage = row.Language, row.DefaultLanguage
	for _, v := range versions {
		page.Versions = append(page.Versions, revision{v.Version, v.PublishedAt})
	}
	page.Languages, err = a.db.ListLanguages(ctx, slug)
	if err != nil {
		apiError(w, err)
		return
	}
	tags, err := a.db.ListPageTags(ctx, slug)
	if err != nil {
		apiError(w, err)
		return
	}
	page.Tags = append([]string{}, tags...)
	respond(w, 200, page)
}

func (a app) writePage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug     string   `json:"slug"`
		Title    *string  `json:"title"`
		Language string   `json:"language"`
		Format   string   `json:"format"`
		Source   string   `json:"source"`
		Tags     []string `json:"tags"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	input := pages.PublishInput{Title: body.Title, Slug: body.Slug, Language: body.Language, Source: body.Source, Format: body.Format, Tags: body.Tags}
	var err error
	if slug := r.PathValue("slug"); slug != "" {
		if body.Slug != "" && body.Slug != slug {
			problem(w, 400, "The slug must match the path.")
			return
		}
		input.Slug = slug
		err = a.publisher.Publish(r.Context(), input)
	} else {
		err = a.publisher.Create(r.Context(), input)
	}
	if err != nil {
		apiError(w, err)
		return
	}
	respond(w, 201, map[string]string{"slug": input.Slug})
}

func (a app) setHome(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug string `json:"slug"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Slug == "" {
		problem(w, 422, "Choose a page.")
		return
	}
	if err := a.publisher.SetMainPage(r.Context(), body.Slug); err != nil {
		apiError(w, err)
		return
	}
	respond(w, 200, map[string]string{"home": body.Slug})
}

func previewMarkdown(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Source string `json:"source"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if len(body.Source) > pages.MaxSourceSize {
		problem(w, 422, "Source must be 2 MiB or smaller.")
		return
	}
	html, err := markdown.Render(body.Source)
	if err != nil {
		apiError(w, err)
		return
	}
	respond(w, 200, map[string]string{"html": html})
}
