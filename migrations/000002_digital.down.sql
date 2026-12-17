BEGIN;
ALTER TABLE tag_revisions DROP COLUMN photo;
ALTER TABLE tags DROP COLUMN customer_id, DROP COLUMN model, DROP COLUMN issued_at;
DROP TABLE customer_sessions, access_links, customers;
COMMIT;
