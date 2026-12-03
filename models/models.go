package models

import (
	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/enums"
	"encoding/json"
	"time"
)

type Webhook struct {
    includes.PrimaryKeyModelMixin
    includes.DateHistoryModelMixin

    URL      string
    Metadata map[string]any
    IsActive bool
}

type Event struct {
    includes.PrimaryKeyModelMixin
    includes.DateHistoryModelMixin

    Type      string
    Reference string
    Data      json.RawMessage
    Status    enums.EventStatus

    ProcessedAt *time.Time
    LastError   *string
}

func (e Event) IsValidStatus() bool{
	return e.Status.IsValid()
}

type Delivery struct {
    includes.PrimaryKeyModelMixin
    includes.DateHistoryModelMixin

    EventID   int64
    WebhookID int64

    Status enums.DeliveryStatus

    AttemptCount int
    MaxAttempts  int

    NextAttemptAt  time.Time
    ClaimedAt      *time.Time
    LeaseExpiresAt *time.Time
    ClaimToken     *string

    CompletedAt *time.Time
}

func (d Delivery) IsValidStatus() bool{
	return d.Status.IsValid()
}


type DeliveryAttempt struct {
    includes.PrimaryKeyModelMixin

    DeliveryID    int64
    AttemptNumber int

    StatusCode   *int
    Response     []byte
    ErrorMessage *string

    StartedAt   time.Time
    CompletedAt *time.Time
    DurationMs  *int64
}

func (a DeliveryAttempt) IsValidStatusCode() bool {
    return a.StatusCode != nil &&
        *a.StatusCode >= 100 &&
        *a.StatusCode <= 599
}

func (a DeliveryAttempt) HasSuccessfulResponse() bool {
    return a.StatusCode != nil &&
        *a.StatusCode >= 200 &&
        *a.StatusCode < 300
}