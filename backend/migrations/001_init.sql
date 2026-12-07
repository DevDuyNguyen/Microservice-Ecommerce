CREATE TABLE IF NOT EXISTS notifications (
    id          UUID PRIMARY KEY,
    channel     TEXT        NOT NULL CHECK (channel IN ('email', 'sms')),
    recipient   TEXT        NOT NULL,
    subject     TEXT        NOT NULL DEFAULT '',
    body        TEXT        NOT NULL,
    status      TEXT        NOT NULL CHECK (status IN ('pending', 'sent', 'failed')),
    attempts    INT         NOT NULL DEFAULT 0,
    last_error  TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    sent_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_notifications_status     ON notifications (status);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications (created_at DESC);
