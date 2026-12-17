BEGIN;

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    public_id uuid UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    paused boolean NOT NULL DEFAULT false,
    access_until timestamptz,
    current_revision integer
);

CREATE TABLE tag_revisions (
    tag_id uuid NOT NULL REFERENCES tags(id),
    number integer NOT NULL CHECK (number > 0),
    description text NOT NULL,
    fields jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(fields) = 'array'),
    published_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tag_id, number)
);

ALTER TABLE tags ADD FOREIGN KEY (id, current_revision)
    REFERENCES tag_revisions(tag_id, number);

CREATE TABLE tag_readings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tag_id uuid NOT NULL REFERENCES tags(id),
    revision integer,
    reason text CHECK (reason IN ('unpublished', 'paused', 'expired')),
    read_at timestamptz NOT NULL,
    CHECK ((revision IS NULL) <> (reason IS NULL)),
    FOREIGN KEY (tag_id, revision) REFERENCES tag_revisions(tag_id, number)
);
CREATE INDEX tag_readings_history ON tag_readings(tag_id, read_at DESC);

COMMIT;
