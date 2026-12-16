-- name: CreatePage :one
INSERT INTO pages (slug) VALUES (?) ON CONFLICT (slug) DO NOTHING RETURNING id;

-- name: PublishVersion :execrows
INSERT INTO page_versions (page_id, version, source, format)
SELECT p.id, coalesce(max(v.version), 0) + 1, sqlc.arg(source), sqlc.arg(format)
FROM pages p LEFT JOIN page_versions v ON p.id = v.page_id
WHERE p.slug = sqlc.arg(slug)
GROUP BY p.id;

-- name: ListPages :many
SELECT slug FROM pages ORDER BY slug;

-- name: ListVersions :many
SELECT version, published_at FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = ? ORDER BY version DESC;

-- name: LatestVersion :one
SELECT version, source, format FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = ? ORDER BY version DESC LIMIT 1;

-- name: GetVersion :one
SELECT version, source, format FROM page_versions
JOIN pages ON pages.id = page_versions.page_id
WHERE slug = ? AND version = ?;
