package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestInitialMigration(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "site.sqlite")
	conn, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	dir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, dir, goose.WithDisableGlobalRegistry(true))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := provider.Up(ctx); err != nil {
			t.Fatal(err)
		}
		_, err = conn.Exec(`INSERT INTO pages (slug, default_language) VALUES ('post', 'en');
    INSERT INTO page_versions (page_id, language, title, version, source, format)
    SELECT id, 'en', '', 1, '<p>First</p>', 'html' FROM pages;
    INSERT INTO page_versions (page_id, language, title, version, source, format)
    SELECT id, 'en', '', 2, '# Next', 'markdown' FROM pages;
    INSERT INTO tags (name, description) VALUES ('news', 'Updates');
    INSERT INTO tagged_pages (page_id, tag_id) SELECT pages.id, tags.id FROM pages CROSS JOIN tags;`)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := provider.DownTo(ctx, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	q := New(conn)
	tag, err := q.GetTag(ctx, "news")
	if err != nil || len(tag.ID) != 36 || tag.Hidden || tag.Description != "Updates" {
		t.Fatalf("tag: %+v %v", tag, err)
	}
	names, err := q.ListPageTags(ctx, "post")
	if err != nil || len(names) != 1 || names[0] != "news" {
		t.Fatalf("assignments: %v %v", names, err)
	}
	v, err := q.LatestVersion(ctx, LatestVersionParams{Slug: "post"})
	if err != nil || v.Title != "" || v.Version != 2 || v.Source != "# Next" {
		t.Fatalf("default: %+v %v", v, err)
	}
}

func TestLanguageVisibilitySurvivesRestart(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "site.sqlite")
	conn, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	q := New(conn)
	for _, change := range []UpdateLanguageParams{{Code: "ru", Enabled: true}, {Code: "en", Enabled: false}} {
		if n, err := q.UpdateLanguage(ctx, change); err != nil || n != 1 {
			t.Fatalf("update %s: %d, %v", change.Code, n, err)
		}
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	conn, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	langs, err := New(conn).SiteLanguages(ctx)
	if err != nil || len(langs) < 2 || langs[0].Code != "ru" || !langs[0].Enabled || langs[1].Enabled {
		t.Fatalf("after restart: %+v, %v", langs, err)
	}
}
