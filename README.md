# Pages

Publish a Markdown document or self-contained HTML page at a stable URL and keep every published revision.

## Run locally

Requires Go 1.27.1 or later.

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

Run `make test` for Go tests or `make check` for tests, module tidiness, vet and
linting. Install `golangci-lint` v2.13.2 on your PATH to match CI.

After editing queries or migrations in `db/`, run `make generate` with sqlc v1.31.1.
Use `make help` to list targets. To override server defaults, pass flags with
`make run ARGS="-addr 127.0.0.1:8081 -db dev.sqlite"`.
