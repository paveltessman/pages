-- +goose Up
ALTER TABLE pages ADD COLUMN unpublished BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE pages DROP COLUMN unpublished;
