-- +goose Up
CREATE TABLE pages (
    id INTEGER PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE
);

CREATE TABLE page_versions (
    page_id INTEGER NOT NULL REFERENCES pages(id),
    version INTEGER NOT NULL,
    source TEXT NOT NULL,
    published_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f UTC', 'now')),
    PRIMARY KEY (page_id, version)
);

-- +goose Down
DROP TABLE page_versions;
DROP TABLE pages;
