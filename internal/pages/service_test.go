package pages

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/paveltessman/oneliners/db"
)

func TestPublishingErrors(t *testing.T) {
	ctx := t.Context()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "pages.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	s := New(conn)
	input := PublishInput{Slug: "notes", Source: "hello", Format: "html"}
	if err := s.Publish(ctx, input); !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("missing page: %v", err)
	}
	if err := s.Create(ctx, input); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, input); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("duplicate slug: %v", err)
	}
	input.Format = "unknown"
	var invalid ValidationError
	if err := s.Publish(ctx, input); !errors.As(err, &invalid) {
		t.Fatalf("invalid format: %v", err)
	}
}

func TestSitePublishing(t *testing.T) {
	ctx := t.Context()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "site.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	s, q := New(conn), db.New(conn)
	for _, name := range []string{"blog", "news"} {
		if _, err := q.CreateTag(ctx, db.CreateTagParams{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	input := PublishInput{Slug: "post", Source: "First", Format: "markdown", Language: "en", Tags: []string{"blog", "news", "blog"}}
	if err := s.Create(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.Language, input.Source, input.Tags = "ru", "Привет", nil
	if err := s.Publish(ctx, input); err != nil {
		t.Fatal(err)
	}
	input.Language, input.Source = "", "Second"
	if err := s.Publish(ctx, input); err != nil {
		t.Fatal(err)
	}
	langs, err := q.ListLanguages(ctx, "post")
	if err != nil || !slices.Equal(langs, []string{"en", "ru"}) {
		t.Fatalf("languages: %v %v", langs, err)
	}
	for lang, want := range map[string]int{"en": 2, "ru": 1} {
		versions, err := q.ListVersions(ctx, db.ListVersionsParams{Slug: "post", Language: lang})
		if err != nil || len(versions) != want {
			t.Fatalf("%s history: %v %v", lang, versions, err)
		}
	}
	first, err := q.GetVersion(ctx, db.GetVersionParams{Slug: "post", Language: "en", Version: 1})
	if err != nil || first.Source != "First" {
		t.Fatalf("old revision: %+v %v", first, err)
	}
	ru, err := q.LatestVersion(ctx, db.LatestVersionParams{Slug: "post", Language: "RU"})
	if err != nil || ru.Source != "Привет" || ru.Version != 1 {
		t.Fatalf("translation: %+v %v", ru, err)
	}
	tags, err := q.ListPageTags(ctx, "post")
	if err != nil || !slices.Equal(tags, []string{"blog", "news"}) {
		t.Fatalf("tags: %v %v", tags, err)
	}
	for _, tag := range tags {
		slugs, err := q.ListPages(ctx, tag)
		if err != nil || len(slugs) != 1 || slugs[0].Slug != "post" {
			t.Fatalf("%s: %v %v", tag, slugs, err)
		}
	}
	input.Tags = []string{}
	if err := s.Publish(ctx, input); err != nil {
		t.Fatal(err)
	}
	if tags, err := q.ListTags(ctx); err != nil || !slices.Equal(tags, []string{"blog", "news"}) {
		t.Fatalf("clear: %v %v", tags, err)
	}
	if err := s.Create(ctx, PublishInput{Slug: "welcome", Format: "html", Source: "Hi"}); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"post", "welcome"} {
		if err := s.SetMainPage(ctx, slug); err != nil {
			t.Fatal(err)
		}
		if err := s.SetMainPage(ctx, "missing"); !errors.Is(err, ErrPageNotFound) {
			t.Fatalf("missing home: %v", err)
		}
		if home, err := q.MainPage(ctx); err != nil || home != slug {
			t.Fatalf("home: %q %v", home, err)
		}
	}
}
