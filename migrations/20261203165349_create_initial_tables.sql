-- +goose Up

CREATE TABLE webhooks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    url TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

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
        CHECK (
            status_code = 0
            OR status_code BETWEEN 100 AND 599
        )
);

-- +goose Down

DROP TABLE deliveries;
DROP TABLE events;
DROP TABLE webhooks;