BEGIN;
UPDATE tag_revisions v SET photo=s.photo, photo_source=NULL
 FROM tag_revisions s WHERE s.tag_id=v.tag_id AND s.number=v.photo_source;
ALTER TABLE tag_revisions DROP COLUMN photo_source, DROP COLUMN thumbnail;
COMMIT;
