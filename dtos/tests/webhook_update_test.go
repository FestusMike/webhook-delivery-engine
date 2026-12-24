package tests

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"webhook-delivery-engine/dtos"
)

func TestWebhookUpdateOmittedAndNullFields(t *testing.T) {
	for _, input := range []string{
		`{}`,
		`{"metadata":null,"is_active":null}`,
	} {
		t.Run(input, func(t *testing.T) {
			var update dtos.WebhookUpdateDTO
			if err := json.Unmarshal([]byte(input), &update); err != nil {
				t.Fatal(err)
			}
			if validationErrors := update.Validate(); validationErrors != nil {
				t.Fatal(validationErrors)
			}
			if update.Metadata != nil || update.IsActive != nil {
				t.Fatalf("validation changed omitted or null fields: %+v", update)
			}
		})
	}
}

func TestWebhookUpdatePreservesActiveValue(t *testing.T) {
	for _, input := range []string{`{"is_active":false}`, `{"is_active":true}`} {
		t.Run(input, func(t *testing.T) {
			var update dtos.WebhookUpdateDTO
			if err := json.Unmarshal([]byte(input), &update); err != nil {
				t.Fatal(err)
			}
			want := *update.IsActive
			for i := 0; i < 2; i++ {
				if validationErrors := update.Validate(); validationErrors != nil {
					t.Fatal(validationErrors)
				}
				if update.IsActive == nil || *update.IsActive != want {
					t.Fatal("validation changed explicit is_active")
				}
			}
			if update.Metadata != nil {
				t.Fatal("validation populated unrelated fields")
			}
		})
	}
}

func TestWebhookUpdateRejectsURLWithStrictDecoding(t *testing.T) {
	for _, input := range []string{
		`{"url":"https://example.com/new-hooks","is_active":false}`,
		`{"url":null}`,
	} {
		var update dtos.WebhookUpdateDTO
		// Use this decoding policy in the future update handler so a URL field
		// is rejected instead of silently ignored by encoding/json.
		decoder := json.NewDecoder(strings.NewReader(input))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&update); err == nil || !strings.Contains(err.Error(), `unknown field "url"`) {
			t.Errorf("expected URL to be rejected, got %v", err)
		}
	}
}

func TestWebhookUpdateMetadata(t *testing.T) {
	for _, input := range []string{
		`{"metadata":{}}`,
		`{"metadata":{"team":"billing","nested":{"enabled":true},"tags":["one"],"empty":null}}`,
	} {
		t.Run(input, func(t *testing.T) {
			var update dtos.WebhookUpdateDTO
			if err := json.Unmarshal([]byte(input), &update); err != nil {
				t.Fatal(err)
			}
			before, err := json.Marshal(update.Metadata)
			if err != nil {
				t.Fatal(err)
			}
			if validationErrors := update.Validate(); validationErrors != nil {
				t.Fatal(validationErrors)
			}
			after, err := json.Marshal(update.Metadata)
			if err != nil {
				t.Fatal(err)
			}
			if update.Metadata == nil || string(before) != string(after) {
				t.Fatal("validation changed supplied metadata")
			}
			if update.IsActive != nil {
				t.Fatal("validation populated unrelated fields")
			}
		})
	}
	for _, invalid := range []any{make(chan int), math.NaN()} {
		update := dtos.WebhookUpdateDTO{Metadata: map[string]any{"invalid": invalid}}
		validationErrors := update.Validate()
		if len(validationErrors) != 1 || len(validationErrors["metadata"]) == 0 {
			t.Errorf("expected a metadata error: %v", validationErrors)
		}
	}
}
