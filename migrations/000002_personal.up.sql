BEGIN;

ALTER TABLE customers ADD COLUMN personal_until timestamptz;
ALTER TABLE tags
    ADD COLUMN lost boolean NOT NULL DEFAULT false,
    ADD COLUMN notify_reads boolean NOT NULL DEFAULT false,
    ADD COLUMN allow_messages boolean NOT NULL DEFAULT false;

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

COMMIT;
