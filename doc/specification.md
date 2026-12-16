# Specification — Xmascount

> Project source of truth. Any deviation must be documented in
> `DECISIONS.md`. Last updated: December 2026.

## 1. Context and goal

Xmascount is a self-hosted family web app that replaces a spreadsheet or a
general-purpose expense-sharing app for organizing a Christmas:

- list **gifts**, their price, payer, recipient and the people participating
  in the financing;
- record **extra expenses** (decoration, transport, drinks…);
- compute a reliable **summary**: who paid what, who owes how much and whom to
  reimburse;
- plan **meals**: who prepares what, per day and per meal;
- manage the **family members**.

The app is designed for a single family, on a single instance, at the scale of
a few dozen people and a few hundred expenses per Christmas.

## 2. Goals and non-goals

### Goals

- Fast input on mobile while shopping or in the kitchen.
- Exact monetary calculations, with no rounding errors.
- French interface, in Christmas colors (red, gold, fir green).
- Authentication delegated to Keycloak, with no token exposed to the browser.
- Simple deployment: one Go binary, one SQLite file, one Docker image.
- Private data, no third-party service, no telemetry.

### v1 non-goals

- Multi-year / history of several Christmases (see §16).
- Multi-currency accounting: everything is in euros.
- Managing several families or multi-tenancy.
- Native mobile app.
- Push or email notifications.
- Accounting import/export.

## 3. Roles and permissions

| Role | Assignment | Rights |
|---|---|---|
| `member` | member linked to a Keycloak account | read all shared content, create/edit/delete gifts, extra expenses and meals |
| `admin` | application role or realm role `xmascount-admin` | everything above + member CRUD, promotion/demotion, archiving |

- The **first member created** automatically becomes administrator.
- A Keycloak `xmascount-admin` role **promotes** a member, but never
  automatically demotes them (this avoids a lockout caused by a bad realm
  configuration).
- An administrator can change a member's role in the Family tab.
- There must always remain **at least one active administrator**.
- An archived member can no longer log in. Their financial history remains
  preserved and visible in the summary.

## 4. Vocabulary

- **Member**: person in the family, with a name, a color and an optional
  Keycloak account.
- **Expense**: financial movement of type `gift` or `extra` (extra expense). It
  has an amount, a payer and shares per participant.
- **Payer**: member who advanced the money.
- **Share**: amount owed by a participant for an expense.
- **Balance**: `paid − owed`. Positive = creditor, negative = debtor.
- **Settlement**: proposed transfer between a debtor and a creditor.

## 5. Business rules

### 5.1 Amounts

- All amounts are stored and computed in **integer cents**
  (`INTEGER` in SQLite, `int64` in Go). No `float` in the domain.
- The API exposes `amountCents`, `shareCents`, `paidCents`, `owedCents`,
  `balanceCents`.
- Display uses `Intl.NumberFormat('fr-FR', { currency: 'EUR' })`.

### 5.2 Splitting an expense

The client chooses:

- `split.mode = "equal"` with the participant list: the server computes equal
  shares; the remainder of the division is distributed **1 cent per
  participant**, starting with the payer if they participate, then in
  ascending identifier order;
- `split.mode = "custom"` with an explicit share per participant.

Invariant: the sum of shares is **exactly equal** to the expense amount. The
server rejects any other value (`400`).

An expense is advanced by one payer or, for a shared account, by two payers.
In the latter case, the paid amount is automatically split 50/50 between them,
independently of the participants bearing the cost. If the amount contains an
odd cent, it is assigned to the member with the smallest identifier. The sum
of paid contributions remains exactly equal to the expense amount.

### 5.3 Summary

For each member:

```
paid     = Σ contributions advanced by the member
owed     = Σ shares of the expenses and priced meal items they participate in
sent     = Σ reimbursements already paid by the member
received = Σ reimbursements already received by the member
balance  = paid − owed + sent − received
```

A priced meal item is a financial entry outside the gift budget: the member
assigned to the dish advances its optional price (`amount_cents`) and the
participants share it equally or with custom shares, exactly like an expense.
Meal purchases feed the same balances, settlements and recorded reimbursements.
The `Σ shares = amount_cents` invariant applies to every priced dish.

Global invariant: `Σ balances = 0`, including after reimbursements.

Settlements are computed with a greedy heuristic: the largest remaining debtor
pays the largest remaining creditor until exhaustion. It produces at most
`n − 1` transfers, remains deterministic (tie-break by identifier) and is simple
enough to explain to the family. It is not guaranteed to be mathematically
minimal in the absolute sense.

When a proposed settlement is marked as done, the payment is **recorded**
server-side (shared by the family) and deducted from both balances. Displayed
balances are therefore the **remaining** balances; they reach zero once
everything has been reimbursed. A recorded reimbursement can be cancelled,
which restores the previous balances. Adding or deleting an expense afterwards
automatically recomputes the remaining steps while keeping past reimbursements.

A payment can also be recorded **manually**, with another creditor, a partial
amount, the real payment date and an optional note. This covers the common case
where a member pays someone who is not the counterpart of the proposed step, or
pays only part of what they owe. The same consistency rule applies: the payer
must still owe the amount and the beneficiary must still be credited with it.

The summary makes the individual calculation explicit (`paid − assigned share +
reimbursements sent − reimbursements received = remaining balance`) and presents
remaining transfers in greedy step order. Each step matches the debtor with the
most negative balance to the creditor with the most positive balance; the list
advances as soon as one of the two is settled. Completed reimbursements stay
visible, greyed out, as history.

### 5.4 Deletion and archiving

- A member referenced by an expense cannot be deleted: they are **archived**
  (`active = 0`).
- Archiving is reversible.
- It is impossible to archive or demote the last active administrator
  (`409`).
- The last administrator cannot archive themselves.

### 5.5 Single-year

v1 handles **one Christmas at a time**. No `year`/`season` table or column
exists. A future batch will add a `seasons` table and foreign keys, with
migration of existing data to an initial season.

## 6. Features by tab

### 6.1 Gifts `/cadeaux`

- Gift list: title, one or more recipients, price, one or two payers and
  participants.
- Privacy: a gift can be hidden from some members. The gift, its price and its
  detail then disappear for them.
- Every member recipient is automatically hidden from the gift (surprise
  gift). Other members can also be hidden. Payers, participants and the
  editing user always see the gift.
- No administrator bypass: a hidden admin does not see the gift.
- Creation/edit: title, description, link, price, one or two payers, one or
  more member recipients (or a free-text recipient), participants, equal or
  custom split, list of hidden people.
- Live preview of each participant's share before validation.
- Deletion with confirmation.
- Total gifts and average share.
- List sorting by recipient (default, French alphabetical order) or by payer.
- Search in the list by title, notes, link, recipient or payer, insensitive
  to accents and case. An optional selector restricts search to **Tout**
  (All, default), **Titre** (Title), **Destinataire** (Recipient) or
  **Payeur** (Payer).
- Member pickers (payer, recipient, participants, hidden people) are
  searchable by first name.

**Acceptance criteria**

- The displayed sum of shares always equals the price.
- A gift can be offered by a single member (payer not participating).
- Two payers automatically share the amount 50/50; the summary credits each
  with their actual contribution and keeps `Σ balances = 0`.
- In case of an odd cent, the member with the smallest identifier receives
  the remaining cent.
- Several members can be recipients of a gift; each one sees neither the gift
  nor its price, unless they are also payer or participant. It is therefore
  possible to buy a gift for oneself. The editor choosing themselves as
  recipient must also pay or participate, otherwise the gift would be
  immediately hidden from them.
- Old gifts where the recipient was already payer or participant remain
  visible to that person; this behavior also applies to new gifts.
- The recipient can be outside the family (e.g. "Mamie").
- A hidden person sees neither the gift nor its price in the Gifts tab. They
  cannot be payer or participant, so that their balances remain exact.
- A hidden gift does not appear in the summary detail of the affected person,
  but balances and settlements remain global.

### 6.2 Gift ideas `/idees`

- List of ideas gathered throughout the year: required title, link, notes,
  optional recipient (member or free text).
- An idea has no amount, payer or shares: it never enters the summary.
- An idea associated with a member is **invisible to that recipient**, to
  preserve the surprise. No administrator bypass.
- "Create the gift" action: opens the Gifts form pre-filled with the title,
  link and recipient; the saved gift replaces the idea, which is then removed
  from the list.
- Adding, editing and deleting with confirmation.
- Search in the list by title, notes, link, recipient or author, insensitive
  to accents and case. An optional selector restricts search to **Tout**
  (All, default), **Titre** (Title), **Destinataire** (Recipient) or
  **Auteur** (Author).

**Acceptance criteria**

- An idea without a recipient is visible to everyone.
- An idea intended for a member appears neither in their list nor through
  direct access (`PATCH`/`DELETE` return `404`).
- Converting to a gift asks for the price, payer and split; the idea is
  deleted only after the gift has been created successfully.
- Ideas modify neither shares nor balances.

### 6.3 Extra expenses `/frais`

- Same expense engine, with a category: `deco`, `transport`, `drinks`,
  `packaging`, `other`, and a date. As with gifts, one or two members can pay;
  two payers automatically share the amount 50/50.
- List filterable by category, cumulative total.
- Add/edit/delete.

**Acceptance criteria**

- An extra expense appears immediately in the summary.
- The payer and participants are visible in the list.

### 6.4 Summary `/recap`

- Cards per member: formula `total paid − assigned share + reimbursements sent
  − reimbursements received = remaining balance`, then a clear indication of the
  amount still to receive, to pay, or of the balanced account.
- Creditors in green/gold, debtors in red.
- Numbered list of remaining settlements, in greedy order: "Alice owes €12.50
  to Bob", with a concise explanation of the step. The first step is highlighted.
- Each step can be marked "Remboursé": the payment is recorded, deducted from
  the balances and the remaining steps are recalculated. Completed
  reimbursements appear greyed out below, with their date, note and an undo
  action.
- A payment can also be entered manually (payer, beneficiary, amount, date and
  optional note), for example when the money went to another creditor than the
  proposed one. A partial amount leaves the remainder in the proposals.
- Detailed table of all visible expenses (gifts and extra expenses).
- Dedicated **Meals** card listing every priced dish with its day/meal
  context, the member who advanced the price, the amount and the shares, plus
  the meal total. Meal purchases are included in the global totals
  (`expensesCents`, `mealsCents`, `mealCount`) and in the balances even though
  they are not stored in `expenses`.
- If gifts are hidden from the reader, the detail omits them and a note
  explains that balances, totals and settlements remain global.
- Alert if the zero-sum invariant is violated (should not happen).
- Explicit empty state if there is no expense; "Tout est remboursé" once the
  remaining balances are zero.

**Acceptance criteria**

- The sum of displayed balances equals zero, including after reimbursements.
- Marking a settlement deducts it from both members' balances and removes it
  from the proposals.
- A manual or partial payment recalculates balances and remaining steps; the
  rest of the debt stays in the proposals.
- A reimbursement cannot exceed the sender's remaining debt or the receiver's
  remaining credit (`409`); this rejects duplicated or stale suggestions.
- The payment date and note are kept and displayed in the history.
- Cancelling a reimbursement restores the previous balances and proposals.
- Amounts are formatted in French euros.
- An archived member with a non-zero balance remains visible.

### 6.5 Meals `/repas`

Three-level hierarchy:

1. **Day**: label and optional date (e.g. "Mardi 24 décembre").
2. **Meal**: label and optional time (e.g. "Dîner", 20:00).
3. **Dish**: title, optional assigned member, note, "done" checkbox.

- Add/edit/delete at all three levels.
- Reordering with up/down buttons.
- A dish may carry an optional price: the assigned member advances it and the
  participants split it with equal or custom shares (same rules as expenses,
  including remainder distribution and `Σ shares = price`). A zero price is a
  free dish; a price above zero requires an assigned member. The member
  assigned to the dish is the payer.
- Deleting a day deletes its meals, dishes and purchase shares (cascade).
- Purchases are not stored in `expenses`; their shares live in
  `meal_item_shares` and feed the summary and reimbursements.
- Can a dish be assigned to an archived member? No: only active members are
  offered, but an existing dish keeps its assignment and its price.
- No amount at the meal or day level: the price belongs to each dish.

**Acceptance criteria**

- Deleting a day deletes its meals and dishes (cascade).
- Sections are ordered by position, then by date.
- The "done" checkbox is persisted.

### 6.6 Family `/famille` (admin)

- Table: name, email, role, status, Keycloak link, color.
- French alphabetical sort, accent-insensitive, active members first.
- Search by first name or email, insensitive to accents and case.
- Adding, editing, archiving, reactivating.
- Colors from a Christmas palette.
- Optional email, unique, case-insensitive.
- A member invited by email is linked to their Keycloak account on first
  login.

**Acceptance criteria**

- Actions are refused to non-admins (`403`).
- The last admin cannot be removed.
- A member with expenses cannot be permanently deleted.

## 7. Data model

```text
members
  id, keycloak_sub (unique), email (unique, nocase), name, color,
  role (admin|member), active, created_at

sessions
  id_hash (pk), member_id → members, subject, username, name, email,
  created_at, expires_at

expenses
  id, kind (gift|extra), title, amount_cents, payer_id → members (principal),
  spent_on, category, notes,
  recipient_member_id → members (legacy/primary), recipient_name, url,
  created_at, updated_at

expense_payers
  expense_id → expenses (cascade), member_id → members, paid_cents,
  PRIMARY KEY (expense_id, member_id)

expense_shares
  expense_id → expenses (cascade), member_id → members,
  share_cents, PRIMARY KEY (expense_id, member_id)

expense_recipients
  expense_id → expenses (cascade), member_id → members,
  PRIMARY KEY (expense_id, member_id)

expense_hidden_members
  expense_id → expenses (cascade), member_id → members,
  PRIMARY KEY (expense_id, member_id)

gift_ideas
  id, title, url, notes,
  recipient_member_id → members (nullable), recipient_name,
  created_by_member_id → members, created_at, updated_at

gift_idea_recipients
  idea_id → gift_ideas (cascade), member_id → members,
  PRIMARY KEY (idea_id, member_id)

meal_days
  id, date, label, position

meals
  id, day_id → meal_days (cascade), label, time, position

meal_items
  id, meal_id → meals (cascade), title, member_id → members,
  note, amount_cents, done, position

meal_item_shares
  meal_item_id → meal_items (cascade), member_id → members,
  share_cents, PRIMARY KEY (meal_item_id, member_id)
```

### Why a single `expenses` table?

Gifts and extra expenses share exactly the same financial mechanism (amount,
payer contributions, shares). A single table ensures the summary cannot forget
a category and simplifies aggregates. Gift-specific fields (`recipient_*`,
`url`) are nullable for extra expenses.

`expense_payers` records paid contributions in cents. A migration copies the
old `payer_id` for each expense; `payer_id` remains the primary identifier for
compatibility. `expense_recipients` keeps the member recipient(s) and is
initialized from the old `recipient_member_id`.

`expense_hidden_members` is a list of additional hiding rules.
`expense_recipients` automatically hides member recipients who are neither
payers nor participants. A recipient involved in the financing sees the gift,
which notably allows buying it for themselves. The editing user cannot save a
gift that would be hidden from them. These rules only concern gifts. Gift
status (`idea/bought/wrapped`) was removed by migration
`0003_drop_gift_status.sql` and is no longer part of the model.

`gift_ideas` is deliberately separate from `expenses`: an idea has no amount
and must never enter shares or the summary. It becomes an expense only when
converted into a gift. An idea can target several members through
`gift_idea_recipients`; `recipient_member_id` remains the first recipient for
compatibility. The idea is hidden from every member recipient, with no
additional hiding table.

## 8. Persistence — SQLite

- **DBMS**: SQLite 3, single file.
- **Driver**: `modernc.org/sqlite` (pure Go, `CGO_ENABLED=0`, static binary).
- **File**: variable `XMAS_DB`, default `./data/xmascount.db`. The directory
  is created automatically.
- **Pragmas**: `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`,
  `synchronous=NORMAL`.
- **Access**: `database/sql`, prepared statements, no ORM. A single open
  connection (`SetMaxOpenConns(1)`) for this family app; WAL still allows
  concurrent reads.
- **Migrations**: SQL files embedded in `internal/store/migrations/`, applied
  on startup in a transaction, tracked by `schema_migrations`. An applied
  migration must never be modified; a new one is added.
- **Backup**: stop the application then copy the `.db` file (and `-wal` if
  present); or `sqlite3 data/xmascount.db ".backup 'backup.db'"`. The Docker
  volume `xmascount-data` contains the database.
- **Limits**: a single application instance, no replication, no horizontal
  scaling. Suitable for a family, not for a SaaS.

## 9. REST API

Prefix `/api/v1`. JSON only. Authentication through an HttpOnly session.

### Endpoints

| Method | Route | Access | Description |
|---|---|---|---|
| GET | `/healthz` | public | liveness |
| GET | `/api/v1/version` | public | application version (build tag) |
| GET | `/auth/login?redirect=` | public | starts the OIDC flow |
| GET | `/auth/callback` | public | Keycloak return |
| POST | `/auth/logout` | session | destroys the session, returns `{redirect}` |
| GET | `/api/v1/me` | session | current member + `isAdmin` |
| GET | `/api/v1/members` | session | all members (active and archived), to resolve names |
| POST | `/api/v1/members` | admin | creates a member |
| PATCH | `/api/v1/members/:id` | admin | edits name, email, color, role, active |
| DELETE | `/api/v1/members/:id` | admin | archives the member |
| GET | `/api/v1/gifts` | session | list of gifts visible to the reader |
| POST | `/api/v1/gifts` | session | creates a gift |
| PATCH | `/api/v1/gifts/:id` | session | replaces the gift, its shares and its visibility |
| DELETE | `/api/v1/gifts/:id` | session | deletes a gift |
| GET | `/api/v1/gift-ideas` | session | list of ideas visible to the reader |
| POST | `/api/v1/gift-ideas` | session | creates a gift idea |
| PATCH | `/api/v1/gift-ideas/:id` | session | replaces the title, link, notes and recipients |
| DELETE | `/api/v1/gift-ideas/:id` | session | deletes an idea |
| GET | `/api/v1/expenses?category=` | session | list of extra expenses, optional filter |
| POST | `/api/v1/expenses` | session | creates an extra expense |
| PATCH | `/api/v1/expenses/:id` | session | replaces the expense and its shares |
| DELETE | `/api/v1/expenses/:id` | session | deletes an expense |
| GET | `/api/v1/recap` | session | members, balances, settlements, reimbursements, visible detail, totals and `hasHiddenGifts` |
| POST | `/api/v1/reimbursements` | session | records a completed reimbursement (`fromMemberId`, `toMemberId`, `amountCents`, optional `paidOn` and `note`) |
| DELETE | `/api/v1/reimbursements/:id` | session | cancels a recorded reimbursement |
| GET | `/api/v1/meal-days` | session | full meal tree |
| POST | `/api/v1/meal-days` | session | creates a day |
| PATCH/DELETE | `/api/v1/meal-days/:id` | session | edits / deletes a day |
| PATCH | `/api/v1/meal-days/:id/move` | session | reorders a day (`{direction:"up"|"down"}`) |
| POST | `/api/v1/meal-days/:id/meals` | session | creates a meal |
| PATCH/DELETE | `/api/v1/meals/:id` | session | edits / deletes a meal |
| PATCH | `/api/v1/meals/:id/move` | session | reorders a meal |
| POST | `/api/v1/meals/:id/items` | session | creates a dish |
| PATCH/DELETE | `/api/v1/meal-items/:id` | session | replaces / deletes a dish (`title`, `memberId`, `note`, `done`) |
| PATCH | `/api/v1/meal-items/:id/move` | session | reorders a dish |

Contract notes:

- `PATCH /gifts/:id` and `PATCH /expenses/:id` replace **all** editable fields
  and the split. The gift also replaces its `hiddenFromMemberIds` list.
- A gift hidden from the current user is invisible: `PATCH` and `DELETE`
  return `404`, as if it did not exist.
- `payerIds` contains one or two members; two payers contribute equal shares.
  `payerId` remains the primary payer identifier for compatibility and for
  breaking ties on cents in equal shares.
- `recipientMemberIds` contains all member recipients. The legacy
  `recipientMemberId` field keeps indicating the first recipient.
- Members in `recipientMemberIds` are hidden automatically, with no
  administrator bypass, unless they are payers or participants. The editor can
  choose themselves as recipient only if they participate in the financing.
- `hiddenFromMemberIds` hides the gift from other members. Payers, participants
  and the editing user cannot be hidden through this list.
- No administrator bypass: the visibility rule applies to everyone.
- `GET /gift-ideas` omits ideas for which the reader is any of the recipients.
  `PATCH` and `DELETE` on a hidden idea return `404`. `PATCH /gift-ideas/:id`
  replaces the whole recipient list. `recipientMemberIds` contains all member
  recipients; the legacy `recipientMemberId` field is still accepted alone and
  keeps indicating the first recipient. An idea carrying both member
  recipients and `recipientName` is rejected.
- `GET /recap` computes balances and totals over all expenses, but filters the
  `expenses` detail for the reader. `hasHiddenGifts` signals that at least one
  gift is hidden. Each balance carries `reimbursedSentCents` and
  `reimbursedReceivedCents`; `reimbursements` lists recorded payments in
  chronological order of `paidOn`, then insertion order.
- `POST /reimbursements` only accepts a transfer consistent with the current
  remaining balances: the sender must still owe at least the amount and the
  receiver must still be credited with at least the amount (`409` otherwise).
  This rejects duplicated or stale suggestions. `paidOn` is an optional
  `AAAA-MM-JJ` date defaulting to today; `note` is optional and limited to 500
  characters. Deleting an unknown reimbursement returns `404`.
- `PATCH /meals/:id` replaces the label and time.
- `PATCH /meal-items/:id` replaces the title, assigned member, note, `done`
  state, optional price and its split; this is also what the front end sends
  to tick a dish. `amountCents` defaults to zero (free dish) and then no
  `split` is required; when positive, `split` uses the same `equal` / `custom`
  payload as expenses and the assigned member is the payer. Shares sum exactly
  to `amountCents`.
- `GET /recap` returns the synthetic `meals` list (priced dishes with
  day/meal context, payer, amount and shares) and `totals` with `mealsCents`
  and `mealCount`. `totals.expensesCents` includes meals, gifts and extra
  expenses. Meal purchases are included in balances and in the guard that
  validates reimbursements.
- Lists are sorted: expenses by descending date, then id; meals by position
  then id.
- Archived members remain readable and accepted in an existing expense or an
  edit; the front end does not offer them for a new expense.

### Request examples

```json
POST /api/v1/gifts
{
  "title": "Coffret thé",
  "amountCents": 2499,
  "payerId": 1,
  "payerIds": [1, 2],
  "spentOn": "2026-12-09",
  "recipientMemberIds": [3, 4],
  "recipientName": "",
  "url": "https://exemple.fr/coffret",
  "notes": "",
  "hiddenFromMemberIds": [5],
  "split": { "mode": "equal", "memberIds": [1, 2] }
}
```

```json
POST /api/v1/expenses
{
  "title": "Sapin",
  "amountCents": 3500,
  "payerId": 2,
  "spentOn": "2026-12-10",
  "category": "deco",
  "notes": "",
  "split": {
    "mode": "custom",
    "shares": [
      { "memberId": 1, "shareCents": 1750 },
      { "memberId": 2, "shareCents": 1750 }
    ]
  }
}
```

Response for a gift or extra expense:

```json
{
  "id": 12,
  "kind": "gift",
  "title": "Coffret thé",
  "amountCents": 2499,
  "payerId": 1,
  "payerIds": [1],
  "payerContributions": [
    { "memberId": 1, "paidCents": 2499 }
  ],
  "spentOn": "2026-12-09",
  "category": "",
  "notes": "",
  "recipientMemberId": 2,
  "recipientMemberIds": [2],
  "recipientName": "",
  "url": "",
  "hiddenFromMemberIds": [3],
  "shares": [
    { "memberId": 1, "shareCents": 2499 }
  ]
}
```

```json
POST /api/v1/gift-ideas
{
  "title": "Rallonge de chantier",
  "url": "https://exemple.fr/rallonge",
  "notes": "25 m avec enrouleur",
  "recipientMemberIds": [2, 3]
}
```

Response for an idea:

```json
{
  "id": 4,
  "title": "Rallonge de chantier",
  "url": "https://exemple.fr/rallonge",
  "notes": "25 m avec enrouleur",
  "recipientMemberId": 2,
  "recipientMemberIds": [2, 3],
  "createdByMemberId": 1,
  "createdAt": "2026-12-09T10:00:00Z",
  "updatedAt": "2026-12-09T10:00:00Z"
}
```

### Error format

```json
{ "error": { "code": "last_admin", "message": "Impossible d'archiver le dernier administrateur actif." } }
```

Codes used: `invalid_json`, `invalid_name`, `invalid_email`,
`invalid_role`, `invalid_color`, `invalid_id`, `invalid_amount`,
`invalid_split`, `invalid_expense`, `invalid_recipient`, `invalid_visibility`,
`invalid_label`, `invalid_date`, `invalid_time`, `invalid_title`,
`invalid_note`, `invalid_direction`, `invalid_kind`, `invalid_idea`,
`member_not_found`, `unauthenticated`, `forbidden`, `csrf`, `not_found`,
`email_exists`, `last_admin`, `inactive`, `internal`.

## 10. Authentication and security

- **Keycloak**: realm `XMASCOUNT`, confidential client `xmascount-web`.
- **BFF**: the server runs the authorization code + PKCE (S256) flow and sets
  an opaque session cookie `xmascount_session` (`HttpOnly`, `SameSite=Lax`,
  `Secure` if HTTPS). No OIDC token is exposed to the browser.
- **Sessions**: stored in SQLite, SHA-256 hash of the identifier, configurable
  TTL (`XMAS_SESSION_TTL`, 12 h by default). Purged on startup and after
  login.
- **CSRF**: `POST`, `PUT`, `PATCH` and `DELETE` methods check that the
  `Origin` header matches `XMAS_BASE_URL`. Requests without `Origin` are
  allowed (curl/scripts) because they do not carry the cookie automatically.
- **Linking**: by `keycloak_sub`, then by email, then automatic creation of a
  member. The first member is admin.
- **Development**: `XMAS_AUTH_MODE=none` creates an admin "Dev" member and
  bypasses Keycloak. **Forbidden in production.**
- **Headers**: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
  `Referrer-Policy: same-origin`, a `Content-Security-Policy` allowing only
  same-origin scripts, styles (inline styles permitted), fonts and
  connections, `Permissions-Policy` disabling camera, microphone, geolocation,
  payment and USB, and `Strict-Transport-Security` when `XMAS_BASE_URL` is
  HTTPS.
- **Rate limiting**: `/auth/*` endpoints are limited per client IP (token
  bucket, 30-request burst, 1 request/second sustained) and answer `429
  rate_limited`.
- **Reverse proxy**: `X-Forwarded-For` is honored only from the IPs or CIDRs
  listed in `XMAS_TRUSTED_PROXIES` (empty by default, no proxy trusted), so
  client IPs used for logs and rate limiting cannot be spoofed by direct
  clients.
- **Development secret guard**: the public development Keycloak secret is
  rejected when `XMAS_BASE_URL` is not a loopback URL.
- **Secrets**: environment variables only. `.env` is ignored by Git. The
  development realm values are explicitly non-production.

## 11. Design system

- **Christmas red**: `#9E1B32` (light) / `#D64550` (dark).
- **Fir green**: `#14532D` / `#2D6A4F`.
- **Gold**: `#C9A227` / `#E3C567`.
- **Cream background**: `#FBF7EF`; fir night: `#0E1712`.
- Gold is reserved for accents, borders, focus and large headings. Body text
  remains brown or cream to respect contrast.
- Typography: Cormorant Garamond for headings, Inter for text, self-hosted via
  `@fontsource` (no Google Fonts request).
- Components: shadcn-vue (`vega` style, `reka` base), Tailwind CSS 4, CSS
  variables in `web/src/style.css`.
- Dark mode: `.dark` class, system preference, toggle in the user menu,
  remembered in `localStorage`.
- Accessibility: keyboard navigation, form labels, visible gold focus, respect
  for `prefers-reduced-motion`.
- Responsive / mobile-first: fixed bottom navigation with safe areas on
  mobile, compact 2-column stat cards, stacked cards instead of data tables
  below `md`, overflow menus for secondary row actions, bottom-sheet dialogs
  scrollable in `dvh`, 44 px touch targets on coarse pointers and 16 px inputs
  to avoid iOS zoom. No horizontal page overflow at 375 px.

## 12. Architecture and file tree

```text
cmd/server/               entry point, flags, graceful shutdown
internal/config/          environment-variable configuration
internal/auth/            OIDC flow, sessions, CSRF, middleware
internal/domain/          models, share splitting, summary calculation
internal/store/           SQLite, migrations, member/session/expense/meal queries
  migrations/0001_init.sql
internal/httpapi/         Gin routes, handlers, validation, errors
  expenses.go             gifts + extra expenses
  recap.go                balances and settlements
  meals.go                days, meals and dishes
internal/version/         version injected by -ldflags
web/                      Vue front end + embed.go + handler.go
  src/components/ui/      generated shadcn-vue components
  src/components/layout/  shell, navigation
  src/components/common/  headers, empty states
  src/components/expenses/ form, split, expense card
  src/components/meals/   day/meal/dish form
  src/views/              the six tabs
doc/specification.md      this document
deploy/keycloak/          development realm
.github/workflows/ci.yml  Go + Web CI
```

The single binary embeds `web/dist` through `//go:embed all:dist`. In
development, Vite serves the front end on `:5173` and proxies `/api`, `/auth`
and `/healthz` to `:8080`. In production, a single port serves the API and the
front end.

## 13. Build, run, deployment

### Versioning

The version is injected at build time into `internal/version.Version` with
`-ldflags` by `make build`, `make build-for-linux` and
`make build-for-linux-all`. Its source is the Git tag, through
`git describe --tags --always --dirty`:

- clean tagged commit → exactly `v1.2.3`;
- commits after a tag → `v1.2.3-4-gabc1234`;
- untagged repository → the short commit hash;
- modified tree → a `-dirty` suffix;
- `go run` / `make dev` → `dev`.

`VERSION=v1.2.3 make build` overrides the value, which is useful when building
from an archive without `.git`. `make version` prints the value that the next
build would inject. Release tags follow `vMAJOR.MINOR.PATCH` (with the `v`);
`web/package.json`'s version is not the application version.

The version is readable without a session on the public
`GET /api/v1/version` endpoint, printed by `xmascount --version` and logged at
startup. The shell displays it in the footer. The release workflow
(`.github/workflows/release.yml`) runs on `v*` tags, rebuilds the Linux
binaries with `VERSION=${GITHUB_REF_NAME}`, fails unless the version matches
the tag (`amd64` by running `xmascount --version`; `arm64` by checking the
architecture and the embedded tag, since it cannot run on an x86 runner), and
publishes the GitHub release with both binaries and a `sha256sums.txt`. The
Docker build receives the version as a `VERSION` build argument (default
`dev`); the Makefile passes it automatically.

### Environment variables

| Variable | Default | Purpose |
|---|---|---|
| `XMAS_ADDR` | `:8080` | listen address |
| `XMAS_DB` | `./data/xmascount.db` | SQLite file |
| `XMAS_BASE_URL` | `http://localhost:8080` | public URL (cookies, redirects, CSRF) |
| `XMAS_AUTH_MODE` | `oidc` | `oidc` or `none` (dev) |
| `XMAS_OIDC_ISSUER` | — | e.g. `http://localhost:8081/realms/XMASCOUNT` |
| `XMAS_OIDC_CLIENT_ID` | — | `xmascount-web` |
| `XMAS_OIDC_CLIENT_SECRET` | — | client secret |
| `XMAS_OIDC_ADMIN_ROLE` | `xmascount-admin` | admin realm role |
| `XMAS_SESSION_TTL` | `12h` | session lifetime |
| `XMAS_TRUSTED_PROXIES` | — | comma-separated reverse-proxy IPs/CIDRs allowed to set `X-Forwarded-For` |

### Make commands

| Command | Effect |
|---|---|
| `make dev` | Go server + Vite, auth disabled by default |
| `make dev-oidc` | same with Keycloak |
| `make run` | full build + embedded binary on `:8080` |
| `make build` | front end + `bin/xmascount` binary |
| `make build-for-linux` | Linux binary (`LINUX_ARCH=amd64` by default) |
| `make build-for-linux-all` | Linux amd64 + arm64 |
| `make web-dev` | Vite only |
| `make web-build` | front-end build |
| `make version` | prints the version the next build would inject |
| `make test` | vet + Go tests + front tests + typecheck |
| `make lint` | golangci-lint |
| `make keycloak-up` | development Keycloak on `:8081` |
| `make docker-up` | full stack (`full` profile) |
| `make db-reset` | deletes the development database (confirmation) |

### Development Keycloak

`compose.yaml` starts Keycloak 26 on `http://localhost:8081` and imports
`deploy/keycloak/realm-XMASCOUNT.json`. Test accounts: `alice` / `alice`
(admin) and `bob` / `bob` (member). Administration console: `admin` /
`admin`. These credentials are strictly reserved for development.

### Docker

The `Dockerfile` builds the front end with Node, then the static Go binary,
and copies only the binary into a distroless image. The build accepts a
`VERSION` argument injected with `-ldflags` (default `dev`); the Makefile
passes the Git tag automatically. The database lives in the `/data` volume.

## 14. Tests

- **Domain**: equal and custom shares, division remainder, payer not
  participating, gift/extra-expense validation, balances, zero sum,
  settlements, `Expense.HiddenFrom`, `GiftIdea.HiddenFrom` with several
  recipients.
- **Store**: migrations, member CRUD, case-insensitive email, valid/expired/
  deleted sessions, Keycloak linking by subject and by email, inactive member,
  expense CRUD with shares in a transaction, gift visibility and viewer
  filtering, missing `status` column, gift idea CRUD and multi-recipient
  visibility, meal tree, cascade and reordering.
- **HTTP**: `/me`, `/version`, members, gifts, extra expenses, gift ideas,
  summary, days/meals/dishes, validation, last-admin protection, visibility
  rules, JSON 404 on unknown API routes.
- **Front end**: Vitest on money helpers, splitting, member and gift sorting,
  accent-insensitive search; `vue-tsc` in strict mode; Vite build.
- **CI**: GitHub Actions runs Go vet/test/lint and the front-end
  tests/typecheck/build.
- **Manual**: `make dev` without Keycloak, then
  `make keycloak-up && make dev-oidc` with alice/bob login, adding a member, a
  hidden gift, an extra expense, the summary, meals, archiving and logout.

## 15. Roadmap

| Batch | Content | Status |
|---|---|---|
| M0 | Go foundation, config, SQLite, migrations, embedded SPA | done |
| M1 | Keycloak BFF auth, sessions, CSRF, `/me`, dev mode | done |
| M2 | Family CRUD, admin/archiving rules | done |
| M3 | Christmas theme, shell, navigation, placeholders, tests | done |
| M4 | Gifts: API + UI | done |
| M5 | Extra expenses: API + UI | done |
| M6 | Summary: API + UI | done |
| M7 | Meals: API + UI | done |
| M8 | polish, CI, front tests, deployment | done (Keycloak E2E to replay with Docker) |
| M9 | gift ideas, gift sorting, member search | done |

## 16. Out of scope and evolutions

- **Multi-year**: add `seasons(id, label, year, closed_at)` and `season_id` on
  `expenses`, `meal_days`; migrate existing data to the "current Christmas".
- **Expenses linked to meals**: add an optional `meal_id` on `expenses`.
- **Export**: CSV/PDF of the summary.
- **Notifications**: reminder for unassigned dishes and unsettled balances.
- **Attachments**: photos of gifts or recipes (local storage).
- **Finer roles**: read-only, guests without an account.
- **Multiple families**: `families` + `family_id` everywhere, out of target.

## 17. Open points

- **Deletion**: decided — any authenticated member can delete a gift or an
  extra expense (D9). A restriction to the creator or admins could be added
  if usage justifies it.
- **Read-only "closed Christmas" mode**: postponed with multi-year support.
- **Direct "add this meal to extra expenses" link**: postponed; purchases are
  entered in the Extra expenses tab.
