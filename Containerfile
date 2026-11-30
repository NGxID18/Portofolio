# syntax=docker/dockerfile:1

FROM docker.io/library/golang:1.27-bookworm AS builder

ARG TARGETARCH=amd64
ARG TAILWIND_VERSION=v4.3.5
ARG ESBUILD_VERSION=0.28.2

WORKDIR /src

RUN set -eux; \
    case "${TARGETARCH}" in \
      amd64) TOOL_ARCH="x64" ;; \
      arm64) TOOL_ARCH="arm64" ;; \
      *) echo "Unsupported TARGETARCH: ${TARGETARCH}" && exit 1 ;; \
    esac; \
    curl -fsSL "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-linux-${TOOL_ARCH}" -o /usr/local/bin/tailwindcss; \
    chmod +x /usr/local/bin/tailwindcss; \
    curl -fsSL "https://registry.npmjs.org/@esbuild/linux-${TOOL_ARCH}/-/linux-${TOOL_ARCH}-${ESBUILD_VERSION}.tgz" | tar -xz -C /usr/local/bin --strip-components=2 package/bin/esbuild; \
    chmod +x /usr/local/bin/esbuild

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN tailwindcss -i web/src/css/input.css -o web/static/css/output.css --minify && \
    esbuild web/src/ts/app.ts --bundle --minify --outfile=web/static/js/app.js && \
    CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH}" go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.source="https://github.com/NGxID18/Portofolio" \
      org.opencontainers.image.title="ngxid18-portofolio" \
      org.opencontainers.image.description="Portfolio web application for Fitznigel Diamond Daniel Ginting (@ngxid18)" \
      org.opencontainers.image.licenses="MIT"

COPY --from=builder /out/server /server

ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot

ENTRYPOINT ["/server"]
