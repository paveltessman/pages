package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteLanguage(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	var langs []locale
	a.api("GET", "languages", "", 200, &langs)
	if len(langs) != 2 || langs[0] != (locale{"en", "English", true}) || langs[1] != (locale{"ru", "Русский", false}) {
		t.Fatal(langs)
	}
	a.checkStatus(a.request("POST", "/manage/api/languages", nil, ""), 405)
	a.checkStatus(a.request("DELETE", "/manage/api/languages/ru", nil, ""), 405)
	a.api("PUT", "languages/en", `{"enabled":false}`, 409, nil)
	a.api("PUT", "languages/de", `{"enabled":true}`, 404, nil)
	const path = "languages/ru"
	var tag tagDetail
	a.api("POST", "tags", `{"name":"News"}`, 201, &tag)
	a.api("PUT", "tags/"+tag.ID+"/translations", `{"language":"ru","name":"Новости","description":"Последние новости"}`, 200, nil)
	a.api("POST", "pages", `{"slug":"story","title":"Story","tags":["News"],"format":"markdown","source":"Text"}`, 201, nil)
	a.publishPage("story")
	var pages []pageSummary
	a.api("GET", "languages?language=ru", "", 200, &pages)
	if len(pages) != 1 || pages[0] != (pageSummary{Slug: "story", Title: "Story"}) {
		t.Fatal(pages)
	}
	a.api("POST", "pages/story/versions", `{"language":"ru","title":"История","format":"html","source":"Здравствуйте"}`, 201, nil)
	a.api("POST", "pages/story/versions", `{"language":"ru","format":"html","source":"Привет"}`, 201, nil)
	a.api("GET", "languages?language=ru", "", 200, &pages)
	if len(pages) != 0 {
		t.Fatal(pages)
	}
	a.checkStatus(a.request("GET", "/public/story?language=ru", nil, ""), 404)
	a.api("PUT", path, `{"enabled":true}`, 200, nil)
	w := a.request("GET", "/?language=ru", nil, "")
	a.checkStatus(w, 200)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "ru" {
		t.Fatal(cookies)
	}
	visit := func(path string, status int, wants ...string) {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(cookies[0])
		w := httptest.NewRecorder()
		a.handler.ServeHTTP(w, r)
		a.checkStatus(w, status)
		for _, want := range wants {
			if !strings.Contains(w.Body.String(), want) {
				t.Fatalf("%s missing %s: %s", path, want, w.Body.String())
			}
		}
	}
	visit("/", 200, "Страницы")
	visit("/tags?tag=News", 200, "Новости", "Последние новости", "История", "Главная", "Тёмная тема", "Светлая тема", "Печать", "Язык", "Разделы", "Применить")
	visit("/public/story", 200, `lang="ru"`, "История")
	visit("/public/story/document", 200, "Привет")
	a.api("PUT", path, `{"enabled":false}`, 200, nil)
	visit("/public/story", 200, `lang="en"`, "Story", "Text")
	visit("/public/story/document?language=ru", 404)
	visit("/public/story?language=ru", 404)
	a.api("GET", "pages/story?language=ru", "", 200, nil)
	a.api("PUT", path, `{"enabled":true}`, 200, nil)
	visit("/public/story/document", 200, "Привет")
	a.api("POST", "pages/story/versions", `{"language":"de","format":"html","source":"Hallo"}`, 422, nil)
}

func TestTagTranslationConflictRollsBackEdit(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	a.api("POST", "tags", `{"name":"News","translations":{"ru":{"name":"Новости"}}}`, 201, nil)
	var tag tagDetail
	a.api("POST", "tags", `{"name":"Reports","description":"Original"}`, 201, &tag)
	a.api("PUT", "tags/"+tag.ID, `{"name":"Renamed","hidden":true,"translations":{"ru":{"name":"Новости"}}}`, 409, nil)
	var tags []tagDetail
	a.api("GET", "tags", "", 200, &tags)
	if len(tags) != 2 || tags[1] != tag {
		t.Fatalf("tag changed after failed translation: %+v", tags)
	}
}
