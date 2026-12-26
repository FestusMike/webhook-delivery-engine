package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/enums"
	"webhook-delivery-engine/models"
	"webhook-delivery-engine/queries"
)

var (
	ErrEventReferenceExists = errors.New("an event with this reference already exists")
	ErrEventNotFound        = errors.New("event not found")
	ErrEventDataInvalid     = errors.New("event data cannot be stored as JSONB")
)

func CreateEvent(ctx context.Context, pool *pgxpool.Pool, event models.Event) (models.Event, error) {
	event.Status = enums.EventPending
	created, err := queries.InsertEvent(ctx, pool, event)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "events_reference_unique" {
				return models.Event{}, ErrEventReferenceExists
			}
			switch pgErr.Code {
			case "22P05", "22P02", "22003": // Unicode, JSON input, numeric range.
				return models.Event{}, ErrEventDataInvalid
			}
		}
		return models.Event{}, fmt.Errorf("create event: %w", err)
	}
	return created, nil
}

func ListEvents(ctx context.Context, pool *pgxpool.Pool, limit, offset int64) ([]models.Event, int64, error) {
	total, err := queries.CountEvents(ctx, pool)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	events, err := queries.SelectEvents(ctx, pool, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	return events, total, nil
}

func GetEvent(ctx context.Context, pool *pgxpool.Pool, id int64) (models.Event, error) {
	event, err := queries.SelectEvent(ctx, pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Event{}, ErrEventNotFound
	}
	if err != nil {
		return models.Event{}, fmt.Errorf("get event: %w", err)
	}
	return event, nil
}
