BEGIN;

CREATE TABLE customers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE NOT NULL
);

CREATE TABLE access_links (
    digest bytea PRIMARY KEY,
    email text NOT NULL,
    model text CHECK (model IN ('pet', 'produto', 'outro')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '15 minutes',
    used_at timestamptz
);
CREATE INDEX access_links_email ON access_links(email, created_at);

CREATE TABLE customer_sessions (
    digest bytea PRIMARY KEY,
    customer_id uuid NOT NULL REFERENCES customers(id),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '24 hours'
);

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    public_id uuid UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    paused boolean NOT NULL DEFAULT false,
    access_until timestamptz,
    current_revision integer,
    customer_id uuid REFERENCES customers(id),
    model text CHECK (model IN ('pet', 'produto', 'outro')),
    issued_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX customer_tags ON tags(customer_id, issued_at DESC);

CREATE TABLE tag_revisions (
    tag_id uuid NOT NULL REFERENCES tags(id),
    number integer NOT NULL CHECK (number > 0),
    description text NOT NULL,
    fields jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(fields) = 'array'),
    published_at timestamptz NOT NULL DEFAULT now(),
    photo bytea,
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
