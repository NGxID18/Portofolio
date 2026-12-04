# `@ngxid18` Portfolio

Minimalist portfolio for **Fitznigel Diamond Daniel Ginting (`@ngxid18`)**, featuring bio, GitHub projects, and contact info — built with **Go**, **`templ`**, **TypeScript**, and **Tailwind CSS v4**, embedded into a single static binary and packaged as a `distroless:nonroot` OCI image.

## Tech Stack

- **Backend**: Go 1.26+ (`chi/v5`, `log/slog`, `//go:embed`)
- **HTML**: `templ` (compile-time auto-escaped)
- **Styling & Scripts**: Tailwind CSS v4 standalone CLI + strict TypeScript (`esbuild`)
- **Container & CI/CD**: Multi-stage `Containerfile` → `gcr.io/distroless/static-debian12:nonroot`, published to `ghcr.io/ngxid18/portofolio` via GitHub Actions

## Project Structure

```text
cmd/server/     # Entrypoint, wiring, graceful shutdown
internal/       # Backend packages (config, middleware, handler, store)
web/            # Frontend (templ components, Tailwind CSS, TypeScript, static assets)
```

## Local Development

```bash
cp .env.example .env
make tools
make check
make run
```

## Container Usage (`cockpit-podman`)

Image pulls and container lifecycle are managed manually:

```bash
podman pull ghcr.io/ngxid18/portofolio:latest
podman run --rm -p 80:8080 ghcr.io/ngxid18/portofolio:latest
```

- **System container**: Map **Host `80` → Container `8080`** (internal port remains `8080` for `nonroot`).
- **Environment**: `PORT=8080`, `APP_ENV=production`, `COOKIE_SECURE=true` (set `false` only for plain HTTP), `CONTACT_EMAIL=ngxid18@gmail.com`.
- **Health checks**: `GET /healthz` (`200 OK`) and `GET /readyz` (`200 OK`).
