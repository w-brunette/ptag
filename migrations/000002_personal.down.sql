BEGIN;
DROP TABLE tag_notifications, tag_messages;
ALTER TABLE tags DROP COLUMN lost, DROP COLUMN notify_reads, DROP COLUMN allow_messages;
ALTER TABLE customers DROP COLUMN personal_until;
COMMIT;
