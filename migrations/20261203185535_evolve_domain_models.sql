-- +goose Up

DROP TABLE deliveries;
DROP TABLE events;

ALTER TABLE webhooks
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT true;

CREATE TABLE events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    type TEXT NOT NULL,
    reference TEXT NOT NULL,
    data JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING',
    processed_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT events_reference_unique UNIQUE (reference),
    CONSTRAINT events_status_check
        CHECK (status IN ('PENDING', 'PROCESSING', 'PROCESSED', 'FAILED'))
);

CREATE TABLE deliveries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id BIGINT NOT NULL,
    webhook_id BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    claimed_at TIMESTAMPTZ,
    lease_expires_at TIMESTAMPTZ,
    claim_token TEXT,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT deliveries_event_fk
        FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE RESTRICT,
    CONSTRAINT deliveries_webhook_fk
        FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE RESTRICT,
    CONSTRAINT deliveries_event_webhook_unique UNIQUE (event_id, webhook_id),
    CONSTRAINT deliveries_status_check
        CHECK (status IN ('PENDING', 'PROCESSING', 'SUCCESSFUL', 'FAILED')),
    CONSTRAINT deliveries_attempt_count_check CHECK (attempt_count >= 0),
    CONSTRAINT deliveries_max_attempts_check CHECK (max_attempts > 0),
    CONSTRAINT deliveries_attempt_limit_check CHECK (attempt_count <= max_attempts)
);

CREATE TABLE delivery_attempts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    delivery_id BIGINT NOT NULL,
    attempt_number INTEGER NOT NULL,
    status_code INTEGER,
    response BYTEA,
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    duration_ms BIGINT,

    CONSTRAINT delivery_attempts_delivery_fk
        FOREIGN KEY (delivery_id) REFERENCES deliveries(id) ON DELETE RESTRICT,
    CONSTRAINT delivery_attempts_delivery_number_unique
        UNIQUE (delivery_id, attempt_number),
    CONSTRAINT delivery_attempts_number_check CHECK (attempt_number > 0),
    CONSTRAINT delivery_attempts_status_code_check
        CHECK (status_code BETWEEN 100 AND 599),
    CONSTRAINT delivery_attempts_duration_check CHECK (duration_ms >= 0)
);

-- Pending events, processed oldest first.
CREATE INDEX events_pending_idx
    ON events (created_at, id)
    WHERE status = 'PENDING';

-- Pending deliveries whose next attempt is due.
CREATE INDEX deliveries_due_idx
    ON deliveries (next_attempt_at, id)
    WHERE status = 'PENDING';

-- Processing deliveries whose worker lease needs recovery.
CREATE INDEX deliveries_lease_expiry_idx
    ON deliveries (lease_expires_at, id)
    WHERE status = 'PROCESSING';

-- Webhook relationship lookups and foreign-key deletion checks.
CREATE INDEX deliveries_webhook_id_idx ON deliveries (webhook_id);

-- The existing webhooks_url_unique constraint is retained.
-- Other UNIQUE and PRIMARY KEY constraints already provide indexes.
-- The (event_id, webhook_id) index supports event_id lookups.
-- The (delivery_id, attempt_number) index supports delivery_id lookups.

-- +goose Down

-- Dropping tables also removes the indexes defined on those tables.
DROP TABLE delivery_attempts;
DROP TABLE deliveries;
DROP TABLE events;

ALTER TABLE webhooks DROP COLUMN is_active;

-- Restore the schema that existed after the first two migrations.
CREATE TABLE events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE deliveries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id BIGINT NOT NULL,
    webhook_id BIGINT NOT NULL,
    data JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'PROCESSING',
    reference TEXT NOT NULL,
    response BYTEA,
    status_code INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT deliveries_event_fk
        FOREIGN KEY (event_id) REFERENCES events(id),
    CONSTRAINT deliveries_webhook_fk
        FOREIGN KEY (webhook_id) REFERENCES webhooks(id),
    CONSTRAINT deliveries_status_check
        CHECK (status IN ('PROCESSING', 'SUCCESSFUL', 'FAILED')),
    CONSTRAINT deliveries_status_code_check
        CHECK (status_code = 0 OR status_code BETWEEN 100 AND 599)
);
