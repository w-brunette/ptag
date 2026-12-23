BEGIN;
ALTER TABLE plan_changes DROP COLUMN is_trial;
ALTER TABLE customers DROP COLUMN trial_until, DROP COLUMN trial_requested_at;
COMMIT;
