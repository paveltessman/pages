-- name: CreatePage :one
INSERT INTO pages (slug, default_language, unpublished)
VALUES (sqlc.arg(slug), coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), (SELECT code FROM languages WHERE enabled ORDER BY code='en' DESC, code LIMIT 1)), true)
ON CONFLICT (slug) DO NOTHING RETURNING id;

-- name: PublishVersion :execrows
INSERT INTO page_versions (page_id, language, version, source, format, title)
SELECT p.id, coalesce(nullif(CAST(sqlc.arg(language) AS TEXT), ''), p.default_language),
       coalesce(max(v.version), 0) + 1, sqlc.arg(source), sqlc.arg(format),
       coalesce(CAST(sqlc.narg(title) AS TEXT), v.title, '') AS title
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
SELECT title, version, source, format, language, default_language, unpublished FROM page_versions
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
SELECT slug, unpublished, (SELECT title FROM page_versions WHERE page_id=pages.id AND language=pages.default_language ORDER BY version DESC LIMIT 1) AS title FROM pages
WHERE CAST(sqlc.arg(tag) AS TEXT) = '' OR id IN (SELECT page_id FROM tagged_pages JOIN tags ON tags.id = tag_id WHERE name = sqlc.arg(tag))
ORDER BY slug;

-- name: SetMainPage :execrows
INSERT INTO site_settings (id, main_page_id)
SELECT 1, id FROM pages WHERE slug = ?
AND EXISTS (SELECT 1 FROM page_versions WHERE page_id = pages.id)
ON CONFLICT (id) DO UPDATE SET main_page_id = excluded.main_page_id;

-- name: ClearMainPage :exec
DELETE FROM site_settings WHERE id = 1;

-- name: MainPage :one
SELECT slug FROM pages JOIN site_settings ON pages.id = site_settings.main_page_id;

-- name: RemovePageTag :execrows
DELETE FROM tagged_pages
WHERE page_id = (SELECT id FROM pages WHERE slug = sqlc.arg(slug))
  AND tag_id = (SELECT id FROM tags WHERE name = sqlc.arg(tag));

-- name: PageID :one
SELECT id FROM pages WHERE slug = ?;

-- name: SiteLanguages :many
SELECT * FROM languages ORDER BY enabled DESC, code='en' DESC, code;

-- name: LanguageByCode :one
SELECT * FROM languages WHERE code=?;

-- name: UpdateLanguage :execrows
UPDATE languages SET enabled=sqlc.arg(enabled)
WHERE languages.code=sqlc.arg(code) AND (sqlc.arg(enabled) OR EXISTS(SELECT 1 FROM languages l WHERE l.enabled AND l.code<>sqlc.arg(code)));

-- name: UntranslatedPages :many
SELECT p.slug, v.title, p.unpublished
FROM pages p JOIN page_versions v ON v.page_id=p.id AND v.language=p.default_language
WHERE v.version=(SELECT max(version) FROM page_versions WHERE page_id=p.id AND language=p.default_language)
AND NOT EXISTS (SELECT 1 FROM page_versions t WHERE t.page_id=p.id AND t.language=?)
ORDER BY p.slug;

-- name: PublicPages :many
WITH preference AS (SELECT CAST(sqlc.arg(language) AS TEXT) AS code), ranked AS (
 SELECT p.slug,v.title,row_number() OVER (PARTITION BY p.id ORDER BY
 v.language=(SELECT code FROM preference) DESC,v.language=p.default_language DESC,v.language,v.version DESC) AS priority
 FROM pages p JOIN page_versions v ON v.page_id=p.id JOIN languages l ON l.code=v.language
 WHERE NOT p.unpublished AND l.enabled AND (CAST(sqlc.arg(tag) AS TEXT)='' OR p.id IN
 (SELECT page_id FROM tagged_pages JOIN tags ON tags.id=tag_id WHERE name=sqlc.arg(tag)))
)
SELECT slug,title FROM ranked WHERE priority=1 ORDER BY slug;

-- name: ReaderLanguage :one
WITH preference AS (SELECT CAST(sqlc.arg(language) AS TEXT) AS code)
SELECT v.language FROM page_versions v JOIN pages p ON p.id=v.page_id JOIN languages l ON l.code=v.language
WHERE p.slug=sqlc.arg(slug) AND l.enabled AND NOT p.unpublished
ORDER BY v.language=(SELECT code FROM preference) DESC,v.language=p.default_language DESC,v.language LIMIT 1;

-- name: LocalTags :many
SELECT t.id,t.name AS original,coalesce(x.name,t.name) AS name,
 coalesce(x.description,t.description) AS description,t.hidden
FROM tags t LEFT JOIN tag_translations x ON x.tag_id=t.id AND x.language=?
ORDER BY coalesce(x.name,t.name);

-- name: TranslateTag :execrows
INSERT OR IGNORE INTO tag_translations(tag_id,language,name,description)
VALUES(?,?,?,?) ON CONFLICT(tag_id,language) DO UPDATE SET name=excluded.name,description=excluded.description;

-- name: TagTranslations :many
SELECT * FROM tag_translations WHERE tag_id=?;

-- name: RemoveTranslation :exec
DELETE FROM tag_translations WHERE tag_id=? AND language=?;

-- name: SetPageVisibility :execrows
UPDATE pages SET unpublished = ? WHERE slug = ?;

-- name: DeletePage :execrows
DELETE FROM pages WHERE slug = ?;
