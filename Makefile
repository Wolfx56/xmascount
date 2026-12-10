MODULE      := github.com/Wolfx56/xmascount
BINARY      := xmascount
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -s -w -X $(MODULE)/internal/version.Version=$(VERSION)

ADDR        ?= :8080
DB          ?= ./data/xmascount.db
BASE_URL    ?= http://localhost:8080
LINUX_ARCH  ?= amd64
PNPM        := pnpm --dir web
GOBUILD     := CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)"
LOAD_ENV    := set -a; [ -f .env ] && . ./.env; set +a;

.DEFAULT_GOAL := help

.PHONY: help env version deps run dev dev-oidc server server-oidc web-dev web-build web-typecheck \
	build build-for-linux build-for-linux-all test test-go test-web lint fmt tidy ci \
	keycloak-up keycloak-down keycloak-logs keycloak-reset docker-build docker-up docker-down \
	db-reset clean ensure-dist

help: ## List available targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}'

.env: ## Create .env from .env.example
	cp .env.example .env

env: .env ## Create .env from .env.example
	@echo ".env ready (development values)."

version: ## Print the version injected into a build (from the Git tag)
	@echo $(VERSION)

ensure-dist: ## Ensure web/dist exists (for go embed)
	@mkdir -p web/dist && touch web/dist/.gitkeep

deps: ## Install Go and front-end dependencies
	go mod download
	$(PNPM) install

run: .env build ## Full build then run the binary with the embedded UI (:8080)
	@$(LOAD_ENV) XMAS_BASE_URL=$(BASE_URL) ./bin/$(BINARY) --addr $(ADDR) --db $(DB)

dev: .env ensure-dist ## Go server + Vite in parallel (auth disabled by default)
	$(MAKE) -j2 server web-dev

dev-oidc: .env ensure-dist ## Like dev, with the real Keycloak flow
	$(MAKE) -j2 server-oidc web-dev

server: .env ensure-dist ## Go server only (go run, without rebuilding the front end)
	@$(LOAD_ENV) go run ./cmd/server --addr $(ADDR) --db $(DB)

server-oidc: .env ensure-dist ## Go server only with XMAS_AUTH_MODE=oidc
	@$(LOAD_ENV) XMAS_AUTH_MODE=oidc go run ./cmd/server --addr $(ADDR) --db $(DB)

web-dev: web/node_modules ## Vite only (:5173, proxies /api /auth /healthz)
	$(PNPM) dev

web/node_modules: web/package.json web/pnpm-lock.yaml
	$(PNPM) install
	@touch web/node_modules

web-build: web/node_modules ## Build the front end into web/dist
	$(PNPM) build
	@touch web/dist/.gitkeep

web-typecheck: web/node_modules ## Front-end TypeScript check
	$(PNPM) typecheck

build: web-build ## bin/xmascount binary with the embedded front end
	$(GOBUILD) -o bin/$(BINARY) ./cmd/server

build-for-linux: web-build ## Linux binary (LINUX_ARCH=amd64 by default)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(LINUX_ARCH) go build -trimpath -ldflags="$(LDFLAGS)" -o bin/linux-$(LINUX_ARCH)/$(BINARY) ./cmd/server

build-for-linux-all: web-build ## Linux amd64 and arm64 binaries
	@for arch in amd64 arm64; do \
		echo "→ linux/$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" -o bin/linux-$$arch/$(BINARY) ./cmd/server || exit 1; \
	done

test: ensure-dist web/node_modules ## go vet + Go tests + front tests + typecheck
	go vet ./...
	go test ./...
	$(PNPM) test
	$(PNPM) typecheck

test-go: ## Go tests only
	go vet ./...
	go test ./...

test-web: web/node_modules ## Front tests + typecheck
	$(PNPM) test
	$(PNPM) typecheck

GOLANGCI ?= $(shell command -v golangci-lint 2>/dev/null || echo go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)
lint: ## Go lint (golangci-lint)
	$(GOLANGCI) run

fmt: ## Format Go files
	gofmt -w $$(find cmd internal web -name '*.go')

tidy: ## go mod tidy
	go mod tidy

ci: test lint build ## Full local pipeline

keycloak-up: ## Start the development Keycloak (:8081)
	docker compose up -d keycloak

keycloak-down: ## Stop the development containers
	docker compose down

keycloak-logs: ## Follow Keycloak logs
	docker compose logs -f keycloak

keycloak-reset: ## Reset Keycloak and reimport the realm (keeps the app database)
	docker compose rm -sf keycloak
	docker volume rm xmascount_keycloak-data 2>/dev/null || true
	docker compose up -d keycloak

docker-build: ## Build the application image
	VERSION=$(VERSION) docker compose --profile full build app

docker-up: ## Start Keycloak + the application (full profile)
	VERSION=$(VERSION) docker compose --profile full up -d --build

docker-down: ## Stop the full stack
	docker compose --profile full down

db-reset: ## Delete the development SQLite database (confirmation required)
	@printf "Delete %s? [y/N] " "$(DB)"; read answer; \
	[ "$$answer" = "y" ] || { echo "Cancelled."; exit 1; }; \
	rm -f "$(DB)" "$(DB)-wal" "$(DB)-shm"; \
	echo "Database deleted."

clean: ## Remove bin/ and web/dist (not the database)
	rm -rf bin web/dist
