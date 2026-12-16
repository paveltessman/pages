-- +goose Up
ALTER TABLE page_versions ADD COLUMN format TEXT NOT NULL DEFAULT 'html'
    CHECK (format IN ('html', 'markdown'));

-- +goose Down
ALTER TABLE page_versions DROP COLUMN format;
