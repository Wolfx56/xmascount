CREATE TABLE reimbursements (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    from_member_id       INTEGER NOT NULL REFERENCES members(id),
    to_member_id         INTEGER NOT NULL REFERENCES members(id),
    amount_cents         INTEGER NOT NULL CHECK (amount_cents > 0),
    created_by_member_id INTEGER NOT NULL REFERENCES members(id),
    created_at           TEXT NOT NULL,
    CHECK (from_member_id <> to_member_id)
);

CREATE INDEX idx_reimbursements_members
    ON reimbursements(from_member_id, to_member_id);
