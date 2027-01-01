package main

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "pages.sqlite"))
	request := func(path string, form url.Values, status int) string {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
		}
		w := a.request(method, path, form, "")
		a.checkStatus(w, status)
		return w.Body.String()
	}
	source := "# Hello\n\n| A | B |\n|---|---|\n|1|2|\n\n<script>alert(1)</script>"
	form := url.Values{"slug": {"notes"}, "source": {source}, "format": {"markdown"}}
	request("/manage", form, 303)
	a.publishPage("notes")
	doc := request("/public/notes", nil, 200)
	if !strings.Contains(doc, "<h1>Hello</h1>") || !strings.Contains(doc, "<table>") || strings.Contains(doc, "alert(1)") {
		t.Fatal("unexpected Markdown output")
	}
	if !strings.Contains(request("/manage/api/pages/notes", nil, 200), `"format":"markdown"`) {
		t.Fatal("format lost")
	}
	form.Set("format", "unknown")
	request("/manage/notes", form, 422)
	form.Set("format", "html")
	form.Set("source", "<p>New</p>")
	request("/manage/notes", form, 303)
	if request("/public/notes/document", nil, 200) != "<p>New</p>" {
		t.Fatal("expected raw HTML")
	}
	history := request("/manage/api/pages/notes?version=1", nil, 200)
	if !strings.Contains(history, `"format":"markdown"`) || !strings.Contains(history, "# Hello") {
		t.Fatal("lost original Markdown")
	}
}

func TestEmbeddedAssets(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	for path, kind := range map[string]string{
		"/assets/reader.js":         "text/javascript",
		"/manage/assets/manage.js":  "text/javascript",
		"/manage/assets/styles.css": "text/css",
	} {
		w := a.request("GET", path, nil, "")
		a.checkStatus(w, 200)
		if !strings.HasPrefix(w.Header().Get("Content-Type"), kind) || w.Body.Len() == 0 || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("unexpected asset response for %s", path)
		}
	}
	a.checkStatus(a.request("GET", "/assets/manage.js", nil, ""), 404)
	a.checkStatus(a.request("POST", "/manage", url.Values{"slug": {"notes"}, "format": {"markdown"}, "source": {"# Test"}}, ""), 303)
	a.publishPage("notes")
	doc := a.request("GET", "/public/notes", nil, "")
	a.checkStatus(doc, 200)
	csp := doc.Header().Get("Content-Security-Policy")
	_, after, found := strings.Cut(csp, "'nonce-")
	nonce, _, _ := strings.Cut(after, "'")
	html := doc.Body.String()
	if !found || nonce == "" || !strings.Contains(html, `nonce="`+nonce+`"`) || !strings.Contains(html, `src="/assets/reader.js"`) || strings.Contains(html, "/manage/assets/") {
		t.Fatal("reader must load only the nonce-authorized public script")
	}
}

func TestPublicSite(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	a.api("PUT", "languages/ru", `{"enabled":true}`, 200, nil)
	get := func(path string, code int) string {
		t.Helper()
		w := a.request("GET", path, nil, "")
		a.checkStatus(w, code)
		return w.Body.String()
	}
	get("/", 200)
	a.api("POST", "tags", `{"name":"A & B"}`, 201, nil)
	a.api("POST", "tags", `{"name":"blog"}`, 201, nil)
	a.api("POST", "pages", `{"slug":"hello","tags":["A & B","blog"],"format":"markdown","language":"en","source":"# Welcome"}`, 201, nil)
	a.publishPage("hello")
	a.api("POST", "pages/hello/versions", `{"format":"html","language":"ru","source":"<script>window.secret=42</script>"}`, 201, nil)
	for _, path := range []string{"/", "/tags?tag=blog", "/tags?tag=A+%26+B"} {
		if !strings.Contains(get(path, 200), `href="/public/hello"`) {
			t.Fatalf("missing page on %s", path)
		}
	}
	get("/hosted/hello", 404)
	get("/public/hello?language=de", 404)
	get("/tags?tag=unknown", 404)
	get("/public/hello/document", 404)
	a.api("PUT", "home", `{"slug":"hello"}`, 200, nil)
	w := a.request("GET", "/", nil, "")
	a.checkStatus(w, 302)
	if w.Header().Get("Location") != "/public/hello" {
		t.Fatal("wrong home")
	}
	doc := get("/public/hello", 200)
	for _, want := range []string{"<h1>Welcome</h1>", `value="ru"`, "A &amp; B"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("missing %s", want)
		}
	}
	ru := get("/public/hello?language=ru", 200)
	if !strings.Contains(ru, `sandbox="allow-scripts"`) || !strings.Contains(ru, `src="/public/hello/document?language=ru"`) || strings.Contains(ru, "window.secret") {
		t.Fatal("expected isolated document")
	}
	if !strings.Contains(get("/public/hello/document?language=ru", 200), "window.secret") {
		t.Fatal("missing script")
	}
}

func TestPageTitle(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "site.sqlite"))
	a.api("PUT", "languages/ru", `{"enabled":true}`, 200, nil)
	a.api("POST", "tags", `{"name":"blog"}`, 201, nil)
	a.api("POST", "pages", `{"slug":"notes","title":"  Field & Forest  ","format":"markdown","source":"Hello","tags":["blog"]}`, 201, nil)
	a.publishPage("notes")
	a.api("POST", "pages/notes/versions", `{"language":"ru","title":"Лес","format":"html","source":"Здравствуйте"}`, 201, nil)
	a.api("POST", "pages", `{"slug":"untitled","title":"  ","format":"html","source":"Hello"}`, 201, nil)
	a.publishPage("untitled")
	for path, want := range map[string]string{
		"/public/notes":             "<title>Field &amp; Forest</title>",
		"/public/notes?language=ru": "<title>Лес</title>",
		"/public/untitled":          "<title>untitled</title>",
		"/tags?tag=blog":            `href="/public/notes">Field &amp; Forest<`,
		"/":                         `href="/public/notes">Field &amp; Forest<`,
	} {
		w := a.request("GET", path, nil, "")
		a.checkStatus(w, 200)
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s missing %q", path, want)
		}
	}
	a.checkStatus(a.request("GET", "/tags", nil, ""), 404)
}
