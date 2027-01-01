-- +goose Up
CREATE TABLE languages (
    code TEXT PRIMARY KEY NOT NULL COLLATE NOCASE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE
);
INSERT INTO languages(code,enabled) VALUES ('en',TRUE), ('ru',FALSE);

UPDATE pages SET default_language='en' WHERE default_language='und';
ALTER TABLE page_versions RENAME TO old_versions;
CREATE TABLE page_versions (
    page_id TEXT NOT NULL REFERENCES pages(id),
    language TEXT NOT NULL COLLATE NOCASE REFERENCES languages(code),
    title TEXT NOT NULL,
    version INTEGER NOT NULL,
    source TEXT NOT NULL,
    published_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f UTC', 'now')),
    format TEXT NOT NULL CHECK (format IN ('html', 'markdown')),
    PRIMARY KEY (page_id, language, version)
);
INSERT INTO page_versions
SELECT page_id, CASE WHEN language='und' THEN 'en' ELSE language END,
       title, row_number() OVER (PARTITION BY page_id, CASE WHEN language='und' THEN 'en' ELSE language END ORDER BY language='und' DESC, version),
       source, published_at, format
FROM old_versions JOIN pages ON pages.id=page_id;
DROP TABLE old_versions;
ALTER TABLE pages DROP COLUMN title;
CREATE INDEX versions_by_language ON page_versions(language,page_id);

CREATE TABLE tag_translations (
    tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    language TEXT NOT NULL REFERENCES languages(code),
    name TEXT NOT NULL CHECK(length(trim(name))>0),
    description TEXT NOT NULL,
    PRIMARY KEY(tag_id,language),
    UNIQUE(language,name)
);
