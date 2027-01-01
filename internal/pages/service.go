package pages

import (
	"context"
	"database/sql"
	"errors"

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
}

func (s *Service) Create(ctx context.Context, input PublishInput) error {
	if err := input.validate(); err != nil {
		return err
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := s.queries.WithTx(tx)
	if _, err := q.CreatePage(ctx, input.Slug); errors.Is(err, sql.ErrNoRows) {
		return ErrSlugTaken
	} else if err != nil {
		return err
	}
	if err := appendVersion(ctx, q, input); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) Publish(ctx context.Context, input PublishInput) error {
	if err := input.validate(); err != nil {
		return err
	}
	return appendVersion(ctx, s.queries, input)
}

func appendVersion(ctx context.Context, q *db.Queries, input PublishInput) error {
	count, err := q.PublishVersion(ctx, db.PublishVersionParams{Slug: input.Slug, Source: input.Source, Format: input.Format})
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrPageNotFound
	}
	return nil
}
