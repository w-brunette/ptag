ALTER TABLE customers ADD COLUMN plus boolean NOT NULL DEFAULT false;
ALTER TABLE subscription_orders ADD COLUMN plus boolean NOT NULL DEFAULT false;
ALTER TABLE plan_changes ADD COLUMN plus boolean NOT NULL DEFAULT false;
