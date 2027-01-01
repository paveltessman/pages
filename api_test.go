package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func (a *testApp) api(method, path, body string, status int, out any) {
	a.t.Helper()
	r := httptest.NewRequest(method, "/manage/api/"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)
	if w.Code != status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
		a.t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
	}
	if status >= 400 {
		var problem struct{ Error string }
		if err := json.Unmarshal(w.Body.Bytes(), &problem); err != nil || problem.Error == "" {
			a.t.Fatalf("invalid error: %s", w.Body)
		}
	} else if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			a.t.Fatal(err)
		}
	}
}

func (a *testApp) publishPage(slug string) {
	a.t.Helper()
	a.api("PUT", "pages/"+slug+"/visibility", `{"unpublished":false}`, 200, nil)
}

func TestEditorAPI(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	var catalog struct {
		Pages []pageSummary
		Tags  []string
		Home  string
	}
	a.api("GET", "pages", "", 200, &catalog)
	if catalog.Pages == nil || catalog.Tags == nil || catalog.Home != "" {
		t.Fatalf("empty site: %+v", catalog)
	}
	a.api("POST", "tags", `{"name":"blog"}`, 201, nil)
	const create = `{"slug":"api","title":"API guide","language":"en","format":"markdown","source":"# One","tags":["blog"]}`
	a.api("POST", "pages", create, 201, nil)
	a.publishPage("api")
	a.api("POST", "pages", create, 409, nil)
	a.checkStatus(a.request("GET", "/manage/api", nil, ""), 200)
	a.api("POST", "pages/api/versions", `{"language":"ru","format":"html","source":"<p>Привет</p>"}`, 201, nil)
	a.api("POST", "pages/api/versions", `{"format":"markdown","source":"# Two"}`, 201, nil)
	a.api("PUT", "home", `{"slug":"api"}`, 200, nil)
	a.api("PUT", "home", `{"slug":"missing"}`, 404, nil)
	a.api("GET", "pages", "", 200, &catalog)
	if catalog.Home != "api" || len(catalog.Pages) != 1 || catalog.Pages[0] != (pageSummary{Slug: "api", Title: "API guide"}) || strings.Join(catalog.Tags, ",") != "blog" {
		t.Fatalf("catalog: %+v", catalog)
	}
	a.checkStatus(a.request("GET", "/", nil, ""), 302)
	a.api("DELETE", "home", "", 200, nil)
	a.api("GET", "pages", "", 200, &catalog)
	if catalog.Home != "" || len(catalog.Pages) != 1 {
		t.Fatalf("after clearing home: %+v", catalog)
	}
	a.checkStatus(a.request("GET", "/", nil, ""), 200)
	var page editorPage
	a.api("GET", "pages/api", "", 200, &page)
	if page.Source != "# Two" || page.Version != 2 || page.Language != "en" || page.DefaultLanguage != "en" || strings.Join(page.Languages, ",") != "en,ru" || len(page.Versions) != 2 || page.Versions[0].PublishedAt == "" {
		t.Fatalf("latest: %+v", page)
	}
	a.api("GET", "pages/api?version=1", "", 200, &page)
	if page.Source != "# One" || page.Format != "markdown" {
		t.Fatalf("history: %+v", page)
	}
	a.api("GET", "pages/api?language=ru", "", 200, &page)
	if page.Source != "<p>Привет</p>" || page.Version != 1 || len(page.Versions) != 1 || strings.Join(page.Tags, ",") != "blog" {
		t.Fatalf("translation: %+v", page)
	}
	a.api("GET", "pages/api?language=ru&version=2", "", 404, nil)
	a.api("GET", "pages/api?language=fr", "", 404, nil)
	a.api("GET", "pages/api?version=0", "", 400, nil)
	a.api("POST", "pages/api/versions", `{"format":"html","source":"Updated","tags":[]}`, 201, nil)
	a.api("GET", "pages/api", "", 200, &page)
	if page.Tags == nil || len(page.Tags) != 0 {
		t.Fatal("expected empty tag array")
	}
	var preview struct{ HTML string }
	a.api("POST", "preview", `{"source":"# Hi\n\n<script>alert(1)</script>"}`, 200, &preview)
	if !strings.Contains(preview.HTML, "<h1>Hi</h1>") || strings.Contains(preview.HTML, "alert") {
		t.Fatalf("preview: %q", preview.HTML)
	}
}

func TestAPIRejectsInvalidWrites(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	for _, body := range []string{"null", "{", "[]", "{} {}", `{"unexpected":1}`} {
		a.api("POST", "pages", body, 400, nil)
	}
	a.api("POST", "pages", `{"slug":"post","format":"html","source":"x","tags":[" "]}`, 422, nil)
	a.api("POST", "pages/post/versions", `{"slug":"other"}`, 400, nil)
	a.api("POST", "pages/post/versions", `{"format":"html","source":"x"}`, 404, nil)
	a.api("POST", "pages", `{"slug":"post","format":"html","source":"`+strings.Repeat("x", (2<<20)+1)+`"}`, 422, nil)
	a.checkStatus(a.request("POST", "/manage/api/pages", nil, ""), 415)
	for _, origin := range []string{"null", "https://elsewhere.example"} {
		r := httptest.NewRequest("POST", "/manage/api/pages", strings.NewReader(`{"slug":"post","format":"html","source":"x"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		a.handler.ServeHTTP(w, r)
		a.checkStatus(w, 403)
	}
	a.api("GET", "pages/post", "", 404, nil)
}

func TestEditPageTitle(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	a.api("POST", "pages", `{"slug":"notes","format":"markdown","source":"Hello"}`, 201, nil)
	for _, change := range []struct{ field, want string }{
		{`"title":" Field notes ",`, "Field notes"},
		{`"title":"Journal",`, "Journal"},
		{"", "Journal"},
		{`"title":"",`, ""},
	} {
		a.api("POST", "pages/notes/versions", "{"+change.field+`"format":"markdown","source":"Hello"}`, 201, nil)
		var page editorPage
		a.api("GET", "pages/notes", "", 200, &page)
		if page.Title != change.want {
			t.Fatalf("got title %q, want %q", page.Title, change.want)
		}
	}
}

func TestManageTags(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	var tag tagDetail
	a.api("POST", "tags", `{"name":" blog "}`, 201, &tag)
	if tag.Name != "blog" || !regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`).MatchString(tag.ID) {
		t.Fatal(tag)
	}
	path := "tags/" + tag.ID
	a.api("POST", "tags", `{"name":"blog"}`, 409, nil)
	a.api("POST", "tags", `{"name":" "}`, 422, nil)
	a.api("POST", "pages", `{"slug":"post","format":"markdown","source":"Hello","tags":["blog","notes"]}`, 422, nil)
	a.api("POST", "tags", `{"name":"notes"}`, 201, nil)
	a.api("POST", "pages", `{"slug":"post","format":"markdown","source":"Hello","tags":["blog","notes"]}`, 201, nil)
	a.publishPage("post")
	a.api("PUT", path, `{"name":"notes"}`, 409, nil)
	a.api("PUT", path, `{"name":"news","description":"<stories>"}`, 200, nil)
	var tags []tagDetail
	a.api("GET", "tags", "", 200, &tags)
	if len(tags) != 2 || tags[0] != (tagDetail{tag.ID, "news", "<stories>", false}) {
		t.Fatal(tags)
	}
	a.checkStatus(a.request("GET", "/tags?tag=blog", nil, ""), 404)
	w := a.request("GET", "/tags?tag=news", nil, "")
	a.checkStatus(w, 200)
	_, rest, ok := strings.Cut(w.Body.String(), "&lt;stories&gt;")
	if !ok || !strings.Contains(rest, `href="/public/post"`) {
		t.Fatal(w.Body.String())
	}
	a.api("PUT", path, `{"name":"news","hidden":true}`, 200, nil)
	w = a.request("GET", "/tags?tag=news", nil, "")
	a.checkStatus(w, 200)
	if strings.Contains(w.Body.String(), "href=\"/tags?tag=news\"") {
		t.Fatal("hidden tag in navigation")
	}
	a.api("DELETE", path, "", 200, nil)
	a.api("DELETE", path, "", 404, nil)
	a.checkStatus(a.request("GET", "/tags?tag=news", nil, ""), 404)
	var page editorPage
	a.api("GET", "pages/post", "", 200, &page)
	if strings.Join(page.Tags, ",") != "notes" {
		t.Fatal(page.Tags)
	}
}

func TestPageVisibility(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	a.api("POST", "tags", `{"name":"blog"}`, 201, nil)
	a.api("POST", "pages", `{"slug":"story","format":"html","source":"first","tags":["blog"]}`, 201, nil)
	a.publishPage("story")
	a.api("PUT", "home", `{"slug":"story"}`, 200, nil)
	const path = "pages/story/visibility"
	a.api("PUT", path, `{}`, 400, nil)
	a.api("PUT", "pages/missing/visibility", `{"unpublished":true}`, 404, nil)
	a.api("PUT", path, `{"unpublished":true}`, 200, nil)
	a.api("POST", "pages/story/versions", `{"format":"html","source":"second"}`, 201, nil)
	for _, url := range []string{"/public/story", "/public/story/document"} {
		a.checkStatus(a.request("GET", url, nil, ""), 404)
	}
	for _, url := range []string{"/", "/tags?tag=blog"} {
		w := a.request("GET", url, nil, "")
		a.checkStatus(w, 200)
		if strings.Contains(w.Body.String(), "/public/story") {
			t.Fatalf("unpublished page listed at %s", url)
		}
	}
	var page editorPage
	a.api("GET", "pages/story?version=1", "", 200, &page)
	if !page.Unpublished || page.Source != "first" || len(page.Versions) != 2 {
		t.Fatalf("hidden revision: %+v", page)
	}
	a.api("PUT", path, `{"unpublished":false}`, 200, nil)
	a.checkStatus(a.request("GET", "/", nil, ""), 302)
	w := a.request("GET", "/public/story/document", nil, "")
	a.checkStatus(w, 200)
	if w.Body.String() != "second" {
		t.Fatal(w.Body.String())
	}
}

func TestDeletePage(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	const page = `{"slug":"gone","language":"en","format":"markdown","source":"One","tags":["blog"]}`
	a.api("POST", "tags", `{"name":"blog"}`, 201, nil)
	a.api("POST", "pages", page, 201, nil)
	a.api("POST", "pages", strings.Replace(page, "gone", "kept", 1), 201, nil)
	a.api("POST", "pages/gone/versions", `{"format":"markdown","source":"Two"}`, 201, nil)
	a.api("POST", "pages/gone/versions", `{"language":"ru","format":"markdown","source":"Три"}`, 201, nil)
	a.publishPage("gone")
	a.api("PUT", "home", `{"slug":"gone"}`, 200, nil)
	a.api("DELETE", "pages/gone", "", 200, nil)
	a.api("DELETE", "pages/gone", "", 404, nil)
	a.api("GET", "pages/gone?version=1", "", 404, nil)
	a.api("GET", "pages/gone?language=ru", "", 404, nil)
	var catalog struct {
		Pages []pageSummary
		Home  string
	}
	a.api("GET", "pages", "", 200, &catalog)
	if catalog.Home != "" || len(catalog.Pages) != 1 || catalog.Pages[0].Slug != "kept" {
		t.Fatalf("unexpected catalog after deletion: %+v", catalog)
	}
	var kept editorPage
	a.api("GET", "pages/kept", "", 200, &kept)
	if kept.Source != "One" || strings.Join(kept.Tags, ",") != "blog" {
		t.Fatalf("other page changed: %+v", kept)
	}
	a.api("POST", "pages", page, 201, nil)
}
