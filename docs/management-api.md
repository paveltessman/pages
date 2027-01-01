# Management API

All paths below start with `/manage/api`. The editor calls them from the same
origin. Protect the entire management prefix using the
[Caddy configuration](../README.md#protect-management-routes-with-caddy).
Go checks cross-origin writes but does not authenticate callers.

Send one JSON object with `Content-Type: application/json` for POST and PUT.
API responses use JSON with `Cache-Control: no-store`.

| Method and path | Result |
| --- | --- |
| GET `/pages` | 200 with pages sorted by slug, sorted tags and the selected home slug, e.g. `{"pages":[{"slug":"notes","title":"Field notes"}],"tags":["blog"],"home":""}`. Empty home means unset. |
| GET `/pages/{slug}` | 200 with editor data. Optional query parameters are `language` and `version`. |
| POST `/pages` | Create a page and first revision. Returns 201 with `{"slug":"notes"}`. |
| POST `/pages/{slug}/versions` | Publish a revision or add a translation. Returns 201 with the slug. |
| PUT `/home` | Send `{"slug":"notes"}`. Returns 200 with `{"home":"notes"}`. The root redirect changes immediately. |
| POST `/preview` | Send `{"source":"# Notes"}`. Returns 200 with an `html` string rendered from Markdown without saving. |

## Publishing

Example body for POST `/pages`

```json
{"slug":"notes","title":"Field notes","language":"en","format":"markdown","source":"# Notes","tags":["blog"]}
```

The optional `title` is shared across translations and revisions. Omit it on revision requests to preserve the current title. Send an empty string to display the slug again.

For POST `/pages/notes/versions`, omit the slug or match the URL. Send the
complete source and format (`markdown` or `html`) on each write. Source must
contain non-whitespace text and fit in 2 MiB. To add Russian while keeping
the current tags, send the following body.

```json
{"language":"ru","format":"markdown","source":"# Заметки"}
```

Language defaults to `und` on creation and to the page's original language
on later reads and writes. A tag array replaces tags across all languages.
Send `[]` to clear them. Omission or `null` preserves them. Reload the page
after publishing to retrieve its updated history.

## Reading a revision

GET `/pages/notes?language=ru&version=1` returns a document like this.

```json
{
  "slug": "notes",
  "title": "Field notes",
  "language": "ru",
  "defaultLanguage": "en",
  "languages": ["en", "ru"],
  "tags": ["blog"],
  "version": 1,
  "source": "# Заметки",
  "format": "markdown",
  "versions": [{"version": 1, "publishedAt": "2027-01-01 10:00:00.000 UTC"}]
}
```

Omit version for the latest revision. History is newest first for the selected
language. Tags and available languages always describe the current page.
Treat HTML source as untrusted. Use a sandboxed iframe without script permissions for editor preview. The published iframe uses
`allow-scripts` without `allow-same-origin`.

## Errors

Handler errors use `{"error":"message"}`. Expect 400 for malformed JSON,
unknown fields or invalid revision numbers, 404 for missing pages, translations
or revisions, 409 for duplicate slugs, 413 for bodies over 12 MiB plus 64 KiB,
415 for unsupported content types, 422 for validation errors and 500 for
internal errors. Handle non-JSON responses from routing, cross-origin
protection (403) and proxy authentication (401) separately.
