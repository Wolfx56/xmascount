CREATE TABLE expense_hidden_members (
    expense_id INTEGER NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    member_id  INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    PRIMARY KEY (expense_id, member_id)
);

CREATE INDEX idx_expense_hidden_members_member
    ON expense_hidden_members(member_id);
