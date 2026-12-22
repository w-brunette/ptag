BEGIN;
DROP TABLE tag_loans;
ALTER TABLE tags DROP COLUMN loans_enabled;
COMMIT;
