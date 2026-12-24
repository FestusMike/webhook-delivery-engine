package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/models"
	"webhook-delivery-engine/queries"
)

var (
	ErrWebhookURLExists = errors.New("a webhook with this URL already exists")
	ErrWebhookNotFound  = errors.New("webhook not found")
	ErrWebhookInUse     = errors.New("webhook is referenced by deliveries")
)

func CreateWebhook(ctx context.Context, pool *pgxpool.Pool, webhook models.Webhook) (models.Webhook, error) {
	created, err := queries.InsertWebhook(ctx, pool, webhook)
	if err != nil {
		var pgErr *pgconn.PgError
		// Let the unique constraint handle concurrent requests for the same URL.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "webhooks_url_unique" {
			return models.Webhook{}, ErrWebhookURLExists
		}
		return models.Webhook{}, fmt.Errorf("create webhook: %w", err)
	}
	return created, nil
}

func ListWebhooks(ctx context.Context, pool *pgxpool.Pool, limit, offset int64) ([]models.Webhook, int64, error) {
	total, err := queries.CountWebhooks(ctx, pool)
	if err != nil {
		return nil, 0, fmt.Errorf("list webhooks: %w", err)
	}
	webhooks, err := queries.SelectWebhooks(ctx, pool, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list webhooks: %w", err)
	}
	return webhooks, total, nil
}

func GetWebhook(ctx context.Context, pool *pgxpool.Pool, id int64) (models.Webhook, error) {
	webhook, err := queries.SelectWebhook(ctx, pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Webhook{}, ErrWebhookNotFound
	}
	if err != nil {
		return models.Webhook{}, fmt.Errorf("get webhook: %w", err)
	}
	return webhook, nil
}

func UpdateWebhook(ctx context.Context, pool *pgxpool.Pool, id int64, metadata map[string]any, isActive *bool) (models.Webhook, error) {
	if metadata == nil && isActive == nil {
		// A no-change patch still checks that the webhook exists.
		return GetWebhook(ctx, pool, id)
	}
	webhook, err := queries.UpdateWebhook(ctx, pool, id, metadata, isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Webhook{}, ErrWebhookNotFound
	}
	if err != nil {
		return models.Webhook{}, fmt.Errorf("update webhook: %w", err)
	}
	return webhook, nil
}

func DeleteWebhook(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	err := queries.DeleteWebhook(ctx, pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrWebhookNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "deliveries_webhook_fk" &&
			(pgErr.Code == "23001" || pgErr.Code == "23503") {
			return ErrWebhookInUse
		}
		return fmt.Errorf("delete webhook: %w", err)
	}
	return nil
}
