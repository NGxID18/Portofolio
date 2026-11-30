# `@ngxid18` Portfolio

Portfolio & infrastructure showcase for **Fitznigel Diamond Daniel Ginting (`@ngxid18`)**, built with **Go**, **`templ`**, **HTMX**, **TypeScript**, and **Tailwind CSS v4** — zero runtime Node.js, embedded into a single static binary, and packaged as a minimal `distroless:nonroot` OCI image.

## Tech Stack

- **Backend**: Go 1.24+ (`chi/v5`, `log/slog`, `//go:embed`)
- **HTML & Partials**: `templ` + HTMX (vendored locally)
- **Styling & Scripts**: Tailwind CSS v4 standalone CLI + strict TypeScript (`esbuild`)
- **Telemetry**: cgroups v2 memory limits with `/proc` fallback and default kernel patch masking
- **Container & CI/CD**: Multi-stage `Containerfile` → `gcr.io/distroless/static-debian12:nonroot`, built and published to `ghcr.io/ngxid18/portofolio` via GitHub Actions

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
