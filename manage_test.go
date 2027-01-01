package main

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishValidation(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "pages.sqlite"))
	post := func(path, slug, source string, status int) {
		t.Helper()
		a.checkStatus(a.request("POST", path, url.Values{"slug": {slug}, "source": {source}}, ""), status)
	}
	post("/manage/missing", "", "valid", 404)
	post("/manage/missing", "", " ", 404)
	for _, slug := range []string{"", "A", "a--b", "-a", "a-", strings.Repeat("a", 101)} {
		post("/manage", slug, "valid", 422)
	}
	slug := strings.Repeat("a", 100)
	post("/manage", slug, " \n", 422)
	post("/manage", slug, strings.Repeat("x", 2<<20), 303)
	post("/manage/"+slug, "", strings.Repeat("x", 2<<20+1), 422)
	a.checkStatus(a.request("GET", "/manage/"+slug+"?version=2", nil, ""), 404)
}

func TestCreateRollback(t *testing.T) {
	a := newTestApp(t, filepath.Join(t.TempDir(), "pages.sqlite"))
	_, err := a.conn.Exec(`CREATE TRIGGER reject_version BEFORE INSERT ON page_versions
 BEGIN SELECT RAISE(ABORT, 'failed insert'); END`)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"slug": {"notes"}, "source": {"hello"}}
	a.checkStatus(a.request("POST", "/manage", form, ""), 500)
	if _, err := a.conn.Exec("DROP TRIGGER reject_version"); err != nil {
		t.Fatal(err)
	}
	a.checkStatus(a.request("POST", "/manage", form, ""), 303)
}
