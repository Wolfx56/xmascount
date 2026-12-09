CREATE TABLE members (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    keycloak_sub  TEXT UNIQUE,
    email         TEXT COLLATE NOCASE UNIQUE,
    name          TEXT NOT NULL,
    color         TEXT NOT NULL DEFAULT '#9E1B32',
    role          TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')),
    active        INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at    TEXT NOT NULL
);

CREATE TABLE sessions (
    id_hash     TEXT PRIMARY KEY,
    member_id   INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    subject     TEXT NOT NULL,
    username    TEXT NOT NULL,
    name        TEXT,
    email       TEXT,
    created_at  TEXT NOT NULL,
    expires_at  TEXT NOT NULL
);

CREATE INDEX idx_sessions_expires ON sessions(expires_at);

CREATE TABLE expenses (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    kind                 TEXT NOT NULL CHECK (kind IN ('gift', 'extra')),
    title                TEXT NOT NULL,
    amount_cents         INTEGER NOT NULL CHECK (amount_cents >= 0),
    payer_id             INTEGER NOT NULL REFERENCES members(id),
    spent_on             TEXT NOT NULL,
    category             TEXT,
    notes                TEXT,
    recipient_member_id  INTEGER REFERENCES members(id),
    recipient_name       TEXT,
    url                  TEXT,
    status               TEXT CHECK (status IS NULL OR status IN ('idea', 'bought', 'wrapped')),
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL
);

CREATE INDEX idx_expenses_kind ON expenses(kind);
CREATE INDEX idx_expenses_payer ON expenses(payer_id);

CREATE TABLE expense_shares (
    expense_id    INTEGER NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    member_id     INTEGER NOT NULL REFERENCES members(id),
    share_cents   INTEGER NOT NULL CHECK (share_cents >= 0),
    PRIMARY KEY (expense_id, member_id)
);

CREATE INDEX idx_expense_shares_member ON expense_shares(member_id);

CREATE TABLE meal_days (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    date      TEXT,
    label     TEXT NOT NULL,
    position  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE meals (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    day_id    INTEGER NOT NULL REFERENCES meal_days(id) ON DELETE CASCADE,
    label     TEXT NOT NULL,
    time      TEXT,
    position  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_meals_day ON meals(day_id, position);

CREATE TABLE meal_items (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    meal_id   INTEGER NOT NULL REFERENCES meals(id) ON DELETE CASCADE,
    title     TEXT NOT NULL,
    member_id INTEGER REFERENCES members(id),
    note      TEXT,
    done      INTEGER NOT NULL DEFAULT 0 CHECK (done IN (0, 1)),
    position  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_meal_items_meal ON meal_items(meal_id, position);
