CREATE TABLE gift_ideas (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    title                 TEXT NOT NULL,
    url                   TEXT,
    notes                 TEXT,
    recipient_member_id   INTEGER REFERENCES members(id),
    recipient_name        TEXT,
    created_by_member_id  INTEGER REFERENCES members(id),
    created_at            TEXT NOT NULL,
    updated_at            TEXT NOT NULL
);

CREATE INDEX idx_gift_ideas_created ON gift_ideas(created_at DESC, id DESC);
CREATE INDEX idx_gift_ideas_recipient ON gift_ideas(recipient_member_id);
