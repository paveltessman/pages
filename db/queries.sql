-- name: CreatePage :one
INSERT INTO pages (slug, default_language)
VALUES (sqlc.arg(slug), coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), 'und'))
ON CONFLICT (slug) DO NOTHING RETURNING id;

-- name: SetPageTitle :exec
UPDATE pages SET title = sqlc.arg(title) WHERE slug = sqlc.arg(slug);

-- name: PublishVersion :execrows
INSERT INTO page_versions (page_id, language, version, source, format)
SELECT p.id, coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), p.default_language),
       coalesce(max(v.version), 0) + 1, sqlc.arg(source), sqlc.arg(format)
FROM pages p LEFT JOIN page_versions v ON p.id = v.page_id
    AND v.language = coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), p.default_language)
WHERE p.slug = sqlc.arg(slug)
GROUP BY p.id;

-- name: ListVersions :many
SELECT version, published_at FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = sqlc.arg(slug)
  AND language = coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), default_language)
ORDER BY version DESC;

-- name: LatestVersion :one
SELECT title, version, source, format, language FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = sqlc.arg(slug)
  AND language = coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), default_language)
ORDER BY version DESC LIMIT 1;

-- name: GetVersion :one
SELECT title, version, source, format, language, default_language FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = sqlc.arg(slug) AND version = sqlc.arg(version)
  AND language = coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), default_language);

-- name: ListLanguages :many
SELECT DISTINCT language FROM page_versions JOIN pages ON pages.id = page_versions.page_id
WHERE slug = ? ORDER BY language;

-- name: AddPageTag :execrows
INSERT INTO tagged_pages (page_id, tag_id)
SELECT pages.id, tags.id FROM pages JOIN tags ON tags.name = sqlc.arg(tag) WHERE slug = sqlc.arg(slug)
ON CONFLICT DO NOTHING;

-- name: ClearPageTags :exec
DELETE FROM tagged_pages WHERE page_id = (SELECT id FROM pages WHERE slug = ?);

-- name: ListPageTags :many
SELECT name FROM tagged_pages JOIN pages ON pages.id = page_id JOIN tags ON tags.id = tag_id
WHERE slug = ? ORDER BY name;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = ?;

-- name: ListVisibleTags :many
SELECT name FROM tags WHERE NOT hidden ORDER BY name;

-- name: CreateTag :one
INSERT INTO tags (name, description, hidden) VALUES (?, ?, ?) ON CONFLICT(name) DO NOTHING RETURNING *;

-- name: UpdateTag :one
UPDATE OR IGNORE tags SET name = ?, description = ?, hidden = ? WHERE id = ? RETURNING *;

-- name: TagByID :one
SELECT * FROM tags WHERE id = ?;

-- name: GetTag :one
SELECT * FROM tags WHERE name = ?;

-- name: ListTagDetails :many
SELECT * FROM tags ORDER BY name;

-- name: ListTags :many
SELECT name FROM tags ORDER BY name;

-- name: ListPages :many
SELECT slug, title FROM pages
WHERE CAST(sqlc.arg(tag) AS TEXT) = '' OR id IN (SELECT page_id FROM tagged_pages JOIN tags ON tags.id = tag_id WHERE name = sqlc.arg(tag))
ORDER BY slug;

-- name: SetMainPage :execrows
INSERT INTO site_settings (id, main_page_id)
SELECT 1, id FROM pages WHERE slug = ?
AND EXISTS (SELECT 1 FROM page_versions WHERE page_id = pages.id)
ON CONFLICT (id) DO UPDATE SET main_page_id = excluded.main_page_id;

-- name: MainPage :one
SELECT slug FROM pages JOIN site_settings ON pages.id = site_settings.main_page_id;

-- name: RemovePageTag :execrows
DELETE FROM tagged_pages
WHERE page_id = (SELECT id FROM pages WHERE slug = sqlc.arg(slug))
  AND tag_id = (SELECT id FROM tags WHERE name = sqlc.arg(tag));

-- name: PageID :one
SELECT id FROM pages WHERE slug = ?;
