package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/pages"
)

type app struct {
	conn      *sql.DB
	publisher *pages.Service
	db        *db.Queries
}

func newHandler(conn *sql.DB) http.Handler {
	a := app{conn: conn, publisher: pages.New(conn), db: db.New(conn)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.localized(a.home))
	mux.HandleFunc("GET /tags", a.localized(a.tag))
	mux.HandleFunc("GET /public/{slug}", a.localized(a.publicPage))
	mux.HandleFunc("GET /public/{slug}/document", a.localized(a.document))
	mux.HandleFunc("GET /manage", a.manage)
	mux.HandleFunc("POST /manage", a.publish)
	mux.HandleFunc("GET /manage/{slug}", a.manage)
	mux.HandleFunc("POST /manage/{slug}", a.publish)
	mux.HandleFunc("GET /assets/reader.js", asset("text/javascript", readerJS))
	mux.HandleFunc("GET /manage/assets/manage.js", asset("text/javascript", manageJS))
	mux.HandleFunc("GET /manage/assets/styles.css", asset("text/css", sharedCSS))
	mux.HandleFunc("GET /manage/assets/editor.css", asset("text/css", editorCSS))
	a.registerAPI(mux)

	return http.NewCrossOriginProtection().Handler(mux)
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
