# Pages

Publish a Markdown document or self-contained HTML page at a stable URL and keep every published revision.

## Run locally

Requires Go 1.27.1 or later, Node.js 24 LTS with npm, and Make.
The first run installs the locked frontend dependencies. Node is only needed
during development and builds.

```sh
make run
```

Open [the management UI](http://127.0.0.1:8080/manage), enter a path such as
`llm-cost-calculator`, and paste an HTML document. You can try the
[sample calculator](llm-cost-calculator.html). Publish the page and share its
`/hosted/llm-cost-calculator` URL. Open the page in the management UI to publish a new
version or view earlier source under **Version history**.

For Markdown, choose **Markdown** under **Format**, paste the text, publish, and open the public URL. The reader starts with your system theme. Use the theme button to switch or **Print** for a light, document-only printout. Goldmark renders GitHub-flavored Markdown, including tables and task lists. Embedded HTML is disabled. Each revision keeps its original source and format.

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
`/hosted/` remain public. Keep the Compose port bound to loopback so external requests
go through Caddy.

## Hosting document

Hosted documents run in a browser sandbox that allows JavaScript and gives each document
an opaque origin. Features that require a normal origin, such as cookies and local
storage, and form submissions are unavailable in hosted documents.

## Develop

Run `make build` for the standalone Go binary or `make run` to start the
server. Both run TypeScript checks and Vite first. To override server defaults,
use `make run ARGS="-addr 127.0.0.1:8081 -db dev.sqlite"`.

- `make frontend` builds the files embedded by Go. Run it before using Go
  commands directly on a fresh checkout and after editing frontend sources.
  Restart the binary to pick up changes.
- `make generate` regenerates sqlc bindings and templ components. Install sqlc
  v1.31.1 on your PATH. Make runs the pinned templ generator through Go.
  Commit generated Go files alongside query, migration and template changes.
- `make test` builds the frontend and runs Go tests. `make check` also verifies
  module tidiness, runs vet, builds the binary and runs golangci-lint.
  Install golangci-lint v2.13.2 to match CI.

The Markdown reader uses `markdown.templ` with the small TypeScript entry in
`web/src/reader.ts`. The current form editor mounts a React source size
indicator from `web/src/manage.tsx`. Shared Tailwind styles in
`web/src/styles.css` scan the root templ files and React sources. The
[management API](docs/management-api.md) supports the next editor features.
