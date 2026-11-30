SHELL := /bin/bash

TOOLS_DIR := .tools
BIN_DIR := bin

TEMPL_VERSION ?= v0.3.1118
TAILWIND_VERSION ?= v4.3.5
ESBUILD_VERSION ?= 0.28.2
HTMX_VERSION ?= 2.0.11

UNAME_M := $(shell uname -m)
ifeq ($(UNAME_M),x86_64)
	ARCH := x64
else ifeq ($(UNAME_M),aarch64)
	ARCH := arm64
else ifeq ($(UNAME_M),arm64)
	ARCH := arm64
else
	$(error Unsupported architecture: $(UNAME_M))
endif

TAILWIND := $(TOOLS_DIR)/tailwindcss
ESBUILD := $(TOOLS_DIR)/esbuild
TEMPL := $(shell if [ -x "$(TOOLS_DIR)/templ" ]; then echo "$(TOOLS_DIR)/templ"; else command -v templ 2>/dev/null || true; fi)

.PHONY: all tools generate assets build vet test check run container-build clean

all: check

tools:
	@mkdir -p $(TOOLS_DIR) web/static/js web/static/css web/static/docs
	@if [ ! -x "$(TAILWIND)" ]; then \
		echo "Downloading tailwindcss $(TAILWIND_VERSION) (linux-$(ARCH))..."; \
		curl -fsSL "https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/tailwindcss-linux-$(ARCH)" -o "$(TAILWIND)"; \
		chmod +x "$(TAILWIND)"; \
	fi
	@if [ ! -x "$(ESBUILD)" ]; then \
		echo "Downloading esbuild $(ESBUILD_VERSION) (linux-$(ARCH))..."; \
		curl -fsSL "https://registry.npmjs.org/@esbuild/linux-$(ARCH)/-/linux-$(ARCH)-$(ESBUILD_VERSION).tgz" | tar -xz -C "$(TOOLS_DIR)" --strip-components=2 package/bin/esbuild; \
		chmod +x "$(ESBUILD)"; \
	fi
	@if [ ! -f "web/static/js/htmx.min.js" ]; then \
		echo "Vendoring htmx $(HTMX_VERSION)..."; \
		curl -fsSL "https://cdn.jsdelivr.net/npm/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js" -o web/static/js/htmx.min.js; \
	fi
	@if command -v go >/dev/null 2>&1 && [ ! -x "$(TOOLS_DIR)/templ" ]; then \
		echo "Installing templ $(TEMPL_VERSION)..."; \
		GOBIN="$(CURDIR)/$(TOOLS_DIR)" go install "github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)"; \
	fi

generate:
	@if [ -z "$(TEMPL)" ]; then \
		echo "templ not found. Run 'make tools' first."; \
		exit 1; \
	fi
	$(TEMPL) generate

assets:
	@if [ ! -x "$(TAILWIND)" ] || [ ! -x "$(ESBUILD)" ]; then \
		echo "Frontend build tools missing. Run 'make tools' first."; \
		exit 1; \
	fi
	@mkdir -p web/static/css web/static/js
	$(TAILWIND) -i web/src/css/input.css -o web/static/css/output.css --minify
	$(ESBUILD) web/src/ts/app.ts --bundle --minify --outfile=web/static/js/app.js

build: generate assets
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/server ./cmd/server

vet:
	go vet ./...

test:
	go test -race -count=1 ./...

check: generate assets vet test build

run: assets
	go run ./cmd/server

container-build:
	podman build -t portofolio:local -f Containerfile .

clean:
	rm -rf $(BIN_DIR) web/static/css/output.css web/static/js/app.js coverage.out
