-- +goose Up
ALTER TABLE tagged_pages RENAME TO old_assignments;
ALTER TABLE tags RENAME TO old_tags;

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
INSERT INTO tags (name, description) SELECT name, description FROM old_tags;

CREATE TABLE tagged_pages (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, tag_id)
);
INSERT INTO tagged_pages (page_id, tag_id)
SELECT a.page_id, t.id FROM old_assignments a
JOIN old_tags o ON o.id = a.tag_id JOIN tags t ON t.name = o.name;
DROP TABLE old_assignments;
DROP TABLE old_tags;
CREATE INDEX pages_by_tag ON tagged_pages (tag_id, page_id);

-- +goose Down
ALTER TABLE tagged_pages RENAME TO old_assignments;
ALTER TABLE tags RENAME TO old_tags;

CREATE TABLE tags (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(name) > 0 AND name = trim(name)),
    description TEXT NOT NULL DEFAULT ''
);
INSERT INTO tags (name, description) SELECT name, description FROM old_tags;

CREATE TABLE tagged_pages (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, tag_id)
);
INSERT INTO tagged_pages (page_id, tag_id)
SELECT a.page_id, t.id FROM old_assignments a
JOIN old_tags o ON o.id = a.tag_id JOIN tags t ON t.name = o.name;
DROP TABLE old_assignments;
DROP TABLE old_tags;
CREATE INDEX pages_by_tag ON tagged_pages (tag_id, page_id);
