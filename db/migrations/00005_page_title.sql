-- +goose Up
ALTER TABLE pages ADD COLUMN title TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE pages DROP COLUMN title;
