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

	"strconv"
	"strings"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/pages"
)

//go:embed manage.html
var manageHTML string

var manageTemplate = template.Must(template.New("manage").Parse(manageHTML))

type app struct {
	publisher *pages.Service
	db        *db.Queries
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
	a := app{publisher: pages.New(conn), db: db.New(conn)}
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
	view := editor{Slug: slug, Source: source, New: creating, Format: format}
	ctx := r.Context()
	input := pages.PublishInput{Slug: slug, Source: source, Format: format}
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
		http.Redirect(w, r, "/manage/"+slug+"?published="+action, http.StatusSeeOther)
	case errors.Is(err, pages.ErrSlugTaken):
		view.Error = "That path is already published. Open it from the page list to edit it."
		a.render(w, r, http.StatusConflict, view)
	case errors.Is(err, pages.ErrPageNotFound):
		http.NotFound(w, r)
	case errors.As(err, &invalid):
		view.Error = invalid.Error()
		if !creating {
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

		a.render(w, r, http.StatusUnprocessableEntity, view)
	default:
		internalError(w, err)
	}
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
