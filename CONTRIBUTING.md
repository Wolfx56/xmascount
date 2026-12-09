# Contributing to Xmascount

Thank you for your interest! This project is personal, but contributions
(bug reports, fixes, documentation) are welcome. By participating, you agree
to the [code of conduct](CODE_OF_CONDUCT.md).

## Prerequisites

- Go 1.26+
- Node 24 (or 22.12+) and pnpm 10+
- Docker, only for the Keycloak flow

## Setup

```bash
make env      # creates .env from .env.example
make deps     # Go + front-end dependencies
make dev      # Go :8080 + Vite :5173, without Keycloak
```

To test real authentication:

```bash
make keycloak-up
make dev-oidc
```

The `alice`/`bob` accounts and the Keycloak client secret are reserved for
local development.

## Tests

```bash
make test     # go vet + Go tests + Vitest + vue-tsc
make lint     # golangci-lint
make build    # binary with the embedded front end
```

`make test` must pass before any pull request. CI runs the same checks,
plus `make lint`.

## Conventions

- **Amounts**: integer cents (`int64`), never `float`. Conversion to euros
  happens only at display time.
- **Splitting**: preserve `Σ shares = amount` and `Σ balances = 0`; add a
  test for every new financial case.
- **Database**: SQLite only, no ORM. Every migration is additive
  (`000N_*.sql`); never modify an already applied migration.
- **Go**: `gofmt`, `go vet`, sentinel store errors, multi-table writes in a
  transaction.
- **Front end**: `<script setup lang="ts">`, strict TypeScript, mobile-first,
  accessibility (labels, visible focus, AA contrast).
- **Languages**: interface labels in French; code, comments, documentation and
  tooling in English.
- **Documentation**: update `README.md`, `doc/specification.md` and
  `DECISIONS.md` when behavior changes.
- **Personal data**: no real name, amount, database export or screenshot in
  tests, documentation or issues.

## Pull requests

1. One PR per topic, with a clear title.
2. Describe the problem, the solution and the tests added.
3. Tick the checklist in the PR template.
4. Commits follow the `type: description` style (`feat:`, `fix:`,
   `docs:`, `test:`, `ci:`, `chore:`).

For security vulnerabilities, do not open a public PR: see
[`SECURITY.md`](SECURITY.md).
