BEGIN;

CREATE TABLE admin_impersonations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_digest bytea UNIQUE REFERENCES customer_sessions(digest) ON DELETE SET NULL,
    admin_id uuid NOT NULL REFERENCES customers(id),
    customer_id uuid NOT NULL REFERENCES customers(id),
    started_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    ended_at timestamptz,
    CHECK (admin_id <> customer_id),
    CHECK (expires_at > started_at)
);

COMMIT;
