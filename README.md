# Pages

Publish a self-contained HTML page at a stable URL and keep every published revision.

## Run locally

Requires Go 1.27.1 or later.

```sh
go run . -addr 127.0.0.1:8080 -db storage.sqlite
```

Open [the management UI](http://127.0.0.1:8080/manage), enter a path such as
`llm-cost-calculator`, and paste an HTML document. You can try the
[sample calculator](llm-cost-calculator.html). Publish the page and share its
`/hosted/llm-cost-calculator` URL. Open the page in the management UI to publish a new
version or view earlier source under **Version history**.

## Deploy with Docker Compose

Push to `main` to test and publish `ghcr.io/paveltessman/pages:latest` for Linux
amd64 and arm64. GitHub Actions also tags the image with the full commit SHA.
Manual runs on other branches publish only the SHA tag.

After the first successful build, make the GHCR package public for anonymous pulls.
For a private package, run `docker login ghcr.io -u YOUR_GITHUB_USERNAME` on the VPS
and enter a classic personal access token with `read:packages` at the password prompt.

On a VPS with Docker and Compose installed, download just the Compose file.
For a private repository, copy [compose.yaml](compose.yaml) to the VPS instead
of using the public download command.

```sh
mkdir -p ~/pages && cd ~/pages
curl -fsSLo compose.yaml https://raw.githubusercontent.com/paveltessman/pages/main/compose.yaml
docker compose up -d
curl -fsS http://127.0.0.1:8080/manage
```

The service listens on the VPS loopback interface. Point a host reverse proxy at
`127.0.0.1:8080` and protect the management routes as described below.
The named volume `pages-data` keeps `/data/storage.sqlite` across container
replacements. Avoid `docker compose down -v` unless you intend to delete the data.

To update, back up the database and run these commands from the same directory.

```sh
docker compose pull
docker compose up -d
```

To pin a specific build, replace `latest` in `compose.yaml` with its full commit SHA.

## Protect management routes with Caddy

With Caddy 2.8 or later running on the VPS host, run `caddy hash-password`
and enter your password at the prompt. Add this site block to
`/etc/caddy/Caddyfile`, replacing the domain and `HASH_FROM_CADDY` with
your domain and the full hash. The login username is `admin`.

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

Both viewing and publishing under `/manage` require credentials.
Published pages under `/hosted/` remain public. Keep the Compose port
bound to loopback so external requests go through Caddy.

## Deployment notes

Build with `go build .` and run the binary behind a reverse proxy. Store the database in
a persistent, writable directory. The server applies migrations on startup.

The default file is `storage.sqlite`. To upgrade an existing deployment, stop the server
and rename `pages.db` and any associated `-wal` and `-shm` files to use the new base
name, or keep using `-db pages.db`. The migration assigns UUIDs to pages and preserves
slugs and revision numbers.

Anyone who can reach the app can use its management UI and publish pages. For a shared
deployment, require authentication at the reverse proxy for `/manage` and `/manage/*` on
all methods. Preserve the public Host header when forwarding requests and leave
`/hosted/*` accessible to the intended viewers.

Hosted documents run in a browser sandbox that allows JavaScript and gives each document
an opaque origin. Features that require a normal origin, such as cookies and local
storage, and form submissions are unavailable in hosted documents.

## Develop

Run `go test ./...`. After editing queries or migrations in `db/`, regenerate the Go
query bindings with `sqlc generate` (sqlc v1.31.1).
