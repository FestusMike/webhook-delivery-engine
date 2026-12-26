package tests

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"webhook-delivery-engine/dtos"
	"webhook-delivery-engine/enums"
	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/models"
)

func TestEventRequestValidation(t *testing.T) {
	for _, tt := range []struct {
		name, payload string
		fields        []string
	}{
		{"missing fields", `{}`, []string{"type", "reference", "data"}},
		{"null fields", `{"type":null,"reference":null,"data":null}`, []string{"type", "reference", "data"}},
		{"blank fields", `{"type":" \t ","reference":"  ","data":{}}`, []string{"type", "reference"}},
		{"null characters", `{"type":"a\u0000b","reference":"r\u0000x","data":{}}`, []string{"type", "reference"}},
		{"object", `{"type":"order.created","reference":"ref-1","data":{"amount":9007199254740993}}`, nil},
		{"array", `{"type":"batch.created","reference":"ref-2","data":[1,false,null]}`, nil},
		{"string", `{"type":"message.created","reference":"ref-3","data":"hello"}`, nil},
		{"zero", `{"type":"counter.created","reference":"ref-4","data":0}`, nil},
		{"false", `{"type":"flag.created","reference":"ref-5","data":false}`, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var input dtos.EventRequestDTO
			if err := json.Unmarshal([]byte(tt.payload), &input); err != nil {
				t.Fatal(err)
			}
			validationErrors := input.Validate()
			if len(validationErrors) != len(tt.fields) {
				t.Fatalf("got validation errors %v, want fields %v", validationErrors, tt.fields)
			}
			for _, field := range tt.fields {
				if len(validationErrors[field]) == 0 {
					t.Errorf("expected an error for %s", field)
				}
			}
		})
	}

	input := dtos.EventRequestDTO{Type: "  order.created  ", Reference: "  order-123  ", Data: json.RawMessage(`{}`)}
	if validationErrors := input.Validate(); validationErrors != nil {
		t.Fatal(validationErrors)
	}
	if input.Type != "order.created" || input.Reference != "order-123" {
		t.Fatalf("type and reference were not trimmed: %+v", input)
	}
	input.Data = json.RawMessage(`{"broken":`)
	if validationErrors := input.Validate(); len(validationErrors["data"]) == 0 {
		t.Error("invalid raw JSON must fail validation")
	}
}

func TestEventResponseJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	event := models.Event{
		PrimaryKeyModelMixin:  includes.PrimaryKeyModelMixin{ID: 7},
		DateHistoryModelMixin: includes.DateHistoryModelMixin{CreatedAt: createdAt, UpdatedAt: createdAt},
		Type:                  "order.created", Reference: "ref-7", Status: enums.EventPending,
		Data: json.RawMessage(`{"amount":9007199254740993}`),
	}
	encoded, err := json.Marshal(dtos.EventResponse(event))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 8 || string(body["data"]) != `{"amount":9007199254740993}` || string(body["processed_at"]) != "null" || string(body["status"]) != `"PENDING"` {
		t.Fatalf("unexpected response JSON: %s", encoded)
	}
	var decoded dtos.EventResponseDTO
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, dtos.EventResponse(event)) {
		t.Errorf("response did not round-trip: %+v", decoded)
	}
}
