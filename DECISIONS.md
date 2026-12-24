# Architecture Decisions

Log of structural choices. The functional specification remains
[`doc/specification.md`](doc/specification.md).

## D1 — A single `expenses` table for gifts and extra expenses

**Context**: gifts and extra expenses share amount, payer, participants and
shares. Two tables would duplicate the splitting engine and merge two sources
in the summary.

**Decision**: `expenses.kind ∈ {gift, extra}`. Gift-specific fields
(`recipient_member_id`, `recipient_name`, `url`) are nullable.

**Consequence**: trivial aggregates and summary; tabs filter by `kind`.

## D2 — Amounts in integer cents

**Decision**: `INTEGER` storage, `int64` calculations. No `float`. Conversion
to euros happens only at display time.

**Consequence**: no rounding errors; the remainder of equal division is
distributed one cent at a time, deterministically.

## D3 — Single-year in v1

**Context**: one Christmas per year, but multi-year support adds joins and
selection screens.

**Decision**: no `year`/`season` in v1. Documented evolution: a `seasons`
table, `season_id` on expenses and meal days, migration of existing data.

## D4 — SQLite with `modernc.org/sqlite`

**Decision**: SQLite, pure Go driver, `CGO_ENABLED=0`, static binary. WAL,
foreign keys, `busy_timeout`. A single open connection, a single application
instance.

**Why not PostgreSQL**: one family, one server, zero external dependency.
Volume and concurrency are trivial.

**Limitation**: no replication or horizontal scaling.

## D5 — BFF authentication with server-side sessions

**Decision**: the server runs the authorization code + PKCE flow against
Keycloak and sets an opaque HttpOnly cookie. OIDC tokens stay server-side,
sessions live in SQLite.

**Why**: avoids exposing tokens to JavaScript, allows immediate revocation
and simplifies the front end. Logout calls the Keycloak end-session endpoint.

## D6 — `XMASCOUNT` realm, `xmascount-web` client

**Decision**: uppercase realm `XMASCOUNT`, confidential client
`xmascount-web`, realm role `xmascount-admin`. The development realm is
imported by `compose.yaml`.

**Dev**: credentials `alice`/`alice` and `bob`/`bob`, secret
`dev-xmascount-secret`, redirects on `:8080` and `:5173`. Non-production.

## D7 — shadcn-vue, `vega` style, Reka UI base

**Decision**: shadcn-vue components generated in `src/components/ui/`,
Tailwind CSS 4, theme via CSS variables. The visual style is customized with
Christmas colors, not replaced component by component.

**Consequence**: UI components stay standard and easy to regenerate; the theme
lives in `web/src/style.css`.

## D8 — No ORM

**Decision**: `database/sql`, parameterized queries, embedded SQL migrations.
Business calculations live in `internal/domain` and are tested without a
database.

## D9 — Shared content permissions

**Decision**: any authenticated member can create, edit and delete gifts,
extra expenses and meals. Only an admin manages the Family.

**Why**: family trust, minimal friction. A future evolution may restrict
deletion to the creator or admins if needed.

## D10 — Meals carry no amounts

**Decision**: the Meals tab only manages organization (day, meal, dish,
member, done). Purchases go to Extra expenses.

**Why**: avoid two financial sources of truth. An "add to expenses" link may
be added later.

## D11 — Settlement by greedy heuristic

**Decision**: match the largest debtor with the largest creditor until
exhausted, with tie-breaking by identifier. At most `n-1` transfers.

**Why**: deterministic, explainable, sufficient for a family. It is not
necessarily the absolute minimum number of transfers.

**Readability**: the summary displays each balance formula
(`paid − assigned share = net balance`) and numbers transfers in the order
the algorithm produces them. This presentation explains results without
duplicating or changing the financial calculation.

## D12 — `full` Compose profile and `host.docker.internal`

**Decision**: the Compose `full` profile runs the application in a container
and uses `host.docker.internal:8081` to reach Keycloak.

**Limitation**: on Linux, the host browser must resolve this name or a public
name must be used. The recommended development path remains
`make keycloak-up` + `make dev-oidc` (application on the host).

## D13 — Equal split rule and rounding

**Decision**: equal splitting computes a base in cents and distributes the
remainder (0 to n−1 cents) one cent per participant, in order: payer first if
participating, then ascending identifier. The same rule is implemented in
`internal/domain/expense.go` and `web/src/lib/money.ts`, with Go and Vitest
tests.

**Consequence**: the total is always exact; the front-end preview matches the
server calculation.

## D14 — Reading all members

**Decision**: `GET /api/v1/members` returns all members, active and archived,
to any authenticated user. Mutations remain admin-only.

**Why**: an old expense may reference an archived member; without this read,
their name and color would be unfindable in lists and the summary. Forms
filter active members.

## D15 — Full PATCH and `move` endpoints

**Decision**: gift/extra-expense `PATCH` requests replace all editable fields
and shares. Dishes are also fully replaced (`title`, `memberId`, `note`,
`done`), which makes the "done" toggle unambiguous. Reordering uses
`/:id/move` endpoints with a direction, not raw positions sent by the front
end.

**Why**: simple contracts, no ambiguous partial patch, atomic reordering in
SQLite.

## D16 — Front-end tests and CI

**Decision**: Vitest covers money helpers and splitting; `make test` runs the
front-end tests then `vue-tsc`. GitHub Actions runs Go (vet, tests, lint) and
Web (tests, typecheck, build) on `main` and on PRs.

**Why**: front/back parity on cents is critical and easy to break; CI makes
regressions visible before deployment.

## D17 — Gift hiding

**Decision**: a gift can be hidden from some members through the
`expense_hidden_members` table (blocklist). The gift and its price disappear
from the Gifts tab and from the summary detail for those members. Balances,
totals and settlements remain global and exact.

**Rules**: an explicitly hidden member cannot be a payer or participant, and
the editing user cannot add themselves to the explicit hidden list. The
recipient is automatically hidden if they are not a payer or participant; an
involved recipient sees the gift, including when buying it for themselves.
The editor can choose themselves as recipient only if they are involved in
the financing. No admin bypass. `GET /gifts` filters by viewer,
`PATCH`/`DELETE` return `404` if the gift is hidden, and the summary exposes
`hasHiddenGifts`.

**Accepted consequence**: the hidden person sees global balances that include
the gift, without its title or individual price. This rule protects financial
accuracy rather than computing a different ledger per member.

## D18 — Removal of gift status

**Decision**: the `idea/bought/wrapped` states are removed from the domain,
API, front end and database. Migration `0003_drop_gift_status.sql` runs
`ALTER TABLE expenses DROP COLUMN status`.

**Why**: status tracking is not needed; a gift is simply a shared expense.
The loss of old status values is accepted.

## D19 — Gift ideas in a dedicated table

**Context**: ideas gathered throughout the year have no price, payer or
shares. Storing them in `expenses` would require zero amounts and bring them
into the summary.

**Decision**: separate `gift_ideas` table (`0004_gift_ideas.sql`), with no
financial field. An idea can target a member (`recipient_member_id`) or a
free-text recipient (`recipient_name`). Visibility is computed directly: an
idea is hidden from its member recipient, with no hiding table and no admin
bypass. `GET /gift-ideas` filters; `PATCH`/`DELETE` return `404` for the
recipient.

**Transformation**: the "Create the gift" button pre-fills the existing
expense form (title, link, recipient); after the gift is created successfully,
the front end deletes the idea. The server does not link the two objects: a
deleted idea cannot be restored and no amount is invented.

**Consequence**: ideas never modify shares or balances. The `expenses` table
remains the only financial source.

## D20 — Member sorting and search on the front end

**Decision**: member lists are sorted on the front end with
`Intl.Collator('fr', { sensitivity: 'base' })` and searched after NFD
normalization (accents and case ignored). The pickers for payer, recipient,
participants, hidden people and dish owner use a searchable combobox.

**Why**: SQLite's `COLLATE NOCASE` does not remove accents; the server sort
remains `active DESC, name NOCASE` for stability, and the front end applies
the expected French order ("Élodie" with the Es). Search must accept
"elodie" for "Élodie".

**Gifts**: the list is sorted by default by recipient (French order, no
recipient last), with a "By payer" toggle. Sorting is purely display and does
not change the API order.

**Lists**: Gifts and Ideas have a search field that filters the already
loaded list by title, notes, link, recipient and, depending on the tab, payer
or author. An optional selector restricts search to "All" (default), "Title",
"Recipient", then "Payer" or "Author". Filtering reuses `matchesQuery` and
`normalizeText`; no extra server round-trip.

## D21 — Shared payers and multiple recipients

**Decision**: an expense can be advanced by one payer or by two payers. Two
payers automatically split the amount 50/50; if the total in cents is odd, the
remaining cent goes to the member with the smallest identifier. Stored
contributions remain in cents and their sum equals the amount exactly.

**Recipients**: a gift can target several members or a single free-text name.
Each member recipient who is not financially involved is automatically
hidden. A recipient can also pay or participate, notably to buy a gift for
themselves; they then see the gift. The editor choosing themselves as
recipient must be involved so as not to create a gift that would be
immediately hidden from them. Migration 0005 adds the `expense_payers` and
`expense_recipients` relations without modifying previous migrations; it
carries over already recorded payers and recipients.

## D22 — The application version comes from the Git tag

**Context**: the binary already carried a version injected with `-ldflags`,
but it was only visible in the logs and the `--version` flag. The Docker build
did not inject it, and the Vue front end is compiled before the Go binary, so
it cannot know the version at build time.

**Decision**: the Git tag (`vMAJOR.MINOR.PATCH`) is the single source. The
Makefile derives it with `git describe --tags --always --dirty`, the Docker
build receives it as a `VERSION` build argument, and `web/package.json`'s
version is not used. The server exposes it on the public
`GET /api/v1/version` endpoint; the front end fetches it once and displays it
in the footer, silently ignoring a failure. The release workflow only runs on
`v*` tags, rebuilds the Linux binaries with `VERSION=${GITHUB_REF_NAME}` and
fails unless `xmascount --version` equals the tag.

**Consequence**: the displayed version always matches the published tag for
releases; development builds show a hash, `dev` or a `-dirty` suffix. No build
metadata (commit, date) is exposed beyond the version string, and the endpoint
requires no session.

The release workflow executes `xmascount --version` only for `linux/amd64`,
the runner architecture. The `linux/arm64` binary never runs there: the job
checks its ELF architecture (`file` reports `ARM aarch64`) and that the tag
string was compiled into it, which avoids an `Exec format error`.

## D23 — Several recipients for a gift idea

**Context**: an idea such as a board game or a shared experience can be meant
for several members. The original model stored a single `recipient_member_id`,
so the front end could only offer a single-recipient picker.

**Decision**: migration `0006_gift_idea_recipients.sql` adds the
`gift_idea_recipients` relation, mirroring `expense_recipients`, and backfills
it from the legacy column. The first recipient is still duplicated into
`recipient_member_id` for compatibility; `recipientMemberIds` is the source of
truth. An idea is hidden from **every** member recipient, with no hiding table
and no administrator bypass. The free-text recipient remains a single name:
it designates no account and needs no per-person visibility rule.

**Consequence**: the idea form uses the same multi-select checklist as gift
recipients, and converting an idea into a gift pre-fills all its recipients.
Ideas still never touch shares or balances.

## D24 — Recorded reimbursements are deducted from balances

**Context**: the summary proposes settlements, but nothing tracked whether a
family member had actually paid them back. A purely visual checklist would not
survive a refresh, would not be shared, and would become wrong as soon as an
expense changed the balances.

**Decision**: migration `0007_reimbursements.sql` adds a `reimbursements`
table (`from_member_id`, `to_member_id`, `amount_cents`, `created_by_member_id`,
`created_at`). `ComputeRecap` receives the recorded reimbursements and applies
them to each member's position:

```
balance = paid − owed + reimbursements sent − reimbursements received
```

The compute remains pure and still guarantees `Σ balances = 0`. The API creates
and deletes reimbursements; `GET /recap` returns the history and the
per-balance `reimbursedSentCents` / `reimbursedReceivedCents`.

**Why deduct from balances**: a reimbursement is real money that moved. After a
payment, the remaining suggested steps must be recomputed from what is still
owed, otherwise the list contradicts reality and later expenses would be
applied on top of a debt already paid.

**Guard**: `POST /reimbursements` refuses an amount that exceeds the sender's
remaining debt or the receiver's remaining credit (`409`). This blocks double
submissions and stale suggestions after a concurrent change, without needing
optimistic locking on a single-instance SQLite app.

**Consequence**: displayed balances are residual balances, not the theoretical
`paid − owed`. Cancelling a reimbursement restores the previous state. When
multi-year support arrives, the table will need a `season_id` like expenses;
for now reimbursements belong to the single current Christmas.

## D25 — Payments can be recorded manually, partially and with a date

**Context**: D24 only let a member mark a *proposed* settlement as done, at its
exact amount. In practice the family pays a different amount, or pays a
creditor that the greedy proposal did not put first, and wants to record what
really happened. The feedback that triggered this decision: a member paid one
creditor but still owed another, and the app could not express that.

**Decision**: keep `POST /api/v1/reimbursements` as the single write endpoint,
and add two optional fields:

- `paidOn` (`AAAA-MM-JJ`, default today) so past payments keep their real date;
- `note` (max 500 characters) for the transfer method or any useful detail.

Migration `0008_reimbursement_details.sql` adds `paid_on` and `note` to
`reimbursements` and backfills `paid_on` from the date of `created_at`.
`ListReimbursements` orders by `paid_on`, then `id`. The front end adds an
"Enregistrer un paiement" dialog and an "Autre montant" action on each proposed
step; both send the same payload.

**Why keep the guard**: `CanReimburse` still requires the payer to owe the
amount and the receiver to be credited with it. A manual payment is a payment
of an existing debt, not a new loan: allowing arbitrary directions would turn
balances into a full ledger and make the summary impossible to explain. Paying
a member who is not a creditor is therefore out of scope.

**Why no two-sided confirmation**: a recorded payment is a fact, shared by the
family. A debtor/creditor confirmation workflow would add states and
notifications for a six-person app; a wrong entry is cancelled with the existing
`DELETE`, which restores the previous balances.

**Consequence**: the history is chronological by real payment date, not by
entry order. The `created_at` timestamp remains the audit trail. Future dates
are accepted for now to avoid timezone rejections around midnight; the UI
defaults to today.

## D26 — Priced meal items feed the recap without joining `expenses`

**Context**: a dish in the meal planning can be bought by the member who is
assigned to it. The family wants those purchases in the global accounts and a
dedicated card on the recap page, while keeping gifts and extra expenses as
they are.

**Decision**: add an optional `amount_cents` to `meal_items` (migration
`0009_meal_item_prices.sql`) and a `meal_item_shares` table
(`meal_item_id`, `member_id`, `share_cents`) mirroring `expense_shares`. The
assigned member is the payer; participants and the equal/custom split reuse
the existing domain rules, including the remainder distribution and the
`Σ shares = amount_cents` invariant. Free dishes stay unassigned and have no
shares.

`ComputeRecap` receives synthetic `KindMeal` entries produced from priced
dishes (`MealItemExpenses`), so balances, greedy settlements and the
`CanReimburse` guard include meals without any database change to `expenses`.
`GET /recap` exposes a `meals` list plus `mealsCents` / `mealCount` totals,
and the front end renders a dedicated Meals card.

**Why not a new `expenses.kind`**: SQLite cannot widen the `CHECK (kind IN
('gift','extra'))` constraint without rebuilding `expenses` and its child
foreign keys. Meal purchases are edited together with the dish and deleted by
cascade; a dedicated share table keeps the transactional updates simple.

**Consequence**: editing or removing a priced dish immediately recalculates
balances and proposals, while recorded reimbursements stay unchanged like for
ordinary expenses. Meals are outside the gift-budget visibility rules: no
dish is hidden from a member.

## D27 — Mobile-first application shell and responsive primitives

**Context**: the family uses the app on phones while shopping and in the
kitchen. The desktop-first layout (horizontal nav, wide data tables, 24–32 px
icon buttons, centered `vh` modals) was not practical at 375 px.

**Decision**:

- use a fixed bottom navigation on mobile with `env(safe-area-inset-bottom)`
  and keep the desktop header navigation from `md`;
- treat data tables (`Famille`, recap expenses and meals) as desktop-only and
  render stacked cards below `md`;
- move secondary row actions into an overflow menu on mobile and keep inline
  icons on desktop;
- open dialogs as bottom sheets on mobile (`max-h-[92dvh]`, internal scroll,
  safe-area padding) and keep the desktop centered dialog from `sm`;
- enforce 44 px minimum touch targets on mobile/coarse pointers in
  `style.css`, enlarging checkbox hit areas without changing their visual
  size, and keep 16 px inputs to prevent iOS zoom.

`web/src/components/ui/` primitives (`DialogContent`, `AlertDialogContent`,
select/combobox items) were adjusted for this behaviour; the changes are
responsive-only and documented here.

**Consequence**: `AGENTS.md` now requires designing and validating at 375 px
first, with a mobile checklist in the definition of done.

## D28 — Install pnpm with npm in the Docker image (no Corepack on Node 26)

**Context**: the web build image moved to `node:26-alpine`. Corepack is no
longer bundled with Node since Node 25, so `RUN corepack enable` in the
`Dockerfile` fails even though the CI stayed green on Node 24 and does not
build the image.

**Decision**: install the pinned package manager directly with
`RUN npm install -g pnpm@10.33.0` in the `Dockerfile`. The version matches
`packageManager` in `web/package.json` and the CI setup. The CI and release
workflows also use Node 26 so the front end is tested on the same Node major
as the container image.

**Why not keep Corepack**: Corepack is deprecated and absent from Node 26
images; installing it back would add another global tool for no benefit when
the project already pins pnpm explicitly.

**Consequence**: rebuilding the Docker image requires the npm registry for the
pnpm package, like it already does for the web dependencies.
