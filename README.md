# Xmascount

[![CI](https://github.com/Wolfx56/xmascount/actions/workflows/ci.yml/badge.svg)](https://github.com/Wolfx56/xmascount/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Collect gifts, shared expenses and Christmas meals — a self-hosted,
single-family app built with Go, Vue and SQLite.

The gift and Christmas meal tricount for the family.

Xmascount replaces the end-of-year spreadsheet: gifts, extra expenses,
expense splitting, reimbursements and meal planning, in a Christmas-themed
interface.

> **Scope**: personal project, designed for a single family, a single
> instance and a single Christmas at a time (no multi-year support and no
> multi-tenancy).

## Features

- **Gifts** — list, price, one or more recipients, shared account
  (two payers at 50/50), participants and privacy.
- **Gift ideas** — idea list without amounts, one or more recipients, hidden
  from every recipient, convertible into a gift.
- **Extra expenses** — decoration, transport, drinks, wrapping…
- **Summary** — per-member balances and suggested reimbursements, with
  recorded payments (manual, partial, dated and annotated), remaining balances,
  a dedicated meals card and an undo action.
- **Meals** — sections by day, meals, dishes and assigned member, with an
  optional price per dish included in the recap.
- **Family** — members, roles, Keycloak linking, archiving.

> Current state: the six tabs are functional, with equal or custom
> splitting, gifts hidden to preserve surprises (a recipient who pays or
> takes part can buy for themselves), gift ideas kept secret from every
> recipient, balance calculation in cents, meal planning, Go and Vitest
> tests, GitHub Actions CI. See
> [`doc/specification.md`](doc/specification.md).

## Stack

- **Backend**: Go 1.26, Gin, SQLite (`modernc.org/sqlite`, pure Go), Keycloak
  OIDC (BFF + HttpOnly sessions).
- **Frontend**: Vue 3, Vite, TypeScript, Tailwind CSS 4, shadcn-vue, Pinia.
- **Deployment**: a single binary with the embedded front end, or a distroless
  Docker image.

## Quick start

Prerequisites: Go 1.26+, Node 26 LTS (minimum 22.12), pnpm 10+, Docker
(optional, for Keycloak).

```bash
make env          # creates .env from .env.example
make deps         # Go + front-end dependencies
make dev          # Go server :8080 + Vite :5173
```

Open <http://localhost:5173>. By default `XMAS_AUTH_MODE=none`: a "Dev"
administrator member is created and no Keycloak is required.

### With Keycloak

```bash
make keycloak-up   # Keycloak on http://localhost:8081, XMASCOUNT realm imported
make dev-oidc      # Go server + Vite with OIDC
```

Development accounts:

| User | Password | Role |
|---|---|---|
| `alice` | `alice` | admin |
| `bob` | `bob` | member |

Keycloak console: <http://localhost:8081> (`admin` / `admin`). These
credentials are reserved for local development.

### Production binary

```bash
make build
make run
```

`make run` builds the front end, embeds it in `bin/xmascount` and serves
the application on <http://localhost:8080>. For an OIDC deployment, set
`XMAS_BASE_URL`, `XMAS_OIDC_*` and pass `XMAS_AUTH_MODE=oidc`.

### Versioning

The version shown in the footer comes from the Git tag. Tags follow
`vMAJOR.MINOR.PATCH`; pushing one triggers
[`.github/workflows/release.yml`](.github/workflows/release.yml), which reruns
the tests, rebuilds the Linux binaries with that version, checks that
`xmascount --version` matches the tag (`amd64` by execution; `arm64`, which
cannot run on an x86 runner, by verifying its architecture and that the tag is
embedded), and publishes the GitHub release with the binaries and their
checksums.

```bash
make version                   # version the next build would inject
make build                     # version from git describe
./bin/xmascount --version
VERSION=v1.2.3 make build      # override (no .git, CI, source archive)
```

A clean tagged commit displays exactly `v1.2.3`; commits after a tag show
`v1.2.3-4-gabc1234`, an untagged repository shows the short commit hash, and
a modified tree adds `-dirty`. `make dev` shows `dev`. The value is also
exposed read-only on the public `GET /api/v1/version` endpoint.

## Configuration

All variables are described in [`.env.example`](.env.example) and in the
[spec](doc/specification.md#13-build-run-deployment).

| Variable | Default | Purpose |
|---|---|---|
| `XMAS_ADDR` | `:8080` | listen address |
| `XMAS_DB` | `./data/xmascount.db` | SQLite database |
| `XMAS_BASE_URL` | `http://localhost:8080` | public URL |
| `XMAS_AUTH_MODE` | `oidc` | `oidc` or `none` (dev) |
| `XMAS_OIDC_ISSUER` | — | `http://localhost:8081/realms/XMASCOUNT` |
| `XMAS_OIDC_CLIENT_ID` | — | `xmascount-web` |
| `XMAS_OIDC_CLIENT_SECRET` | — | client secret |
| `XMAS_OIDC_ADMIN_ROLE` | `xmascount-admin` | admin realm role |
| `XMAS_SESSION_TTL` | `12h` | session lifetime |
| `XMAS_TRUSTED_PROXIES` | — | reverse-proxy IPs/CIDRs allowed to set `X-Forwarded-For` |

## Commands

```bash
make help                 # lists all targets
make dev                  # Go + Vite
make dev-oidc             # Go + Vite + Keycloak
make server               # Go server only
make web-dev              # Vite only
make build                # front end + embedded binary
make build-for-linux      # Linux amd64 (LINUX_ARCH=arm64 supported)
make build-for-linux-all  # Linux amd64 + arm64
make version              # version the next build would inject
make test                 # vet + Go tests + front tests + typecheck
make lint                 # golangci-lint
make keycloak-up          # development Keycloak
make docker-up            # full stack
make db-reset             # deletes the development database
```

## Structure

```text
cmd/server/            Go entry point
internal/config/       configuration
internal/auth/         Keycloak BFF, sessions, CSRF
internal/domain/       models and summary calculation
internal/store/        SQLite and migrations
internal/httpapi/      Gin API
web/                   Vue front end + embed.go
deploy/keycloak/       development realm
doc/specification.md   full specification
DECISIONS.md           architecture decision log
```

## Tests

```bash
make test
```

- Domain: shares, balances, zero sum, settlements, reimbursements, validation.
- Store: migrations, members, sessions, expenses, gift ideas, reimbursements, meals, Keycloak linking.
- HTTP: version, members, gifts, extra expenses, gift ideas, reimbursements, summary, meals, validation and permissions.
- Front end: Vitest on money helpers, splitting, sorting, member search and list filtering, `vue-tsc`, Vite build.
- CI: `.github/workflows/ci.yml` runs Go and Web on every push/PR.

## SQLite and backups

The database is a SQLite file (`XMAS_DB`, by default
`data/xmascount.db`). It is created automatically and migrated on startup.
To back it up: stop the application then copy the file, or use
`sqlite3 data/xmascount.db ".backup 'backup.db'"`. With Docker, the volume
`xmascount-data` contains `/data`.

## Security

- Server-side HttpOnly sessions, no token in the browser.
- PKCE S256 with Keycloak, confidential client.
- `Origin` check on writes; rate limiting on the `/auth/*` endpoints.
- Security headers: CSP, `X-Content-Type-Options`, `X-Frame-Options`,
  `Referrer-Policy`, `Permissions-Policy`, and HSTS when `XMAS_BASE_URL`
  is HTTPS.
- `X-Forwarded-For` is trusted only from `XMAS_TRUSTED_PROXIES`; empty by
  default.
- No secret in the repository; `.env` is ignored. The development Keycloak
  secret is rejected when `XMAS_BASE_URL` is not a loopback URL.
- `XMAS_AUTH_MODE=none` is strictly a development mode.
- Development Keycloak credentials (`alice`/`bob`, client secret)
  must never be reused in production.
- GitHub security automation: Dependabot, CodeQL, secret scanning with push
  protection, dependency review, Scorecard, pinned actions and build
  provenance attestations on releases.
- Disclosure policy: [`SECURITY.md`](SECURITY.md).

## Contributing

Contributions are welcome: see [`CONTRIBUTING.md`](CONTRIBUTING.md) and
the [code of conduct](CODE_OF_CONDUCT.md). For a security vulnerability,
use the private report described in [`SECURITY.md`](SECURITY.md).

## License

Distributed under the [MIT](LICENSE) license. © 2026 Wolfx56.

The embedded fonts (Inter, Cormorant Garamond) are licensed under SIL OFL 1.1;
see [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
