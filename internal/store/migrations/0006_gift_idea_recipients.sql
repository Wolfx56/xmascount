CREATE TABLE gift_idea_recipients (
    idea_id   INTEGER NOT NULL REFERENCES gift_ideas(id) ON DELETE CASCADE,
    member_id INTEGER NOT NULL REFERENCES members(id),
    PRIMARY KEY (idea_id, member_id)
);

INSERT INTO gift_idea_recipients (idea_id, member_id)
SELECT id, recipient_member_id
FROM gift_ideas
WHERE recipient_member_id IS NOT NULL;

CREATE INDEX idx_gift_idea_recipients_member
    ON gift_idea_recipients(member_id);
