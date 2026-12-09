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

.PHONY: help env deps run dev dev-oidc server server-oidc web-dev web-build web-typecheck \
	build build-for-linux build-for-linux-all test test-go test-web lint fmt tidy ci \
	keycloak-up keycloak-down keycloak-logs keycloak-reset docker-build docker-up docker-down \
	db-reset clean ensure-dist

help: ## Liste les cibles disponibles
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}'

.env: ## Crée .env à partir de .env.example
	cp .env.example .env

env: .env ## Crée .env à partir de .env.example
	@echo ".env prêt (valeurs de développement)."

ensure-dist: ## Garantit que web/dist existe (pour go embed)
	@mkdir -p web/dist && touch web/dist/.gitkeep

deps: ## Installe les dépendances Go et front
	go mod download
	$(PNPM) install

run: .env build ## Build complet puis lance le binaire avec UI embarquée (:8080)
	@$(LOAD_ENV) XMAS_BASE_URL=$(BASE_URL) ./bin/$(BINARY) --addr $(ADDR) --db $(DB)

dev: .env ensure-dist ## Serveur Go + Vite en parallèle (auth désactivée par défaut)
	$(MAKE) -j2 server web-dev

dev-oidc: .env ensure-dist ## Comme dev, avec le vrai parcours Keycloak
	$(MAKE) -j2 server-oidc web-dev

server: .env ensure-dist ## Serveur Go seul (go run, sans rebuild du front)
	@$(LOAD_ENV) go run ./cmd/server --addr $(ADDR) --db $(DB)

server-oidc: .env ensure-dist ## Serveur Go seul avec XMAS_AUTH_MODE=oidc
	@$(LOAD_ENV) XMAS_AUTH_MODE=oidc go run ./cmd/server --addr $(ADDR) --db $(DB)

web-dev: web/node_modules ## Vite seul (:5173, proxifie /api /auth /healthz)
	$(PNPM) dev

web/node_modules: web/package.json web/pnpm-lock.yaml
	$(PNPM) install
	@touch web/node_modules

web-build: web/node_modules ## Build du front dans web/dist
	$(PNPM) build
	@touch web/dist/.gitkeep

web-typecheck: web/node_modules ## Vérification TypeScript du front
	$(PNPM) typecheck

build: web-build ## Binaire bin/xmascount avec le front embarqué
	$(GOBUILD) -o bin/$(BINARY) ./cmd/server

build-for-linux: web-build ## Binaire Linux (LINUX_ARCH=amd64 par défaut)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(LINUX_ARCH) go build -trimpath -ldflags="$(LDFLAGS)" -o bin/linux-$(LINUX_ARCH)/$(BINARY) ./cmd/server

build-for-linux-all: web-build ## Binaires Linux amd64 et arm64
	@for arch in amd64 arm64; do \
		echo "→ linux/$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" -o bin/linux-$$arch/$(BINARY) ./cmd/server || exit 1; \
	done

test: ensure-dist web/node_modules ## go vet + tests Go + tests front + typecheck
	go vet ./...
	go test ./...
	$(PNPM) test
	$(PNPM) typecheck

test-go: ## Tests Go uniquement
	go vet ./...
	go test ./...

test-web: web/node_modules ## Tests front + typecheck
	$(PNPM) test
	$(PNPM) typecheck

GOLANGCI ?= $(shell command -v golangci-lint 2>/dev/null || echo go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)
lint: ## Lint Go (golangci-lint)
	$(GOLANGCI) run

fmt: ## Formatte les fichiers Go
	gofmt -w $$(find cmd internal web -name '*.go')

tidy: ## go mod tidy
	go mod tidy

ci: test lint build ## Pipeline locale complète

keycloak-up: ## Démarre Keycloak de dev (:8081)
	docker compose up -d keycloak

keycloak-down: ## Arrête les conteneurs de dev
	docker compose down

keycloak-logs: ## Suit les logs Keycloak
	docker compose logs -f keycloak

keycloak-reset: ## Réinitialise Keycloak et réimporte le realm (conserve la base de l'app)
	docker compose rm -sf keycloak
	docker volume rm xmascount_keycloak-data 2>/dev/null || true
	docker compose up -d keycloak

docker-build: ## Construit l'image de l'application
	docker compose --profile full build app

docker-up: ## Démarre Keycloak + l'application (profil full)
	docker compose --profile full up -d --build

docker-down: ## Arrête la stack complète
	docker compose --profile full down

db-reset: ## Supprime la base SQLite de dev (confirmation demandée)
	@printf "Supprimer %s ? [y/N] " "$(DB)"; read answer; \
	[ "$$answer" = "y" ] || { echo "Annulé."; exit 1; }; \
	rm -f "$(DB)" "$(DB)-wal" "$(DB)-shm"; \
	echo "Base supprimée."

clean: ## Supprime bin/ et web/dist (pas la base)
	rm -rf bin web/dist
