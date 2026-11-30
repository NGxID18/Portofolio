SHELL := /bin/bash

TOOLS_DIR := .tools
BIN_DIR := bin

TEMPL_VERSION ?= v0.3.1118
TAILWIND_VERSION ?= v4.3.5
ESBUILD_VERSION ?= 0.28.2

UNAME_M := $(shell uname -m)
ifeq ($(UNAME_M),x86_64)
	ARCH := x64
	TEMPL_ARCH := x86_64
else ifeq ($(UNAME_M),aarch64)
	ARCH := arm64
	TEMPL_ARCH := arm64
else ifeq ($(UNAME_M),arm64)
	ARCH := arm64
	TEMPL_ARCH := arm64
else
	$(error Unsupported architecture: $(UNAME_M))
endif

GO := $(shell if [ -x "$(TOOLS_DIR)/go/bin/go" ]; then echo "$(CURDIR)/$(TOOLS_DIR)/go/bin/go"; else command -v go 2>/dev/null || echo go; fi)
TAILWIND := $(TOOLS_DIR)/tailwindcss
ESBUILD := $(TOOLS_DIR)/esbuild
TEMPL := $(shell if [ -x "$(TOOLS_DIR)/templ" ]; then echo "$(TOOLS_DIR)/templ"; else command -v templ 2>/dev/null || true; fi)

.PHONY: all tools generate assets build vet test check run clean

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
	@if [ ! -x "$(TOOLS_DIR)/templ" ]; then \
		echo "Downloading templ $(TEMPL_VERSION) (Linux_$(TEMPL_ARCH))..."; \
		curl -fsSL "https://github.com/a-h/templ/releases/download/$(TEMPL_VERSION)/templ_Linux_$(TEMPL_ARCH).tar.gz" | tar -xz -C "$(TOOLS_DIR)" templ; \
		chmod +x "$(TOOLS_DIR)/templ"; \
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
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/server ./cmd/server

vet:
	$(GO) vet ./...

test:
	$(GO) test -race -count=1 ./...

check: generate assets vet test build

run: assets
	$(GO) run ./cmd/server

clean:
	rm -rf $(BIN_DIR) web/static/css/output.css web/static/js/app.js coverage.out
