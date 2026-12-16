# AGENTS.md

Guide for AI agents working in this repository.

## Project status

Xmascount is a family app for managing Christmas gifts and meals. Batches
M0–M9 are in place: Gin server, embedded Vue front end, SQLite, Keycloak BFF
authentication, CRUD for Family, Gifts, Gift ideas, Extra expenses, Summary
and Meals. Amounts are in cents, splitting is computed server-side and
verified by Go and Vitest tests.

The next work items are the evolutions in §16 of the spec (multi-year,
export, notifications), not missing v1 features.

**Source of truth: [`doc/specification.md`](doc/specification.md).** Read the
relevant sections before any implementation. Any deviation must be recorded in
[`DECISIONS.md`](DECISIONS.md).

## Hard rules

- **Single-year scope**: no `year`/`season` column in v1. Multi-year support is
  a documented evolution, not an initiative.
- **Currency**: everything is in **integer cents**. Never `float`, never
  monetary division in the front end. Only display converts to euros.
- **Invariants**: `Σ shares = amount_cents` and `Σ balances = 0`. Any new
  financial feature must preserve them and be tested.
- **SQLite only**, via `modernc.org/sqlite`, no ORM, no PostgreSQL. A single
  application instance; WAL + `busy_timeout`.
- **Additive migrations**: never modify an already applied migration. Add
  `0009_*.sql` (migrations 0001–0008 exist).
- **Gift hiding**: blocklist `expense_hidden_members` and recipients in
  `expense_recipients`, only for `kind='gift'`. Recipients are hidden
  automatically unless they are payer or participant (buying for oneself is
  allowed). The editor choosing themselves as recipient must also be involved
  so as not to hide the gift from themselves. An explicitly hidden member
  cannot be payer or participant; no admin bypass. Balances, totals and
  settlements in the summary remain global; only the visible detail is
  filtered.
- **Shared accounts**: an expense can have one or two payers. Two payers each
  advance exactly half, with the odd cent going to the smallest identifier;
  the domain keeps contributions in cents and verifies that
  `Σ paid contributions = amount_cents`.
- **Deleted gift status**: do not reintroduce `idea/bought/wrapped` or the
  `status` column (migration 0003).
- **Auth**: server-side HttpOnly session (BFF). No OIDC token in the browser.
  Every write goes through the CSRF `Origin` check.
- **Permissions**: any authenticated member manages shared content; only an
  admin manages the Family. Always keep at least one active admin.
- **No committed secrets**: environment variables only. The development realm
  credentials are explicitly non-production.
- **No `Co-authored-by` trailers**: never add a `Co-authored-by` line to a
  commit message, especially not `opencode
  <opencode@users.noreply.github.com>`. GitHub links that address to an
  unrelated account and displays it as a co-author. Commits carry only the
  user's configured Git identity.
- **Language boundary**: UI copy (including API error messages rendered by
  the front end) is French; documentation, code, comments and tooling are
  English. Do not translate user-facing messages.
- **Do not break the build**: `make test` must pass before a task is
  considered done.

## Stack

- Go 1.26, Gin 1.12, `modernc.org/sqlite`, `coreos/go-oidc/v3`,
  `golang.org/x/oauth2`.
- Vue 3.5, Vite 8, strict TypeScript, Pinia, vue-router, Tailwind CSS 4,
  shadcn-vue (`vega` style, Reka UI base), `@lucide/vue`, `vue-sonner`, Vitest.
- Static front end embedded in the binary via `//go:embed all:dist`.
- Keycloak: realm `XMASCOUNT`, confidential client `xmascount-web`.

## Commands

```bash
make dev                  # Go (:8080) + Vite (:5173), auth none
make dev-oidc             # same, with Keycloak
make server               # Go server only
make web-dev              # Vite only
make run                  # full build + embedded binary (:8080)
make build                # front end + bin/xmascount
make build-for-linux      # Linux (LINUX_ARCH=amd64 by default)
make build-for-linux-all  # Linux amd64 + arm64
make version              # version the next build would inject
make test                 # go vet + Go tests + front tests + vue-tsc
make test-go
make test-web
make lint                 # golangci-lint
make keycloak-up          # development Keycloak (:8081)
make docker-up            # full stack (full profile)
make db-reset             # deletes the development database (confirmation)
```

Environment loading: Make targets source `.env` (created from
`.env.example`). The binary does not read `.env` itself.

## Architecture

```text
cmd/server/         main, flags, startup/shutdown
internal/config/    env -> typed Config, validation
internal/auth/      OIDC discovery, PKCE, sessions, CSRF, middleware
internal/domain/    models + splitting + ComputeRecap (pure, tested)
internal/store/     SQLite, migrations, member/session/expense/meal queries
internal/httpapi/   Gin, handlers, DTOs, validation, errors
  expenses.go       gifts + extra expenses
  recap.go          balances and settlements
  meals.go          days, meals and dishes
internal/version/   injected version
web/                Vue front end + embed.go + handler.go
  src/components/expenses/  expense form and card
  src/components/meals/     day/meal/dish form
deploy/keycloak/    development realm
.github/workflows/  Go + Web CI
```

Request flow: Gin → middlewares (logs, security, CSRF) → auth
(cookie/session) → handler → store → SQLite. The front end calls `/api/v1/*`
with `credentials: same-origin`.

## Go conventions

- `gofmt` required. `go vet ./...` before any commit.
- No ORM: `database/sql`, parameterized queries.
- Multi-table writes go through a transaction.
- Services and the domain remain testable without HTTP; handlers do not
  contain complex business logic.
- Sentinel store errors (`ErrNotFound`, `ErrEmailExists`, `ErrLastAdmin`,
  `ErrInactive`, `ErrInvalidShares`) and centralized mapping in
  `internal/httpapi/errors.go`.
- JSON DTOs: `camelCase`, amounts suffixed `Cents`, ISO 8601 dates.
- Any member read returns the full list (active + archived) so names of old
  expenses can be resolved; forms filter on `active`.
- Gift/extra-expense `PATCH` requests replace all editable fields and shares;
  the server recalculates or validates the split then checks
  `Σ shares = amount`.
- Meal reordering uses the `/:id/move` endpoints with
  `{direction:"up"|"down"}`; do not expose raw positions to the front end.
- Structured logs with `slog`, never secrets or tokens.

## Front-end conventions

- `<script setup lang="ts">`, Composition API, strict TypeScript.
- shadcn-vue components in `src/components/ui/` are generated: do not modify
  them without reason. The theme goes through the CSS variables in
  `src/style.css`.
- Business components live in `src/views/` and
  `src/components/{layout,common,expenses,meals}/`.
- Money helpers (`parseEuroToCents`, `splitEqually`) live in
  `src/lib/money.ts` and must stay aligned with `internal/domain/expense.go`.
  Any change to the remainder rule must update both tests.
- Typed API client in `src/lib/api.ts`; shared types in `src/lib/types.ts`.
- Any new front route must be added to `src/router.ts` and to the navigation
  in `AppShell.vue` if it is visible.
- UI labels in **French**; code, comments, documentation and tooling in
  English.
- Accessibility: labels, visible focus, keyboard navigation, AA contrast.
- Gold must not be used as the regular text color on a cream background.

### Mobile-first

The app is used on phones in the kitchen and while shopping: mobile is a
first-class target, not a degraded desktop view. Design and validate at
**375 px** first, then 360 px and 390 px, before desktop and dark mode.

- **No horizontal page scroll**: at 375 px, every tab must satisfy
  `document.documentElement.scrollWidth <= window.innerWidth`.
- **Tables**: data tables are desktop-only. Every table needs a stacked
  card/list equivalent below `md` (`hidden md:block` for the table,
  `md:hidden` for the cards) showing the useful fields (title, date, amount,
  payer, shares) without truncating key numbers.
- **Touch targets**: interactive controls (buttons, selects, comboboxes,
  checkboxes, color swatches) must be at least 44×44 px on mobile/coarse
  pointers. Checkboxes keep their visual size with an enlarged hit area.
  Icon-only buttons always carry an `aria-label`; no action may be available
  only on hover.
- **Actions**: at most 2–3 inline icon actions on a mobile row; secondary
  actions (reorder, edit, delete) go into an overflow menu (`…`) on mobile and
  stay as icons on desktop.
- **Dialogs and forms**: dialogs open as bottom sheets / full-height scrollable
  panels on mobile (`max-h-[92dvh]`, internal scroll, safe-area bottom
  padding). The submit action must stay reachable with the virtual keyboard.
  Inputs use at least 16 px font size on mobile to avoid iOS zoom, with the
  right `type`, `inputmode` and `autocomplete`.
- **Navigation and layout**: mobile uses the fixed bottom navigation with
  `env(safe-area-inset-bottom)`; toolbars/search/filters stack full width on
  mobile; stat cards use a compact 2-column grid; long names and notes wrap
  instead of overflowing. Never rely on `100vh` alone: use `100dvh`.
- **Validation**: after a front change, check every affected view at 375 px in
  light and dark mode (empty, loading, error and filled states), open each
  dialog, and verify no horizontal overflow and no overlapped fixed bars.
- `src/components/ui/` primitives may be adjusted for responsive behaviour
  (e.g. `DialogContent` bottom sheet); record the reason in `DECISIONS.md`.

## Auth and security

- The browser only receives an `xmascount_session` cookie.
- `GET /api/v1/me` returns the member and `isAdmin`.
- The middleware reloads the member on every request: a promotion or
  archiving takes effect immediately.
- Admin routes use `requireAdmin()`; never trust the front end.
- In `none` mode, an admin "Dev" member is created automatically. This is a
  development-only mode.

## Definition of done

1. `make test` passes (vet, Go tests, front tests, `vue-tsc`).
2. `make build` produces `bin/xmascount` and the binary serves the front end.
3. New business cases are covered by tests (domain and/or store and/or HTTP).
4. `doc/specification.md` and `README.md` are up to date if behavior changes.
5. No secret, no committed `web/dist`, no committed `.db` database.
6. The manual `make dev` flow works (or `make dev-oidc` if auth is involved).
7. Mobile check done at 375 px (see “Mobile-first”): no horizontal scroll,
   touch targets usable, dialogs scroll with the keyboard, dark mode checked.

## Adding a feature — checklist

1. Update the spec (tab section, API, business rules).
2. If the schema changes: new migration `000N_*.sql`, never modify the old
   one.
3. Add models/business rules in `internal/domain` + tests.
4. Add queries in `internal/store` + tests.
5. Add handlers in `internal/httpapi` + tests, with validation and
   permissions.
6. Add types and methods in `web/src/lib/api.ts`.
7. Build the view and components; update the router/nav.
8. Check the mobile layout at 375 px (cards instead of tables, 44 px touch
   targets, dialogs with keyboard, no horizontal overflow), dark mode and
   empty/error/loading states.
9. Update README/spec and run `make test` + `make build`.

## Known limits

- Single-year: one Christmas, no history.
- Single instance: SQLite and a single process.
- Meals carry an optional dish price included in the recap; other purchases
  go to extra expenses.
- The settlement heuristic is simple, not mathematically minimal.
- Development Keycloak credentials (`alice`/`bob`, client secret) must never
  be reused in production.
