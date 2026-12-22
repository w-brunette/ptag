BEGIN;

ALTER TABLE tags ADD COLUMN loans_enabled boolean NOT NULL DEFAULT false;

CREATE TABLE tag_loans (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tag_id uuid NOT NULL REFERENCES tags(id),
    checked_out_by uuid NOT NULL REFERENCES customers(id),
    borrower text NOT NULL CHECK (char_length(btrim(borrower)) BETWEEN 1 AND 120),
    destination text NOT NULL DEFAULT '' CHECK (char_length(destination) <= 160),
    checked_out_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    due_on date,
    returned_at timestamptz,
    returned_by uuid REFERENCES customers(id),
    CHECK ((returned_by IS NULL) = (returned_at IS NULL)),
    CHECK (returned_at >= checked_out_at)
);
CREATE UNIQUE INDEX tag_loans_one_open ON tag_loans(tag_id) WHERE returned_at IS NULL;
CREATE INDEX tag_loans_history ON tag_loans(tag_id, id DESC);

COMMIT;
