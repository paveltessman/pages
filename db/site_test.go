package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestUpgradeSite(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "old.sqlite")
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
	if _, err := provider.UpTo(ctx, 3); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`INSERT INTO pages (id,slug) VALUES ('original','post');
 INSERT INTO page_versions (page_id,version,source,format,published_at)
 VALUES ('original',1,'<p>First</p>','html','then'),('original',2,'# Next','markdown','later')`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := provider.UpTo(ctx, 4); err != nil {
			t.Fatal(err)
		}
		var count int
		err := conn.QueryRow(`SELECT count(*) FROM pages JOIN page_versions ON id=page_id
 WHERE id='original' AND slug='post' AND default_language='und' AND language='und'
 AND ((version=1 AND source='<p>First</p>' AND format='html' AND published_at='then')
 OR (version=2 AND source='# Next' AND format='markdown' AND published_at='later'))`).Scan(&count)
		if err != nil || count != 2 {
			t.Fatalf("preserved revisions: %d, %v", count, err)
		}
		if i == 0 {
			if _, err := provider.Down(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	q := New(conn)
	if _, err := q.PublishVersion(ctx, PublishVersionParams{Slug: "post", Language: "ru", Source: "Привет", Format: "html"}); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Down(ctx); err == nil {
		t.Fatal("downgrade would discard translations")
	}
	if _, err := provider.UpTo(ctx, 6); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO tags(id,name,description) VALUES (42,'news','Updates');
    INSERT INTO tagged_pages(page_id, tag_id) VALUES ('original',42)`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	tag, err := q.GetTag(ctx, "news")
	if err != nil || len(tag.ID) != 36 || tag.Hidden || tag.Description != "Updates" {
		t.Fatalf("migrated tag: %+v %v", tag, err)
	}
	names, err := q.ListPageTags(ctx, "post")
	if err != nil || len(names) != 1 || names[0] != "news" {
		t.Fatalf("migrated assignments: %v %v", names, err)
	}
	v, err := q.LatestVersion(ctx, LatestVersionParams{Slug: "post"})
	if err != nil || v.Title != "" || v.Version != 2 || v.Source != "# Next" {
		t.Fatalf("default: %+v %v", v, err)
	}
}
