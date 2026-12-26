package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"webhook-delivery-engine/config/testutil"
	"webhook-delivery-engine/dtos"
	"webhook-delivery-engine/handlers"
)

func TestCreateWebhookRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"empty body", "", 400, "BAD_REQUEST"},
		{"malformed JSON", `{"url":`, 400, "BAD_REQUEST"},
		{"null body", `null`, 400, "BAD_REQUEST"},
		{"array body", `[]`, 400, "BAD_REQUEST"},
		{"unknown field", `{"url":"https://example.com/hook","unexpected":true}`, 400, "BAD_REQUEST"},
		{"wrong active type", `{"url":"https://example.com/hook","is_active":"true"}`, 400, "BAD_REQUEST"},
		{"wrong metadata type", `{"url":"https://example.com/hook","metadata":[]}`, 400, "BAD_REQUEST"},
		{"multiple objects", `{"url":"https://example.com/hook"} {}`, 400, "BAD_REQUEST"},
		{"trailing garbage", `{"url":"https://example.com/hook"} invalid`, 400, "BAD_REQUEST"},
		{"missing URL", `{}`, 422, "VALIDATION_ERROR"},
		{"invalid URL", `{"url":"not-a-url"}`, 422, "VALIDATION_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(tt.body))
			// Invalid input must be rejected before accessing a database pool.
			handlers.CreateWebhook(response, request, nil)
			body := readWebhookResponse(t, response)
			if response.Code != tt.status || body["code"] != tt.code || body["success"] != false {
				t.Fatalf("unexpected response: status=%d body=%v", response.Code, body)
			}
			if body["data"] != nil {
				t.Errorf("error response should have null data, got %v", body["data"])
			}
			if tt.status == 422 {
				validationErrors, ok := body["errors"].(map[string]any)
				if !ok || validationErrors["url"] == nil {
					t.Errorf("expected URL validation errors, got %v", body["errors"])
				}
			}
		})
	}
}

func TestCreateWebhookWithPostgres(t *testing.T) {
	pool := testutil.NewTestPool(t)
	tests := []struct {
		name     string
		fields   string
		active   bool
		metadata map[string]any
	}{
		{"defaults", "", true, nil},
		{"null optionals", `,"metadata":null,"is_active":null`, true, nil},
		{"inactive", `,"is_active":false`, false, nil},
		{"empty metadata", `,"metadata":{}`, true, map[string]any{}},
		{"populated metadata", `,"metadata":{"team":"billing","retry":3},"is_active":true`, true, map[string]any{"team": "billing", "retry": float64(3)}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("https://example.com/hook/%d", i)
			payload := fmt.Sprintf(`{"url":"  %s  "%s}`, url, tt.fields)
			request := httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(payload))
			response := httptest.NewRecorder()
			handlers.CreateWebhook(response, request, pool)
			body := readWebhookResponse(t, response)
			if response.Code != http.StatusCreated || body["code"] != "CREATED" || body["success"] != true || body["errors"] != nil {
				t.Fatalf("unexpected creation response: status=%d body=%v", response.Code, body)
			}
			data, ok := body["data"].(map[string]any)
			if !ok || len(data) != 6 {
				t.Fatalf("expected the six response DTO fields, got %v", body["data"])
			}
			var envelope struct {
				Data dtos.WebhookResponseDTO `json:"data"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			created := envelope.Data
			if created.ID <= 0 || created.URL != url || created.IsActive != tt.active || !reflect.DeepEqual(created.Metadata, tt.metadata) {
				t.Fatalf("unexpected created webhook: %+v", created)
			}
			if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
				t.Fatal("expected database-generated timestamps")
			}

			var stored dtos.WebhookResponseDTO
			err := pool.QueryRow(context.Background(), `SELECT url, metadata, is_active, created_at, updated_at FROM webhooks WHERE id = $1`, created.ID).Scan(
				&stored.URL, &stored.Metadata, &stored.IsActive, &stored.CreatedAt, &stored.UpdatedAt,
			)
			if err != nil {
				t.Fatal(err)
			}
			stored.ID = created.ID
			if !reflect.DeepEqual(stored.Metadata, created.Metadata) || stored.URL != created.URL || stored.IsActive != created.IsActive || !stored.CreatedAt.Equal(created.CreatedAt) || !stored.UpdatedAt.Equal(created.UpdatedAt) {
				t.Errorf("response does not match stored webhook: stored=%+v response=%+v", stored, created)
			}

			// This also checks that inactive registrations still reserve their URLs.
			duplicate := httptest.NewRecorder()
			handlers.CreateWebhook(duplicate, httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(payload)), pool)
			conflict := readWebhookResponse(t, duplicate)
			if duplicate.Code != http.StatusConflict || conflict["code"] != "CONFLICT" || conflict["data"] != nil || conflict["success"] != false {
				t.Fatalf("expected a URL conflict, got status=%d body=%v", duplicate.Code, conflict)
			}
			var count int
			if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM webhooks WHERE url = $1`, url).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Errorf("duplicate request inserted another record: count=%d", count)
			}
		})
	}

	t.Run("database failure", func(t *testing.T) {
		// Remove the table only from this test's temporary database.
		if _, err := pool.Exec(context.Background(), "DROP TABLE webhooks CASCADE"); err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		handlers.CreateWebhook(response, httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(`{"url":"https://example.com/failure"}`)), pool)
		body := readWebhookResponse(t, response)
		if response.Code != 500 || body["code"] != "INTERNAL_SERVER_ERROR" || body["message"] != "An unexpected error occurred." || body["data"] != nil || body["success"] != false {
			t.Fatalf("expected a generic database error response, got status=%d body=%v", response.Code, body)
		}
	})
}

func readWebhookResponse(t *testing.T, response *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("unexpected Content-Type: %q", got)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	for _, key := range []string{"success", "code", "message", "data", "errors"} {
		if _, ok := body[key]; !ok {
			t.Errorf("response is missing %q", key)
		}
	}
	return body
}
