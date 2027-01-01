-- +goose Up
CREATE TABLE languages (
    code TEXT PRIMARY KEY NOT NULL COLLATE NOCASE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE
);
INSERT INTO languages (code, enabled) VALUES ('en', TRUE), ('ru', FALSE);

CREATE TABLE pages (
    id TEXT PRIMARY KEY NOT NULL DEFAULT (
        lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
              substr(hex(randomblob(2)), 2) || '-' ||
              substr('89ab', (random() & 3) + 1, 1) ||
              substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))
    ),
    slug TEXT NOT NULL UNIQUE,
    default_language TEXT NOT NULL DEFAULT 'und' CHECK (length(trim(default_language)) > 0),
    unpublished BOOLEAN NOT NULL DEFAULT FALSE
);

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
CREATE INDEX versions_by_language ON page_versions (language, page_id);

CREATE TABLE site_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    main_page_id TEXT NOT NULL REFERENCES pages(id)
);

CREATE TABLE tags (
    id TEXT PRIMARY KEY NOT NULL DEFAULT (
        lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
              substr(hex(randomblob(2)), 2) || '-' ||
              substr('89ab', (random() & 3) + 1, 1) ||
              substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))
    ),
    name TEXT NOT NULL UNIQUE CHECK (length(name) > 0 AND name = trim(name)),
    description TEXT NOT NULL DEFAULT '',
    hidden BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE tagged_pages (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, tag_id)
);
CREATE INDEX pages_by_tag ON tagged_pages (tag_id, page_id);

CREATE TABLE tag_translations (
    tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    language TEXT NOT NULL REFERENCES languages(code),
    name TEXT NOT NULL CHECK(length(trim(name))>0),
    description TEXT NOT NULL,
    PRIMARY KEY(tag_id,language),
    UNIQUE(language,name)
);

-- +goose Down
DROP TABLE tag_translations;
DROP TABLE tagged_pages;
DROP TABLE tags;
DROP TABLE site_settings;
DROP TABLE page_versions;
DROP TABLE pages;
DROP TABLE languages;
