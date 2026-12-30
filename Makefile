.PHONY: dev test build templ css migrate tools smoke tailwind env-check db-up

APP              := bin/server
BIN_DIR          := bin
TAILWIND_VERSION := v3.4.17
TAILWIND_BIN     := $(BIN_DIR)/tailwindcss
TEMPL_VERSION    := $(shell awk '$$1=="github.com/a-h/templ"{print $$2; exit}' go.mod)
DATABASE_URL     ?= postgres://gosprig:gosprig@127.0.0.1:5432/gosprig?sslmode=disable

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)

ifeq ($(UNAME_S),Darwin)
  TAILWIND_OS := macos
else
  TAILWIND_OS := linux
endif

ifeq ($(UNAME_M),arm64)
  TAILWIND_ARCH := arm64
else ifeq ($(UNAME_M),aarch64)
  TAILWIND_ARCH := arm64
else
  TAILWIND_ARCH := x64
endif

TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/tailwindcss-$(TAILWIND_OS)-$(TAILWIND_ARCH)

ifneq (,$(wildcard .env))
include .env
export
endif

# Pin templ to the version in go.mod so a fresh clone does not need a global install.
TEMPL := go run github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)

tools: $(TAILWIND_BIN)
	@echo "templ $(TEMPL_VERSION) will run via go run (no global install required)"
	@echo "tailwindcss $(TAILWIND_VERSION) cached at $(TAILWIND_BIN)"

$(TAILWIND_BIN):
	@mkdir -p $(BIN_DIR)
	@echo "Downloading Tailwind standalone $(TAILWIND_VERSION) ($(TAILWIND_OS)-$(TAILWIND_ARCH))..."
	@if ! command -v curl >/dev/null 2>&1; then \
		echo "curl is required to download the Tailwind standalone binary."; \
		exit 1; \
	fi
	@curl -fsSL "$(TAILWIND_URL)" -o "$(TAILWIND_BIN).tmp"
	@chmod +x "$(TAILWIND_BIN).tmp"
	@mv "$(TAILWIND_BIN).tmp" "$(TAILWIND_BIN)"
	@echo "Cached $(TAILWIND_BIN)"

tailwind: $(TAILWIND_BIN)

templ:
	@if [ -z "$(TEMPL_VERSION)" ]; then \
		echo "Could not read github.com/a-h/templ version from go.mod"; \
		exit 1; \
	fi
	$(TEMPL) generate

css: $(TAILWIND_BIN)
	$(TAILWIND_BIN) -c tailwind.config.js -i web/static/css/input.css -o web/static/css/app.css --minify

build: templ css
	CGO_ENABLED=0 go build -o $(APP) ./cmd/server

test: templ
	go test ./...

env-check:
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "Created .env from .env.example"; \
	fi

db-up: env-check
	@if ! command -v docker >/dev/null 2>&1; then \
		echo "Docker is required for make dev / make migrate."; \
		echo "Install Docker Desktop (macOS) or Docker Engine + Compose (Linux), then retry."; \
		echo "Or set DATABASE_URL to an existing Postgres instance and run: go run ./cmd/server"; \
		exit 1; \
	fi
	@if ! docker compose version >/dev/null 2>&1; then \
		echo "Docker Compose is required. Install the Compose plugin and retry."; \
		exit 1; \
	fi
	docker compose up -d db
	@echo "Waiting for Postgres to accept connections..."
	@i=0; \
	until docker compose exec -T db pg_isready -U gosprig -d gosprig >/dev/null 2>&1; do \
		i=$$((i+1)); \
		if [ $$i -ge 30 ]; then \
			echo "Postgres did not become ready. Check: docker compose logs db"; \
			exit 1; \
		fi; \
		sleep 1; \
	done
	@echo "Postgres is ready"

migrate: db-up
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/server -migrate

dev: templ css db-up
	@echo "Starting $(shell awk -F= '/^PRODUCT_NAME=/{print $$2}' .env 2>/dev/null || echo gosprig) on http://localhost:8080"
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/server

smoke: build
	@chmod +x scripts/smoke.sh
	./scripts/smoke.sh
