ALTER TABLE reimbursements ADD COLUMN paid_on TEXT NOT NULL DEFAULT '';
ALTER TABLE reimbursements ADD COLUMN note TEXT NOT NULL DEFAULT '';

UPDATE reimbursements
SET paid_on = substr(created_at, 1, 10)
WHERE paid_on = '';
