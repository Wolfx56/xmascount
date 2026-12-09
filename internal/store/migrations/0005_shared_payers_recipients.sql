CREATE TABLE expense_payers (
    expense_id INTEGER NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    member_id  INTEGER NOT NULL REFERENCES members(id),
    paid_cents INTEGER NOT NULL CHECK (paid_cents >= 0),
    PRIMARY KEY (expense_id, member_id)
);

INSERT INTO expense_payers (expense_id, member_id, paid_cents)
SELECT id, payer_id, amount_cents
FROM expenses;

CREATE INDEX idx_expense_payers_member
    ON expense_payers(member_id);

CREATE TABLE expense_recipients (
    expense_id INTEGER NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    member_id  INTEGER NOT NULL REFERENCES members(id),
    PRIMARY KEY (expense_id, member_id)
);

INSERT INTO expense_recipients (expense_id, member_id)
SELECT id, recipient_member_id
FROM expenses
WHERE recipient_member_id IS NOT NULL;

CREATE INDEX idx_expense_recipients_member
    ON expense_recipients(member_id);
