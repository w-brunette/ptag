BEGIN;
ALTER TABLE customers
    ADD COLUMN trial_requested_at timestamptz,
    ADD COLUMN trial_until timestamptz,
    ADD CONSTRAINT trial_requires_request CHECK (trial_until IS NULL OR trial_requested_at IS NOT NULL);
CREATE INDEX pending_trials ON customers(trial_requested_at, id)
    WHERE trial_requested_at IS NOT NULL AND trial_until IS NULL;
ALTER TABLE plan_changes ADD COLUMN is_trial boolean NOT NULL DEFAULT false;
COMMIT;
