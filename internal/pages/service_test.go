package pages

import (
	"errors"
	"path/filepath"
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
