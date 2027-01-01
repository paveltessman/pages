package pages

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/paveltessman/oneliners/db"
)

var (
	ErrSlugTaken    = errors.New("page slug already taken")
	ErrPageNotFound = errors.New("page not found")
)

type Service struct {
	conn    *sql.DB
	queries *db.Queries
}

func New(conn *sql.DB) *Service {
	return &Service{conn: conn, queries: db.New(conn)}
}

type PublishInput struct {
	Slug, Source, Format string
	// Nil preserves the title. An empty string restores the slug fallback.
	Title *string
	// Empty selects the default translation, or "und" on creation.
	Language string
	// Nil preserves existing tags. An empty slice removes all tags.
	Tags []string
}

func (s *Service) Create(ctx context.Context, input PublishInput) error {
	return s.write(ctx, input, true)
}

func (s *Service) Publish(ctx context.Context, input PublishInput) error {
	return s.write(ctx, input, false)
}

func (s *Service) write(ctx context.Context, input PublishInput, create bool) error {
	if err := input.validate(); err != nil {
		return err
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)
	language := strings.ToLower(input.Language)
	if create {
		_, err = q.CreatePage(ctx, db.CreatePageParams{Slug: input.Slug, Language: language})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSlugTaken
		}
		if err != nil {
			return err
		}
	}
	count, err := q.PublishVersion(ctx, db.PublishVersionParams{
		Slug: input.Slug, Language: language, Source: input.Source, Format: input.Format,
	})
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrPageNotFound
	}
	if input.Title != nil {
		if err := q.SetPageTitle(ctx, db.SetPageTitleParams{Slug: input.Slug, Title: strings.TrimSpace(*input.Title)}); err != nil {
			return err
		}
	}
	if input.Tags != nil {
		if err := q.ClearPageTags(ctx, input.Slug); err != nil {
			return err
		}
		for _, tag := range input.Tags {
			if _, err := q.AddPageTag(ctx, db.AddPageTagParams{Slug: input.Slug, Tag: strings.TrimSpace(tag)}); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Service) SetMainPage(ctx context.Context, slug string) error {
	count, err := s.queries.SetMainPage(ctx, slug)
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrPageNotFound
	}
	return nil
}
