-- +goose Up
ALTER TABLE pages ADD COLUMN default_language TEXT NOT NULL DEFAULT 'und'
    CHECK (length(trim(default_language)) > 0);

ALTER TABLE page_versions RENAME TO old_versions;
CREATE TABLE page_versions (
    page_id TEXT NOT NULL REFERENCES pages(id),
    language TEXT NOT NULL COLLATE NOCASE CHECK (length(trim(language)) > 0),
    version INTEGER NOT NULL,
    source TEXT NOT NULL,
    published_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f UTC', 'now')),
    format TEXT NOT NULL DEFAULT 'html' CHECK (format IN ('html', 'markdown')),
    PRIMARY KEY (page_id, language, version)
);
INSERT INTO page_versions (page_id, language, version, source, published_at, format)
SELECT page_id, 'und', version, source, published_at, format FROM old_versions;
DROP TABLE old_versions;

CREATE TABLE page_tags (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag TEXT NOT NULL CHECK (length(tag) > 0 AND tag = trim(tag)),
    PRIMARY KEY (page_id, tag)
);
CREATE INDEX pages_by_tag ON page_tags (tag, page_id);

CREATE TABLE site_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    main_page_id TEXT NOT NULL REFERENCES pages(id)
);

-- +goose Down
-- Refuse to silently discard data that v1 cannot represent.
CREATE TEMP TABLE downgrade_guard (
    has_site_data INTEGER CONSTRAINT remove_v2_data_before_downgrade CHECK (has_site_data = 0)
);
INSERT INTO downgrade_guard SELECT
    EXISTS (SELECT 1 FROM page_tags) OR EXISTS (SELECT 1 FROM site_settings)
    OR EXISTS (SELECT 1 FROM pages WHERE default_language <> 'und')
    OR EXISTS (SELECT 1 FROM page_versions WHERE language <> 'und');
DROP TABLE downgrade_guard;
DROP TABLE site_settings;
DROP TABLE page_tags;
ALTER TABLE page_versions RENAME TO site_versions;
CREATE TABLE page_versions (
    page_id TEXT NOT NULL REFERENCES pages(id),
    version INTEGER NOT NULL,
    source TEXT NOT NULL,
    published_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f UTC', 'now')),
    format TEXT NOT NULL DEFAULT 'html' CHECK (format IN ('html', 'markdown')),
    PRIMARY KEY (page_id, version)
);
INSERT INTO page_versions (page_id, version, source, published_at, format)
SELECT page_id, version, source, published_at, format FROM site_versions;
DROP TABLE site_versions;
ALTER TABLE pages DROP COLUMN default_language;
