-- +goose Up
CREATE TABLE tags (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(name) > 0 AND name = trim(name)),
    description TEXT NOT NULL DEFAULT ''
);
INSERT INTO tags (name) SELECT DISTINCT tag FROM page_tags;

CREATE TABLE tagged_pages (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (page_id, tag_id)
);
INSERT INTO tagged_pages SELECT page_id, tags.id FROM page_tags JOIN tags ON tags.name = page_tags.tag;
DROP TABLE page_tags;
CREATE INDEX pages_by_tag ON tagged_pages (tag_id, page_id);

-- +goose Down
CREATE TABLE page_tags (
    page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    tag TEXT NOT NULL CHECK (length(tag) > 0 AND tag = trim(tag)),
    PRIMARY KEY (page_id, tag)
);
INSERT INTO page_tags SELECT page_id, name FROM tagged_pages JOIN tags ON tags.id = tag_id;
DROP TABLE tagged_pages;
DROP TABLE tags;
CREATE INDEX pages_by_tag ON page_tags (tag, page_id);
