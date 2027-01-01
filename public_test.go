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
	doc := request("/hosted/notes", nil, 200)
	if !strings.Contains(doc, "<h1>Hello</h1>") || !strings.Contains(doc, "<table>") || strings.Contains(doc, "alert(1)") {
		t.Fatal("unexpected Markdown output")
	}
	if !strings.Contains(request("/manage/notes", nil, 200), `value="markdown" selected`) {
		t.Fatal("format lost")
	}
	form.Set("format", "unknown")
	request("/manage/notes", form, 422)
	form.Set("format", "html")
	form.Set("source", "<p>New</p>")
	request("/manage/notes", form, 303)
	if request("/hosted/notes", nil, 200) != "<p>New</p>" {
		t.Fatal("expected raw HTML")
	}
	history := request("/manage/notes?version=1", nil, 200)
	if !strings.Contains(history, "Markdown source for version 1") || !strings.Contains(history, "# Hello") {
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
	doc := a.request("GET", "/hosted/notes", nil, "")
	a.checkStatus(doc, 200)
	csp := doc.Header().Get("Content-Security-Policy")
	_, after, found := strings.Cut(csp, "'nonce-")
	nonce, _, _ := strings.Cut(after, "'")
	html := doc.Body.String()
	if !found || nonce == "" || !strings.Contains(html, `nonce="`+nonce+`"`) || !strings.Contains(html, `src="/assets/reader.js"`) || strings.Contains(html, "/manage/assets/") {
		t.Fatal("reader must load only the nonce-authorized public script")
	}
}
