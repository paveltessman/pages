-- +goose Up
ALTER TABLE page_versions RENAME TO old_versions;
ALTER TABLE pages RENAME TO old_pages;

CREATE TABLE pages (
    id TEXT PRIMARY KEY NOT NULL DEFAULT (
        lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
              substr(hex(randomblob(2)), 2) || '-' ||
              substr('89ab', (random() & 3) + 1, 1) ||
              substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))
    ),
    slug TEXT NOT NULL UNIQUE
);

CREATE TABLE page_versions (
    page_id TEXT NOT NULL REFERENCES pages(id),
    version INTEGER NOT NULL,
    source TEXT NOT NULL,
    published_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f UTC', 'now')),
    PRIMARY KEY (page_id, version)
);

INSERT INTO pages (slug) SELECT slug FROM old_pages;

INSERT INTO page_versions (page_id, version, source, published_at)
SELECT p.id, v.version, v.source, v.published_at
FROM old_versions v
JOIN old_pages old ON old.id = v.page_id
JOIN pages p ON p.slug = old.slug;

DROP TABLE old_versions;
DROP TABLE old_pages;

-- +goose Down
ALTER TABLE page_versions RENAME TO old_versions;
ALTER TABLE pages RENAME TO old_pages;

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

INSERT INTO pages (slug) SELECT slug FROM old_pages;

INSERT INTO page_versions (page_id, version, source, published_at)
SELECT p.id, v.version, v.source, v.published_at
FROM old_versions v
JOIN old_pages old ON old.id = v.page_id
JOIN pages p ON p.slug = old.slug;

DROP TABLE old_versions;
DROP TABLE old_pages;
