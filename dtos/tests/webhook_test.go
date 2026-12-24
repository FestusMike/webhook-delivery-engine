package tests

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"

	"webhook-delivery-engine/dtos"
)

func TestWebhookRequestDefaults(t *testing.T) {
	for _, test := range []struct {
		name, input string
		active      bool
	}{
		{"omitted", `{"url":"https://example.com/hooks"}`, true},
		{"null", `{"url":"https://example.com/hooks","is_active":null}`, true},
		{"false", `{"url":"https://example.com/hooks","is_active":false}`, false},
		{"true", `{"url":"https://example.com/hooks","is_active":true}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var request dtos.WebhookRequestDTO
			if err := json.Unmarshal([]byte(test.input), &request); err != nil {
				t.Fatal(err)
			}
			if validationErrors := request.Validate(); validationErrors != nil {
				t.Fatal(validationErrors)
			}
			if request.IsActive == nil || *request.IsActive != test.active {
				t.Fatalf("unexpected is_active: %v", request.IsActive)
			}
			if validationErrors := request.Validate(); validationErrors != nil {
				t.Fatal(validationErrors)
			}
			if *request.IsActive != test.active {
				t.Error("repeated validation changed is_active")
			}
		})
	}
}

func TestWebhookRequestURLValidation(t *testing.T) {
	for _, address := range []string{
		"https://example.com/hooks",
		"http://localhost:8000/hooks?token=abc",
		"http://127.0.0.1:8080/hooks",
		"https://[::1]:8443/hooks",
		"https://example.com/hooks%23encoded",
		"https://example.com:65535/hooks",
	} {
		t.Run(address, func(t *testing.T) {
			request := dtos.WebhookRequestDTO{URL: address}
			if validationErrors := request.Validate(); validationErrors != nil {
				t.Errorf("valid URL rejected: %v", validationErrors)
			}
		})
	}
	for _, address := range []string{
		"", "   ", "example.com/hooks", "/hooks", "//example.com/hooks",
		"ftp://example.com/hooks", "https:///hooks", "https://exa mple.com/hooks",
		"https://example.com/%invalid", "https://user:password@example.com/hooks",
		"https://example.com/hooks#fragment", "https://example.com/hooks#",
		"https://example.com:0/hooks", "https://example.com:65536/hooks",
		"https://example.com:abc/hooks", "https://example.com:/hooks",
	} {
		t.Run(address, func(t *testing.T) {
			request := dtos.WebhookRequestDTO{URL: address}
			if validationErrors := request.Validate(); len(validationErrors["url"]) == 0 {
				t.Error("expected a URL field error")
			}
		})
	}
	request := dtos.WebhookRequestDTO{URL: "  https://example.com/hooks  "}
	if validationErrors := request.Validate(); validationErrors != nil {
		t.Fatal(validationErrors)
	}
	if request.URL != "https://example.com/hooks" {
		t.Errorf("URL was not trimmed: %q", request.URL)
	}
}

func TestWebhookRequestMetadata(t *testing.T) {
	for _, input := range []string{
		`{"url":"https://example.com"}`,
		`{"url":"https://example.com","metadata":null}`,
		`{"url":"https://example.com","metadata":{}}`,
		`{"url":"https://example.com","metadata":{"team":"billing","nested":{"retries":3},"tags":["one"],"enabled":true,"empty":null}}`,
	} {
		var request dtos.WebhookRequestDTO
		if err := json.Unmarshal([]byte(input), &request); err != nil {
			t.Fatal(err)
		}
		if validationErrors := request.Validate(); validationErrors != nil {
			t.Errorf("valid metadata rejected: %v", validationErrors)
		}
	}
	for _, metadata := range []map[string]any{{"invalid": make(chan int)}, {"invalid": math.NaN()}} {
		request := dtos.WebhookRequestDTO{Metadata: metadata}
		validationErrors := request.Validate()
		if len(validationErrors["url"]) == 0 || len(validationErrors["metadata"]) == 0 {
			t.Errorf("expected errors for both fields: %v", validationErrors)
		}
	}
}

func TestWebhookRequestInvalidJSONFieldTypes(t *testing.T) {
	for _, input := range []string{
		`{"url":42}`,
		`{"metadata":[]}`,
		`{"metadata":"text"}`,
		`{"is_active":"false"}`,
		`{"is_active":0}`,
	} {
		var request dtos.WebhookRequestDTO
		if err := json.Unmarshal([]byte(input), &request); err == nil {
			t.Errorf("accepted invalid JSON field type: %s", input)
		}
	}
	for _, input := range []string{`{}`, `{"url":null}`} {
		var request dtos.WebhookRequestDTO
		if err := json.Unmarshal([]byte(input), &request); err != nil {
			t.Fatal(err)
		}
		if validationErrors := request.Validate(); len(validationErrors["url"]) == 0 {
			t.Error("missing or null URL must fail validation")
		}
	}
}

func TestWebhookResponseJSON(t *testing.T) {
	body := dtos.WebhookResponseDTO{
		ID:        7,
		URL:       "https://example.com/hooks",
		Metadata:  map[string]any{"team": "billing"},
		IsActive:  false,
		CreatedAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC),
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":7,"url":"https://example.com/hooks","metadata":{"team":"billing"},"is_active":false,"created_at":"2026-12-22T10:00:00Z","updated_at":"2026-12-22T11:00:00Z"}`
	var gotJSON, wantJSON any
	if err := json.Unmarshal(encoded, &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("got %s, want %s", encoded, want)
	}
}
