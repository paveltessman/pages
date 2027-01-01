package main

import (
	"net/http"
	"strings"

	"github.com/paveltessman/oneliners/db"
	"github.com/paveltessman/oneliners/internal/i18n"
)

type locale struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

func asLocale(l db.Language) locale {
	return locale{l.Code, i18n.Catalog[l.Code].Name, l.Enabled}
}

func (a app) languages(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if code := r.URL.Query().Get("language"); code != "" {
		if _, ok := i18n.Catalog[code]; !ok {
			problem(w, 404, "Unknown language.")
			return
		}
		rows, err := a.db.UntranslatedPages(ctx, code)
		if err != nil {
			apiError(w, err)
			return
		}
		pages := make([]pageSummary, len(rows))
		for i, p := range rows {
			pages[i] = pageSummary{Slug: p.Slug, Title: p.Title, Unpublished: p.Unpublished}
		}
		respond(w, 200, pages)
		return
	}
	rows, err := a.db.SiteLanguages(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	result := make([]locale, len(rows))
	for i, l := range rows {
		result[i] = asLocale(l)
	}
	respond(w, 200, result)
}

func (a app) updateLanguage(w http.ResponseWriter, r *http.Request) {
	var body struct{ Enabled *bool }
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Enabled == nil {
		problem(w, 422, "Specify enabled.")
		return
	}
	code := r.PathValue("code")
	if _, ok := i18n.Catalog[code]; !ok {
		problem(w, 404, "Unknown language.")
		return
	}
	n, err := a.db.UpdateLanguage(r.Context(), db.UpdateLanguageParams{Code: code, Enabled: *body.Enabled})
	if err != nil {
		apiError(w, err)
		return
	}
	if n == 0 {
		problem(w, 409, "Keep one language enabled.")
		return
	}
	respond(w, 200, true)
}

func (a app) translateTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if _, err := a.db.TagByID(ctx, id); err != nil {
		apiError(w, err)
		return
	}
	if r.Method == "GET" {
		rows, err := a.db.TagTranslations(ctx, id)
		if err != nil {
			apiError(w, err)
			return
		}
		result := map[string]map[string]string{}
		for _, t := range rows {
			result[t.Language] = map[string]string{"name": t.Name, "description": t.Description}
		}
		respond(w, 200, result)
		return
	}
	var body struct{ Language, Name, Description string }
	if !decodeJSON(w, r, &body) {
		return
	}
	if saveTranslation(w, r, a.db, id, body.Language, tagText{body.Name, body.Description}) {
		respond(w, 200, true)
	}
}

type tagText struct{ Name, Description string }

func saveTranslation(w http.ResponseWriter, r *http.Request, q *db.Queries, id, code string, body tagText) bool {
	ctx := r.Context()
	l, err := q.LanguageByCode(ctx, code)
	if err != nil {
		apiError(w, err)
		return false
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		err = q.RemoveTranslation(ctx, db.RemoveTranslationParams{TagID: id, Language: l.Code})
	} else {
		var n int64
		n, err = q.TranslateTag(ctx, db.TranslateTagParams{TagID: id, Language: l.Code, Name: name, Description: body.Description})
		if err == nil && n == 0 {
			problem(w, 409, "Translation name already in use.")
			return false
		}
	}
	if err != nil {
		apiError(w, err)
		return false
	}
	return true
}
