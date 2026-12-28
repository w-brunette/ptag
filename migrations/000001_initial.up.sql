BEGIN;

CREATE TABLE customers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE NOT NULL,
    personal_until timestamptz,
    display_name text CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 80),
    trial_requested_at timestamptz,
    trial_until timestamptz,
    CONSTRAINT trial_requires_request CHECK (trial_until IS NULL OR trial_requested_at IS NOT NULL)
);

CREATE INDEX pending_trials ON customers(trial_requested_at, id)
    WHERE trial_requested_at IS NOT NULL AND trial_until IS NULL;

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
    issued_at timestamptz NOT NULL DEFAULT now(),
    lost boolean NOT NULL DEFAULT false,
    notify_reads boolean NOT NULL DEFAULT false,
    allow_messages boolean NOT NULL DEFAULT false,
    loans_enabled boolean NOT NULL DEFAULT false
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
    contact_only boolean NOT NULL DEFAULT false,
    CHECK ((revision IS NULL) <> (reason IS NULL)),
    FOREIGN KEY (tag_id, revision) REFERENCES tag_revisions(tag_id, number)
);
CREATE INDEX contact_receipts ON tag_readings(tag_id,read_at) WHERE contact_only;
CREATE INDEX tag_readings_history ON tag_readings(tag_id, read_at DESC);

CREATE TABLE tag_messages (
    reading_id uuid PRIMARY KEY REFERENCES tag_readings(id),
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 1000),
    latitude numeric(8,5) CHECK (latitude BETWEEN -90 AND 90),
    longitude numeric(8,5) CHECK (longitude BETWEEN -180 AND 180),
    sent_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((latitude IS NULL) = (longitude IS NULL))
);

CREATE TABLE tag_notifications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tag_id uuid NOT NULL REFERENCES tags(id),
    kind text NOT NULL CHECK (kind IN ('read','message')),
    created_at timestamptz NOT NULL DEFAULT now(),
    next_attempt timestamptz NOT NULL DEFAULT now(),
    attempts integer NOT NULL DEFAULT 0,
    delivered_at timestamptz
);
CREATE INDEX notifications_pending ON tag_notifications(next_attempt)
    WHERE delivered_at IS NULL AND attempts < 5;
CREATE INDEX notifications_recent ON tag_notifications(tag_id,kind,created_at DESC);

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

CREATE TABLE plan_changes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id uuid NOT NULL REFERENCES customers(id),
    admin_id uuid NOT NULL REFERENCES customers(id),
    changed_at timestamptz NOT NULL DEFAULT now(),
    previous_until timestamptz,
    new_until timestamptz,
    is_trial boolean NOT NULL DEFAULT false,
    CHECK (previous_until IS DISTINCT FROM new_until)
);
CREATE INDEX plan_changes_customer ON plan_changes(customer_id, id DESC);

CREATE TABLE manual_payments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id uuid NOT NULL REFERENCES customers(id),
    admin_id uuid NOT NULL REFERENCES customers(id),
    amount_cents bigint NOT NULL CHECK (amount_cents BETWEEN 1 AND 999999999),
    method text NOT NULL CHECK (method IN ('Pix','Transferência','Dinheiro','Outro')),
    reference text NOT NULL CHECK (char_length(btrim(reference)) BETWEEN 1 AND 100),
    paid_on date NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    voided_at timestamptz,
    voided_by uuid REFERENCES customers(id),
    CHECK ((voided_at IS NULL) = (voided_by IS NULL))
);
CREATE UNIQUE INDEX payments_reference ON manual_payments(lower(reference)) WHERE voided_at IS NULL;
CREATE INDEX payments_by_customer ON manual_payments(customer_id, paid_on DESC);
CREATE INDEX payments_by_date ON manual_payments(paid_on DESC) WHERE voided_at IS NULL;

CREATE TABLE plan_notices (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    change_id bigint NOT NULL REFERENCES plan_changes(id),
    kind text NOT NULL CHECK (kind IN ('activated','expiring','cancelled')),
    next_attempt timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    delivered_at timestamptz,
    UNIQUE(change_id, kind)
);
CREATE INDEX plan_notices_due ON plan_notices(next_attempt) WHERE delivered_at IS NULL AND attempts<5;

CREATE TABLE subscription_orders (
    txid text PRIMARY KEY CHECK (txid ~ '^[A-Za-z0-9]{1,25}$'),
    customer_id uuid NOT NULL REFERENCES customers(id),
    months integer NOT NULL CHECK (months IN (1,12)),
    amount_cents bigint NOT NULL CHECK (amount_cents > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    reported_at timestamptz,
    cancelled_at timestamptz,
    payment_id bigint UNIQUE REFERENCES manual_payments(id),
    CHECK (cancelled_at IS NULL OR payment_id IS NULL)
);
CREATE UNIQUE INDEX subscription_open ON subscription_orders(customer_id)
    WHERE cancelled_at IS NULL AND payment_id IS NULL;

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
