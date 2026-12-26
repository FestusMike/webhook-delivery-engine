package queries

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/models"
)

func InsertEvent(ctx context.Context, pool *pgxpool.Pool, event models.Event) (models.Event, error) {
	const query = `
		INSERT INTO events (type, reference, data, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, type, reference, data, status, processed_at, last_error, created_at, updated_at
	`
	var created models.Event
	err := pool.QueryRow(ctx, query, event.Type, event.Reference, event.Data, event.Status).Scan(
		&created.ID, &created.Type, &created.Reference, &created.Data, &created.Status,
		&created.ProcessedAt, &created.LastError, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("insert event: %w", err)
	}
	return created, nil
}

func CountEvents(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&total); err != nil {
		return 0, fmt.Errorf("count events: %w", err)
	}
	return total, nil
}

func SelectEvents(ctx context.Context, pool *pgxpool.Pool, limit, offset int64) ([]models.Event, error) {
	const query = `
		SELECT id, type, reference, data, status, processed_at, last_error, created_at, updated_at
		FROM events
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("select events: %w", err)
	}
	defer rows.Close()

	events := []models.Event{}
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(
			&event.ID, &event.Type, &event.Reference, &event.Data, &event.Status,
			&event.ProcessedAt, &event.LastError, &event.CreatedAt, &event.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}
	return events, nil
}

func SelectEvent(ctx context.Context, pool *pgxpool.Pool, id int64) (models.Event, error) {
	const query = `
		SELECT id, type, reference, data, status, processed_at, last_error, created_at, updated_at
		FROM events WHERE id = $1
	`
	var event models.Event
	err := pool.QueryRow(ctx, query, id).Scan(
		&event.ID, &event.Type, &event.Reference, &event.Data, &event.Status,
		&event.ProcessedAt, &event.LastError, &event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("select event: %w", err)
	}
	return event, nil
}
