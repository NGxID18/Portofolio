# `@ngxid18` Portfolio

Minimalist portfolio for **Fitznigel Diamond Daniel Ginting (`@ngxid18`)**, featuring bio, GitHub projects, and contact info — built with **Go**, **`templ`**, **TypeScript**, and **Tailwind CSS v4**, embedded into a single static binary and packaged as a `distroless:nonroot` OCI image.

## Tech Stack

- **Backend**: Go 1.26+ (`chi/v5`, `log/slog`, `//go:embed`)
- **HTML**: `templ` (compile-time auto-escaped)
- **Styling & Scripts**: Tailwind CSS v4 standalone CLI + strict TypeScript (`esbuild`)
- **Container & CI/CD**: Multi-stage `Containerfile` → `gcr.io/distroless/static-debian12:nonroot`, published to `ghcr.io/ngxid18/portofolio` via GitHub Actions

## Local Development

```bash
cp .env.example .env
make tools
make check
make run
```

## Container Usage

```bash
podman pull ghcr.io/ngxid18/portofolio:latest
podman run --rm -p 80:8080 ghcr.io/ngxid18/portofolio:latest
```

The container listens internally on `8080` as `nonroot` (`distroless`); map host port `80` → `8080` as a System container in `cockpit-podman`. See [deploy/podman/README.md](deploy/podman/README.md) for details.
