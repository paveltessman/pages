# Management API

All paths below start with `/manage/api`. The editor calls them from the same
origin. Protect the entire management prefix using the
[Caddy configuration](../README.md#protect-management-routes-with-caddy).
Go checks cross-origin writes but does not authenticate callers.

Send one JSON object with `Content-Type: application/json` for POST and PUT.
API responses use JSON with `Cache-Control: no-store`.

| Method and path | Result |
| --- | --- |
| GET `/tags` | 200 with all tags sorted by name, e.g. `[{"id":"579a2b11-b17f-48eb-aabc-93881a7c7c34","name":"blog","description":"Updates","hidden":false}]`. |
| POST `/tags` | Send `{"name":"blog","description":"Updates","hidden":false}`. Returns 201 with the created tag. |
| PUT `/tags/{id}` | Replace name, description and hidden status by UUID. Returns 200 with the updated tag or 409 for a duplicate name. |
| DELETE `/tags/{id}` | Permanently delete a tag by UUID and detach it from all pages. Returns 200 or 404. |
| GET `/languages` | List built-in languages with code, name and enabled state. Add `?language=ru` to list pages missing a Russian version, using their latest original titles. |
| PUT `/languages/{code}` | Set public visibility with `{"enabled":true}`. Disabling the last enabled language returns 409. |
| GET `/tags/{id}/translations` | Return translated names and descriptions keyed by language code. |
| PUT `/tags/{id}/translations` | Send `{"language":"ru","name":"Новости","description":"Обновления"}`. An empty name removes the translation. |
| GET `/pages` | 200 with pages sorted by slug, sorted tags and the selected home slug, e.g. `{"pages":[{"slug":"notes","title":"Field notes","unpublished":false}],"tags":["blog"],"home":""}`. Empty home means unset. |
| GET `/pages/{slug}` | 200 with editor data. Optional query parameters are `language` and `version`. |
| DELETE `/pages/{slug}` | Permanently delete the page and all revisions in every language. Clears its home assignment and detaches tags. Returns 200 with `{"deleted":true}` or 404 if missing. |
| POST `/pages` | Create a page and first revision. Returns 201 with `{"slug":"notes"}`. |
| POST `/pages/{slug}/versions` | Publish a revision or add a translation. Returns 201 with the slug. |
| PUT `/pages/{slug}/visibility` | Send `{"unpublished":true}` to hide all translations or `false` to restore them. Returns 200 with the same object. |
| PUT `/pages/{slug}/tags` | Send `{"tag":"blog","assigned":true}` to attach an existing tag or use `false` to detach it. Returns 200 with the assignment. Applies across translations without creating a revision. |
| DELETE `/home` | Clears the home page and returns 200 with `{"home":""}`. The root shows the page list. |
| PUT `/home` | Send `{"slug":"notes"}`. Returns 200 with `{"home":"notes"}`. The root redirect changes immediately. |
| POST `/preview` | Send `{"source":"# Notes"}`. Returns 200 with an `html` string rendered from Markdown without saving. |

Tag updates can include a `translations` object keyed by language code, such as
`{"name":"News","translations":{"fr":{"name":"Actualités","description":"Articles récents"}}}`.
Changes to the tag and all supplied translations commit together. Omitted
translations are preserved. An empty translated name removes the translation.

Hidden tags remain accessible by URL and available in the editor. Only public navigation filters them out.

## Publishing

Example body for POST `/pages`

```json
{"slug":"notes","title":"Field notes","language":"en","format":"markdown","source":"# Notes","tags":["blog"]}
```

Each revision stores its own optional `title`. Omit it on revision requests to preserve the current title. Send an empty string to display the slug again.

Pages start published. Saving revisions preserves visibility. Unpublished pages
remain in management and return 404 at public URLs, including HTML documents.
The root shows the page list while the selected home page is unpublished.
Republishing restores the latest saved versions without creating a revision.

For POST `/pages/notes/versions`, omit the slug or match the URL. Send the
complete source and format (`markdown` or `html`) on each write. Source must
contain non-whitespace text and fit in 2 MiB. To add Russian while keeping
the current tags, send the following body.

```json
{"language":"ru","title":"Заметки","format":"markdown","source":"# Заметки"}
```

Language must be supported. Disabled languages remain editable. It defaults to English (or the first enabled code) on creation and to the page's original language
on later reads and writes. A tag array replaces tags across all languages. Use existing tag names only. Unknown names return 422 and cancel the entire publish operation.
Send `[]` to clear them. Omission or `null` preserves them. Reload the page
after publishing to retrieve its updated history.

## Reading a revision

GET `/pages/notes?language=ru&version=1` returns a document like this.

```json
{
  "slug": "notes",
  "title": "Заметки",
  "unpublished": false,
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
