-- Contact forms still need a one-use receipt when the history is full.
ALTER TABLE tag_readings ADD COLUMN contact_only boolean NOT NULL DEFAULT false;
CREATE INDEX contact_receipts ON tag_readings(tag_id,read_at) WHERE contact_only;
