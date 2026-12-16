package main

import (
	"bytes"
	"database/sql"
	_ "embed"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/paveltessman/oneliners/db"
)

const maxSourceSize = 2 << 20

//go:embed manage.html
var manageHTML string

var manageTemplate = template.Must(template.New("manage").Parse(manageHTML))
var validSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type app struct {
	conn *sql.DB
	db   *db.Queries
}

type editor struct {
	Pages    []string
	Versions []db.ListVersionsRow
	Slug     string
	Source   string
	Format   string
	Error    string
	Version  int64
	History  bool
	New      bool
	Created  bool
	Updated  bool
}

func newHandler(conn *sql.DB) http.Handler {
	a := app{conn: conn, db: db.New(conn)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/manage", http.StatusFound)
	})
	mux.HandleFunc("GET /manage", a.manage)
	mux.HandleFunc("POST /manage", a.publish)
	mux.HandleFunc("GET /manage/{slug}", a.manage)
	mux.HandleFunc("POST /manage/{slug}", a.publish)
	mux.HandleFunc("GET /hosted/{slug}", a.hosted)
	return http.NewCrossOriginProtection().Handler(mux)
}

func (a app) render(w http.ResponseWriter, r *http.Request, status int, view editor) {
	pages, err := a.db.ListPages(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	view.Pages = pages
	var body bytes.Buffer
	if err := manageTemplate.Execute(&body, view); err != nil {
		internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}

func (a app) manage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		a.render(w, r, http.StatusOK, editor{New: true})
		return
	}

	ctx := r.Context()
	latest, err := a.db.LatestVersion(ctx, slug)
	if err != nil {
		pageError(w, r, err)
		return
	}
	view := editor{Slug: slug, Format: latest.Format, Source: latest.Source, Version: latest.Version}
	if version := r.URL.Query().Get("version"); version != "" {
		number, err := strconv.ParseInt(version, 10, 64)
		if err != nil || number < 1 {
			http.NotFound(w, r)
			return
		}
		old, err := a.db.GetVersion(ctx, db.GetVersionParams{Slug: slug, Version: number})
		if err != nil {
			pageError(w, r, err)
			return
		}
		view.Source = old.Source
		view.Format = old.Format
		view.Version = old.Version
		view.History = true
	} else {
		view.Created = r.URL.Query().Get("published") == "created"
		view.Updated = r.URL.Query().Get("published") == "updated"
	}
	view.Versions, err = a.db.ListVersions(ctx, slug)
	if err != nil {
		internalError(w, err)
		return
	}
	a.render(w, r, http.StatusOK, view)
}

func (a app) publish(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 3*maxSourceSize+4096)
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
	view := editor{Slug: slug, Source: source, New: creating, Format: format}
	switch {
	case format != "html" && format != "markdown":
		view.Error = "Choose HTML or Markdown."
	case !validSlug.MatchString(slug) || len(slug) > 100:
		view.Error = "Use up to 100 lowercase letters, digits, and single hyphens between words."
	case strings.TrimSpace(source) == "":
		view.Error = "Paste the source before publishing."
	case len(source) > maxSourceSize:
		view.Error = "Source must be 2 MiB or smaller."
	}
	ctx := r.Context()
	if !creating && view.Error != "" {
		var err error
		view.Versions, err = a.db.ListVersions(ctx, slug)
		if err != nil {
			internalError(w, err)
			return
		}
		if len(view.Versions) == 0 {
			http.NotFound(w, r)
			return
		}
		view.Version = view.Versions[0].Version
	}
	if view.Error != "" {
		a.render(w, r, http.StatusUnprocessableEntity, view)
		return
	}

	params := db.PublishVersionParams{Slug: slug, Source: source, Format: format}
	if creating {
		err := a.create(r, params)
		if errors.Is(err, sql.ErrNoRows) {
			view.Error = "That path is already published. Open it from the page list to edit it."
			a.render(w, r, http.StatusConflict, view)
			return
		}
		if err != nil {
			internalError(w, err)
			return
		}
		http.Redirect(w, r, "/manage/"+slug+"?published=created", http.StatusSeeOther)
		return
	}
	count, err := a.db.PublishVersion(ctx, params)
	if err != nil {
		internalError(w, err)
		return
	}
	if count == 0 {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/manage/"+slug+"?published=updated", http.StatusSeeOther)
}

func (a app) create(r *http.Request, params db.PublishVersionParams) error {
	ctx := r.Context()
	tx, err := a.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := a.db.WithTx(tx)
	if _, err := queries.CreatePage(ctx, params.Slug); err != nil {
		return err
	}
	if _, err := queries.PublishVersion(ctx, params); err != nil {
		return err
	}
	return tx.Commit()
}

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

func pageError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	internalError(w, err)
}

func internalError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}
