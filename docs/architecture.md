# Pages V2 architecture

This proposal describes how to implement [the V2 vision](aboutv2.md).
The [README](../README.md) describes the current implementation.

## Decision

Use Go and templ to render the public website. Build the management UI with
React, TypeScript, Vite, and shadcn/ui. Use Tailwind CSS for both interfaces.
Keep Go and SQLite responsible for live content and ship one Go binary.

The two interfaces have different needs. Readers should get a complete article
and its metadata in the first response. Publishers benefit from an interactive
editor where they can preview changes, choose tags, switch translations, and
inspect previous revisions without losing their work.

## Request flow

| Route | Responsibility |
| --- | --- |
| `/` | Go redirects to the publisher's current choice of main page. |
| `/public/{slug}` | Go loads the page, translation, and navigation from SQLite and renders the response with templ. |
| `/manage` and `/manage/{slug}` | Go serves the embedded React app, including on direct visits to editor links. |
| `/manage/api/...` | [Editor JSON endpoints](management-api.md), covered by the same access controls as the editor. |

Go resolves public URLs at request time. Publishing a new slug, editing a
translation, changing tags, or choosing a different home page takes effect
without rebuilding assets or redeploying the binary. Each translation keeps
its own revision history.

### Public website

Use typed templ components for the document layout, tag navigation, language
selector, and article view. Render Markdown with Goldmark, keeping raw HTML
disabled. Keep the insertion of rendered Markdown in one reviewed component
and let templ escape ordinary text.

For self-contained HTML pages, keep the navigation and language selector in
the parent document. Load the published document in a sandboxed iframe so its
scripts stay isolated from the site and editor. Test that scripts still work
inside the frame and cannot access the parent document.

Use ordinary links for navigation and small TypeScript modules for features
such as theme switching. Add React to a public page only if the interaction
benefits from it.

### Management UI and shared styling

Use React for editor state and shadcn/ui for controls such as dialogs, tag
pickers, and menus. Keep validation and publishing rules in Go so every write
follows the same rules.

Configure Tailwind to scan both `.templ` and `.tsx` files. Share CSS variables
for colors, typography, spacing, and themes. The two interfaces have separate
component implementations because shadcn/ui React components cannot be used
directly in templ. Keep the editor's JavaScript out of the public reading path.

## Why these choices

### Vite for the editor

Go handles public routing and rendering, so the frontend build only needs to
produce browser assets. Vite provides a development server and bundles the
React editor and public scripts for embedding in the Go binary. The editor
can use [shadcn/ui](https://ui.shadcn.com/docs/installation/vite) without
adding a JavaScript server to production.

### templ over html/template

The current templates are parsed at startup. A misspelled field can still go
undetected until a request executes the affected branch. Tests can catch
these errors only on paths they exercise.

[templ](https://github.com/a-h/templ) generates Go code from component files.
Generation checks template syntax, then the Go compiler checks field references
and component arguments. Rendering still happens at request time. The tradeoff
is an extra generator and the need to keep its output current, a workflow we
already use for sqlc.

## Build and verification

1. Pin the templ generator and run it alongside sqlc in `make generate`.
   Commit generated Go files. In CI, regenerate and fail on changed or newly
   generated files missing from version control.
2. Run TypeScript type checking separately from the Vite build. Build the
   editor, public scripts, and Tailwind styles before compiling Go so
   `go:embed` includes the finished assets.
3. Run Go tests and build the binary. Keep Node and frontend build tools in
   the build stage. Production needs the binary and persistent SQLite storage.

Compilation cannot verify the rendered document or browser behavior. Cover
public responses, redirects, translation selection, revision history, and
management access controls with integration tests. Verify the reading
experience without JavaScript and iframe isolation in a browser.

## Storage implemented in migration 00004

A page keeps its UUID and slug. Each distinct language in its revisions represents
a translation. The primary key is now (page ID, language, revision number), so each
translation starts at revision 1. The publishing service stores lowercase language
codes. Omitting the language when reading or updating selects the page's default.
On creation, the first language becomes the default. Languages have UUIDs and unique codes. Revisions reference those codes and
store their localized titles. Migration 8 imports existing codes and maps
`und` to English, placing those revisions before any existing English ones.
New pages without an explicit code use English or the first enabled code.
Public requests select an enabled language from the URL, then the site-wide
`pages.language` cookie, then the enabled default. A missing translation falls
back to the page's original language or another enabled translation. Pages
with no enabled translation are omitted from indexes and return 404.

Tags have UUIDs, case-sensitive names, descriptions and a visibility flag.
Editors select existing tags by name. Assignments use UUIDs and span all translations. Publishing with a nil tag slice
preserves the current assignments. A supplied list replaces them in the same
transaction as the revision, and an empty list clears them. The public tag list
includes all visible tags, even those without pages. Deleting a tag cascades
to its assignments. Changing the main page updates a singleton reference
to a published page. It starts unset, and the query returns `sql.ErrNoRows`.

The React editor uses the [management API](management-api.md) for translations,
tags and home page selection. Public links use `?language=` to select a
translation. The basic form handles direct editor links without JavaScript.
The root shows a page index until the publisher selects a home page.

Back up the database before upgrading. The down migration refuses to remove
language, tag or home page data that v1 cannot store.
