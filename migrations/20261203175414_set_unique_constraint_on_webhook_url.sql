-- +goose Up
ALTER TABLE webhooks
ADD CONSTRAINT webhooks_url_unique UNIQUE (url);

-- +goose Down
ALTER TABLE webhooks
DROP CONSTRAINT webhooks_url_unique;