package tests

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"webhook-delivery-engine/dtos"
)

func TestWebhookUpdateOmittedAndNullFields(t *testing.T) {
	for _, input := range []string{
		`{}`,
		`{"url":null,"metadata":null,"is_active":null}`,
	} {
		t.Run(input, func(t *testing.T) {
			var update dtos.WebhookUpdateDTO
			if err := json.Unmarshal([]byte(input), &update); err != nil {
				t.Fatal(err)
			}
			if fields := update.Validate(); fields != nil {
				t.Fatal(fields)
			}
			if update.URL != nil || update.Metadata != nil || update.IsActive != nil {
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
				if fields := update.Validate(); fields != nil {
					t.Fatal(fields)
				}
				if update.IsActive == nil || *update.IsActive != want {
					t.Fatal("validation changed explicit is_active")
				}
			}
			if update.URL != nil || update.Metadata != nil {
				t.Fatal("validation populated unrelated fields")
			}
		})
	}
}

func TestWebhookUpdateURLValidation(t *testing.T) {
	for _, address := range []string{
		"https://example.com/hooks",
		"http://localhost:8000/hooks?key=value",
		"https://[::1]:8443/hooks",
		"", "  ", "/hooks", "example.com/hooks", "https:///hooks",
		"ftp://example.com/hooks", "https://example.com/%invalid",
		"https://user:password@example.com/hooks", "https://example.com/hooks#fragment",
		"https://example.com:0/hooks", "https://example.com:65536/hooks",
		"https://example.com:abc/hooks", "https://example.com:/hooks",
	} {
		t.Run(address, func(t *testing.T) {
			create := dtos.WebhookRequestDTO{URL: address}
			createFields := create.Validate()
			update := dtos.WebhookUpdateDTO{URL: &address}
			updateFields := update.Validate()
			if !reflect.DeepEqual(updateFields["url"], createFields["url"]) {
				t.Errorf("update URL rules differ from creation: got %v, want %v", updateFields, createFields)
			}
			if update.IsActive != nil {
				t.Error("URL validation defaulted is_active")
			}
		})
	}
	address := "  https://example.com/hooks  "
	update := dtos.WebhookUpdateDTO{URL: &address}
	if fields := update.Validate(); fields != nil {
		t.Fatal(fields)
	}
	if *update.URL != "https://example.com/hooks" {
		t.Errorf("URL was not trimmed: %q", *update.URL)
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
			if fields := update.Validate(); fields != nil {
				t.Fatal(fields)
			}
			after, err := json.Marshal(update.Metadata)
			if err != nil {
				t.Fatal(err)
			}
			if update.Metadata == nil || string(before) != string(after) {
				t.Fatal("validation changed supplied metadata")
			}
			if update.URL != nil || update.IsActive != nil {
				t.Fatal("validation populated unrelated fields")
			}
		})
	}
	for _, invalid := range []any{make(chan int), math.NaN()} {
		address := "   "
		update := dtos.WebhookUpdateDTO{URL: &address, Metadata: map[string]any{"invalid": invalid}}
		fields := update.Validate()
		if len(fields["url"]) == 0 || len(fields["metadata"]) == 0 {
			t.Errorf("expected errors for both supplied fields: %v", fields)
		}
	}
}
