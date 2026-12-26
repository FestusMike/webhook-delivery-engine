package dtos

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"webhook-delivery-engine/enums"
	"webhook-delivery-engine/models"
)

type EventRequestDTO struct {
	Type      string          `json:"type"`
	Reference string          `json:"reference"`
	Data      json.RawMessage `json:"data"`
}

func (input *EventRequestDTO) Validate() map[string][]string {
	input.Type = strings.TrimSpace(input.Type)
	input.Reference = strings.TrimSpace(input.Reference)
	validationErrors := map[string][]string{}

	if input.Type == "" {
		validationErrors["type"] = []string{"Type is required."}
	} else if strings.ContainsRune(input.Type, '\x00') {
		validationErrors["type"] = []string{"Type must not contain null characters."}
	}
	if input.Reference == "" {
		validationErrors["reference"] = []string{"Reference is required."}
	} else if strings.ContainsRune(input.Reference, '\x00') {
		validationErrors["reference"] = []string{"Reference must not contain null characters."}
	}
	data := bytes.TrimSpace(input.Data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		validationErrors["data"] = []string{"Data is required and must not be null."}
	} else if !json.Valid(data) {
		validationErrors["data"] = []string{"Data must contain valid JSON."}
	}
	if len(validationErrors) == 0 {
		return nil
	}
	return validationErrors
}

type EventResponseDTO struct {
	ID          int64             `json:"id"`
	Type        string            `json:"type"`
	Reference   string            `json:"reference"`
	Data        json.RawMessage   `json:"data"`
	Status      enums.EventStatus `json:"status"`
	ProcessedAt *time.Time        `json:"processed_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func EventResponse(event models.Event) EventResponseDTO {
	return EventResponseDTO{
		ID:          event.ID,
		Type:        event.Type,
		Reference:   event.Reference,
		Data:        event.Data,
		Status:      event.Status,
		ProcessedAt: event.ProcessedAt,
		CreatedAt:   event.CreatedAt,
		UpdatedAt:   event.UpdatedAt,
	}
}
