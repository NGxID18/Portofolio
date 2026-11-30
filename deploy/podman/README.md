# Podman & `cockpit-podman` Deployment Notes

Run the portfolio image as a **System container** in `cockpit-podman` (single container for the app, or grouped in a Pod if adding optional Valkey 8 later).

> **Manual Pull & Updates Only**: Image pulls, container creation, and updates in `cockpit-podman` are strictly manual. No `io.containers.autoupdate` labels or automated server deploys are used.

## 1. System Container Setup in `cockpit-podman`

1. Pull **`ghcr.io/ngxid18/portofolio:latest`** (selected as **System** container so host port `80` can be bound directly).
2. **Port Mapping**:
   - **Host port**: `80` → **Container port**: `8080`
   - Keep `PORT=8080` inside the container because it runs as `USER nonroot:nonroot` (`distroless`) and cannot bind ports `< 1024` internally.
3. **Environment Variables**:
   - `PORT=8080`
   - `APP_ENV=production`
   - `COOKIE_SECURE=true` *(set `false` temporarily only if testing plain HTTP on port 80 without TLS)*
   - `SITE_URL=http://localhost` *(or your HTTPS domain)*
   - `CONTACT_EMAIL=ngxid18@gmail.com`
   - `TELEMETRY_FULL_KERNEL=false`
   - *(Phase 4+ external PostgreSQL 18)*: `DATABASE_URL=postgres://<user>:<pass>@100.100.1.10:5432/<db>?sslmode=require`
4. *(Optional)* Add **Valkey 8** (`docker.io/valkey/valkey:8-alpine`) inside a Pod if offloading caching/rate-limiting from in-memory (`VALKEY_URL=redis://127.0.0.1:6379/0`).

## 2. Health Checks

- `GET /healthz` → `200 OK` (process liveness)
- `GET /readyz` → `200 OK` (dependency readiness)
