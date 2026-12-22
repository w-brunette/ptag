BEGIN;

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

COMMIT;
