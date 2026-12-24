package queries

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/models"
)

func InsertWebhook(ctx context.Context, pool *pgxpool.Pool, webhook models.Webhook) (models.Webhook, error) {
	const query = `
		INSERT INTO webhooks (url, metadata, is_active)
		VALUES ($1, $2, $3)
		RETURNING id, url, metadata, is_active, created_at, updated_at
	`

	var created models.Webhook
	err := pool.QueryRow(ctx, query, webhook.URL, webhook.Metadata, webhook.IsActive).Scan(
		&created.ID,
		&created.URL,
		&created.Metadata,
		&created.IsActive,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return models.Webhook{}, fmt.Errorf("insert webhook: %w", err)
	}
	return created, nil
}

func CountWebhooks(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM webhooks").Scan(&total); err != nil {
		return 0, fmt.Errorf("count webhooks: %w", err)
	}
	return total, nil
}

func SelectWebhooks(ctx context.Context, pool *pgxpool.Pool, limit, offset int64) ([]models.Webhook, error) {
	const query = `
		SELECT id, url, metadata, is_active, created_at, updated_at
		FROM webhooks
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select webhooks: %w", err)
	}
	defer rows.Close()

	webhooks := []models.Webhook{}
	for rows.Next() {
		var webhook models.Webhook
		if err := rows.Scan(&webhook.ID, &webhook.URL, &webhook.Metadata, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan webhook: %w", err)
		}
		webhooks = append(webhooks, webhook)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate webhooks: %w", err)
	}
	return webhooks, nil
}

func SelectWebhook(ctx context.Context, pool *pgxpool.Pool, id int64) (models.Webhook, error) {
	const query = `
		SELECT id, url, metadata, is_active, created_at, updated_at
		FROM webhooks WHERE id = $1
	`
	var webhook models.Webhook
	err := pool.QueryRow(ctx, query, id).Scan(
		&webhook.ID, &webhook.URL, &webhook.Metadata, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt,
	)
	if err != nil {
		return models.Webhook{}, fmt.Errorf("select webhook: %w", err)
	}
	return webhook, nil
}

func UpdateWebhook(ctx context.Context, pool *pgxpool.Pool, id int64, metadata map[string]any, isActive *bool) (models.Webhook, error) {
	const query = `
		UPDATE webhooks
		SET metadata = CASE WHEN $2 THEN $3::jsonb ELSE metadata END,
		    is_active = COALESCE($4::boolean, is_active),
		    updated_at = now()
		WHERE id = $1
		RETURNING id, url, metadata, is_active, created_at, updated_at
	`
	var webhook models.Webhook
	err := pool.QueryRow(ctx, query, id, metadata != nil, metadata, isActive).Scan(
		&webhook.ID, &webhook.URL, &webhook.Metadata, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt,
	)
	if err != nil {
		return models.Webhook{}, fmt.Errorf("update webhook: %w", err)
	}
	return webhook, nil
}

func DeleteWebhook(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	result, err := pool.Exec(ctx, "DELETE FROM webhooks WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete webhook: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
