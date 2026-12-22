BEGIN;

CREATE TABLE plan_changes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id uuid NOT NULL REFERENCES customers(id),
    admin_id uuid NOT NULL REFERENCES customers(id),
    changed_at timestamptz NOT NULL DEFAULT now(),
    previous_until timestamptz,
    new_until timestamptz,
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

COMMIT;
