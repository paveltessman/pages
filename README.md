# Pages

Publish a personal site from Markdown and self-contained HTML. Each page has a stable path, shared tags and a separate revision history for each translation.

## Run locally

Requires Go 1.27.1 or later, Node.js 24 LTS with npm, and Make.
The first run installs the locked frontend dependencies. Node is only needed
during development and builds.

```sh
make run
```

Open [the management UI](http://127.0.0.1:8080/manage), enter a path such as
`llm-cost-calculator`, select **HTML**, and paste an HTML document. You can try the
[sample calculator](llm-cost-calculator.html). Choose **Create** to save the first version privately.
Choose **Publish page** when you’re ready to share its
`/public/llm-cost-calculator` URL. Open the page in the management UI to publish a new
version or view earlier source under **Version history**.

Choose **Unpublish page** to hide all translations from listings and make public
links return 404. You can still edit the page and click **Save**. Choose
**Publish page** to restore the latest saved versions at the same URLs.
While the selected home page is hidden, visitors see the public page list.

For Markdown, choose **Markdown** under **Format**, paste the text, publish, and open the public URL. Pages follows your system theme until you switch modes. The choice is saved in this browser and shared across the editor and public pages. Custom HTML can respond to the selected theme with `prefers-color-scheme`. Use **Print** for a light, document-only printout. Goldmark renders GitHub-flavored Markdown, including tables and task lists. Embedded HTML is disabled. Each revision keeps its original source and format.

## Organize a site

1. In **Manage languages**, choose **Edit** to change public visibility or open
   pages that still need translation. English starts enabled and Russian starts disabled.
   Editors can write both languages at any time. At least one must stay public.
   The reader's selection controls navigation, tools, tag translations and page versions.
2. Create tags in **Manage tags**. In the page editor, search and select
   existing tags. Changes save immediately across translations without creating
   a revision. New pages save their tags when you click **Create**.
   Choose **Edit** on a tag and switch languages to edit names and descriptions.
   **Save changes** saves all edited languages together.
   Missing translations use the original tag text. Renaming changes
   the public URL and keeps assignments. Uncheck **Show in public navigation**
   to hide a tag from the header. Anyone with the link can still open it.
   **Delete tag** permanently removes the tag from all pages and leaves the
   pages intact.
3. Select a **Page language** to write its title and content. For example, publishing
   `ru` on the calculator creates `/public/llm-cost-calculator?language=ru`.
   Reader language choices persist across the public site in a cookie.
   Missing translations use the original language if enabled, then the first
   available language by code. Language drafts are held
   in memory while switching between them. Save before leaving the editor.
4. Choose **Set as home page** on a published page to redirect `/` to it.
   Until a home page is selected, the root lists all published pages.
5. Select a version to inspect it. **Copy to editor** puts its source and
   format into your draft. Publish to create a new revision.
6. Choose **Delete page** in the editor and confirm to permanently remove all
   versions in every language. Tags remain available. Deleting the home page
   restores the list of published pages at `/`.

**Upgrading from v1** — back up SQLite before startup. The migration keeps
page IDs, slugs and history. Update existing links from `/hosted/{slug}` to
`/public/{slug}`. Old URLs return 404. All published pages are public,
including pages without tags.

## Deploy with Docker Compose

Run the publishing workflow to publish `ghcr.io/paveltessman/pages:latest`. GitHub
Actions also tags the image with the full commit SHA.

After the first successful build, make the GHCR package public for anonymous pulls. For
a private package, run `docker login ghcr.io -u YOUR_GITHUB_USERNAME` on the VPS and
enter a classic personal access token with `read:packages` at the password prompt.

On a VPS with Docker and Compose installed, download just the Compose file. For a
private repository, copy [compose.yaml](compose.yaml) to the VPS instead of using the
public download command.

```sh
mkdir -p ~/pages && cd ~/pages
curl -fsSLo compose.yaml https://raw.githubusercontent.com/paveltessman/pages/main/compose.yaml
docker compose up -d
curl -fsS http://127.0.0.1:8080/manage
```

The service listens on the VPS loopback interface. Point a host reverse proxy at
`127.0.0.1:8080` and protect the management routes as described below.

To update, back up the database and run these commands from the same directory.

```sh
docker compose pull
docker compose up -d
```

To pin a specific build, replace `latest` in `compose.yaml` with its full commit SHA.

## Protect management routes with Caddy

With Caddy 2.8 or later running on the VPS host, run `caddy hash-password` and enter
your password at the prompt. Add this site block to `/etc/caddy/Caddyfile`, replacing
the domain and `HASH_FROM_CADDY` with your domain and the full hash. The login username
is `admin`.

```caddyfile
pages.example.com {
    @management path /manage /manage/*
    basic_auth @management {
        admin HASH_FROM_CADDY
    }

    reverse_proxy 127.0.0.1:8080
}
```

Validate and reload a systemd-managed Caddy installation.

```sh
sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
```

Both viewing and publishing under `/manage` require credentials. Published pages under
`/public/` remain public. Keep the Compose port bound to loopback so external requests
go through Caddy.

## HTML isolation

The public reader loads HTML in a sandboxed iframe that allows JavaScript and gives each document
an opaque origin. The editor preview disables scripts. Features that require a normal origin, such as cookies and local
storage, and form submissions are unavailable in hosted documents.

## Develop

Run `make build` for the standalone Go binary or `make run` to start the
server. Both run TypeScript checks and Vite first. To override server defaults,
use `make run ARGS="-addr 127.0.0.1:8081 -db dev.sqlite"`.

Air watches Go, templ, SQL and frontend files and restarts the server after
a successful rebuild. Refresh the browser to see changes. The first run
downloads Air and templ through Go. Query changes still need `make generate`.

- `make frontend` builds the files embedded by Go. Run it before using Go
  commands directly on a fresh checkout and after editing frontend sources.
  Restart the binary to pick up changes.
- `make generate` regenerates sqlc bindings and templ components. Install sqlc
  v1.31.1 on your PATH. Make runs the pinned templ generator through Go.
  Commit generated Go files alongside query, migration and template changes.
- `make test` builds the frontend and runs Go tests. `make check` also verifies
  module tidiness, runs vet, builds the binary and runs golangci-lint.
  Install golangci-lint v2.13.2 to match CI.

The Markdown reader uses `public.templ` with the small TypeScript entry in
`web/src/reader.ts`. The React editor mounts in `manage.templ` and starts in `web/src/manage.tsx`. Editing requires JavaScript. Shared Tailwind styles in
`web/src/styles.css` scan the root templ files and React sources. The
[management API](docs/management-api.md) powers the React editor.

For browser tests, run `make frontend`, then `npm --prefix web run playwright -- install chromium`
once. Run `make browser-test` to build Pages and test it with a temporary database.

## Adding a reader language

Add an entry to `internal/i18n/catalog.go` with a lowercase language code,
native name and all reader labels. Rebuild and restart the app. Startup adds
new codes as disabled without changing existing visibility settings. Editors can
then prepare translations and enable the language in **Manage languages**.
