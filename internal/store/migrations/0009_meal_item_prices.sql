ALTER TABLE meal_items ADD COLUMN amount_cents INTEGER NOT NULL DEFAULT 0 CHECK (amount_cents >= 0);

CREATE TABLE meal_item_shares (
    meal_item_id INTEGER NOT NULL REFERENCES meal_items(id) ON DELETE CASCADE,
    member_id    INTEGER NOT NULL REFERENCES members(id),
    share_cents  INTEGER NOT NULL CHECK (share_cents >= 0),
    PRIMARY KEY (meal_item_id, member_id)
);

CREATE INDEX idx_meal_item_shares_member ON meal_item_shares(member_id);
