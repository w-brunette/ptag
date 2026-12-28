BEGIN;
ALTER TABLE tag_revisions
 ADD COLUMN thumbnail bytea,
 ADD COLUMN photo_source integer,
 ADD FOREIGN KEY (tag_id, photo_source) REFERENCES tag_revisions(tag_id, number),
 ADD CHECK (photo_source IS NULL OR (photo_source < number AND photo IS NULL)),
 ADD CHECK (thumbnail IS NULL OR photo IS NOT NULL);
COMMIT;
