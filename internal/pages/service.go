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
	// Empty selects the default translation, or the first enabled language on creation.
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
	if language != "" {
		if _, err = q.LanguageByCode(ctx, language); errors.Is(err, sql.ErrNoRows) {
			return ValidationError("Select a supported language.")
		} else if err != nil {
			return err
		}
	}
	var title sql.NullString
	if input.Title != nil {
		title = sql.NullString{String: strings.TrimSpace(*input.Title), Valid: true}
	}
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
		Title: title, Slug: input.Slug, Language: language, Source: input.Source, Format: input.Format,
	})
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrPageNotFound
	}
	if input.Tags != nil {
		if err := q.ClearPageTags(ctx, input.Slug); err != nil {
			return err
		}
		seen := make(map[string]bool)
		for _, tag := range input.Tags {
			tag = strings.TrimSpace(tag)
			if seen[tag] {
				continue
			}
			seen[tag] = true
			count, err := q.AddPageTag(ctx, db.AddPageTagParams{Slug: input.Slug, Tag: tag})
			if err != nil {
				return err
			}
			if count == 0 {
				return ValidationError("Select existing tags only. A tag may have been renamed or deleted.")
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

// SetPageTag changes one shared assignment without touching any translation.
func (s *Service) SetPageTag(ctx context.Context, slug, tag string, assigned bool) error {
	var count int64
	var err error
	if assigned {
		count, err = s.queries.AddPageTag(ctx, db.AddPageTagParams{Slug: slug, Tag: tag})
	} else {
		count, err = s.queries.RemovePageTag(ctx, db.RemovePageTagParams{Slug: slug, Tag: tag})
	}
	if err != nil || count != 0 {
		return err
	}
	// Repeating a successful request is a no-op. Check for stale identifiers.
	if _, err = s.queries.PageID(ctx, slug); err != nil {
		return err
	}
	if _, err = s.queries.GetTag(ctx, tag); errors.Is(err, sql.ErrNoRows) {
		return ValidationError("This tag was renamed or deleted. Refresh the page to update the list.")
	}
	return err
}
