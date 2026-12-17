BEGIN;
CREATE TABLE customers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE NOT NULL
);
CREATE TABLE access_links (
    digest bytea PRIMARY KEY,
    email text NOT NULL,
    model text CHECK (model IN ('pet','produto','outro')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '15 minutes',
    used_at timestamptz
);
CREATE INDEX access_links_email ON access_links(email,created_at);
CREATE TABLE customer_sessions (
    digest bytea PRIMARY KEY,
    customer_id uuid NOT NULL REFERENCES customers(id),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '24 hours'
);
ALTER TABLE tags ADD COLUMN customer_id uuid REFERENCES customers(id),
    ADD COLUMN model text CHECK (model IN ('pet','produto','outro')),
    ADD COLUMN issued_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX customer_tags ON tags(customer_id,issued_at DESC);
ALTER TABLE tag_revisions ADD COLUMN photo bytea;
COMMIT;
