package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/config/testutil"
	"webhook-delivery-engine/handlers"
)

func TestWebhookRUDRejectsInvalidRequests(t *testing.T) {
	handler := webhookTestMux(nil)
	for _, id := range []string{"0", "-1", "abc", "1.5", "9223372036854775808"} {
		for _, method := range []string{"GET", "PATCH", "DELETE"} {
			t.Run(method+" ID "+id, func(t *testing.T) {
				response := webhookRequest(handler, method, "/v1/webhooks/"+id, `{}`)
				body := readWebhookResponse(t, response)
				if response.Code != 422 || body["code"] != "VALIDATION_ERROR" || body["success"] != false || body["data"] != nil {
					t.Fatalf("unexpected response: status=%d body=%v", response.Code, body)
				}
				validationErrors := body["errors"].(map[string]any)
				if validationErrors["id"] == nil {
					t.Errorf("expected ID validation error, got %v", validationErrors)
				}
			})
		}
	}
	for _, payload := range []string{
		"", `null`, `[]`, `{"metadata":`, `{"metadata":[]}`, `{"is_active":"false"}`,
		`{"url":"https://example.com/new"}`, `{"url":null}`, `{"unknown":true}`, `{} {}`, `{} garbage`,
	} {
		t.Run("PATCH "+payload, func(t *testing.T) {
			response := webhookRequest(handler, "PATCH", "/v1/webhooks/1", payload)
			body := readWebhookResponse(t, response)
			if response.Code != 400 || body["code"] != "BAD_REQUEST" || body["success"] != false || body["data"] != nil {
				t.Fatalf("unexpected response: status=%d body=%v", response.Code, body)
			}
		})
	}
	for _, query := range []string{
		"page=0", "page=-1", "page=text", "page=1.5", "page=", "page=9223372036854775807",
		"page_size=-1", "page_size=text", "page_size=1.5", "page_size=", "page_size=9223372036854775808",
	} {
		t.Run("GET list "+query, func(t *testing.T) {
			response := webhookRequest(handler, "GET", "/v1/webhooks?"+query, "")
			body := readWebhookResponse(t, response)
			if response.Code != 422 || body["code"] != "VALIDATION_ERROR" || body["success"] != false || body["data"] != nil {
				t.Fatalf("unexpected response: status=%d body=%v", response.Code, body)
			}
			field := strings.Split(query, "=")[0]
			if body["errors"].(map[string]any)[field] == nil {
				t.Errorf("missing validation error for %s", field)
			}
		})
	}
}

func TestWebhookRUDWithPostgres(t *testing.T) {
	pool := testutil.NewTestPool(t)
	handler := webhookTestMux(pool)

	t.Run("empty collection", func(t *testing.T) {
		for _, page := range []int{1, 5} {
			response := webhookRequest(handler, "GET", fmt.Sprintf("/v1/webhooks?page=%d", page), "")
			body := readWebhookResponse(t, response)
			data, ok := body["data"].([]any)
			if response.Code != 200 || body["code"] != "RETRIEVED" || !ok || len(data) != 0 {
				t.Fatalf("expected an empty JSON array: status=%d body=%v", response.Code, body)
			}
			pagination := body["meta"].(map[string]any)["pagination"].(map[string]any)
			if pagination["page"] != float64(page) || pagination["total_items"] != float64(0) || pagination["total_pages"] != float64(0) || pagination["has_next"] != false || pagination["has_previous"] != false {
				t.Errorf("unexpected empty pagination: %v", pagination)
			}
		}
	})

	ids := make([]int64, 3)
	var original map[string]any
	for i := range ids {
		payload := fmt.Sprintf(`{"url":"https://example.com/rud/%d","metadata":{"team":"billing","remove_me":true}}`, i)
		response := webhookRequest(handler, "POST", "/v1/webhooks", payload)
		body := readWebhookResponse(t, response)
		if response.Code != 201 {
			t.Fatalf("create fixture failed: %v", body)
		}
		data := body["data"].(map[string]any)
		ids[i] = int64(data["id"].(float64))
		if i == 0 {
			original = data
		}
	}
	target := fmt.Sprintf("/v1/webhooks/%d", ids[0])

	t.Run("pagination and ordering", func(t *testing.T) {
		for _, tt := range []struct {
			query          string
			page, size     int
			pages          int
			ids            []int64
			next, previous bool
		}{
			{"", 1, 20, 1, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page_size=0", 1, 20, 1, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page_size=200", 1, 100, 1, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page=1&page_size=2&total_items=999", 1, 2, 2, []int64{ids[2], ids[1]}, true, false},
			{"?page=2&page_size=2", 2, 2, 2, []int64{ids[0]}, false, true},
			{"?page=10&page_size=2", 10, 2, 2, []int64{}, false, true},
		} {
			response := webhookRequest(handler, "GET", "/v1/webhooks"+tt.query, "")
			body := readWebhookResponse(t, response)
			if response.Code != 200 || body["success"] != true || body["errors"] != nil {
				t.Fatalf("list failed: status=%d body=%v", response.Code, body)
			}
			data := body["data"].([]any)
			gotIDs := make([]int64, 0, len(data))
			for _, item := range data {
				gotIDs = append(gotIDs, int64(item.(map[string]any)["id"].(float64)))
			}
			if !reflect.DeepEqual(gotIDs, tt.ids) {
				t.Errorf("query %s: IDs=%v, want %v", tt.query, gotIDs, tt.ids)
			}
			wantPagination := map[string]any{
				"page": float64(tt.page), "page_size": float64(tt.size), "total_items": float64(3),
				"total_pages": float64(tt.pages), "has_next": tt.next, "has_previous": tt.previous,
			}
			pagination := body["meta"].(map[string]any)["pagination"]
			if !reflect.DeepEqual(pagination, wantPagination) {
				t.Errorf("query %s: pagination=%v, want %v", tt.query, pagination, wantPagination)
			}
		}
	})

	t.Run("retrieve", func(t *testing.T) {
		response := webhookRequest(handler, "GET", target, "")
		body := readWebhookResponse(t, response)
		if response.Code != 200 || body["code"] != "RETRIEVED" || !reflect.DeepEqual(body["data"], original) {
			t.Fatalf("unexpected retrieved webhook: status=%d body=%v", response.Code, body)
		}
	})

	t.Run("patch semantics and persistence", func(t *testing.T) {
		previous := original
		for _, tt := range []struct {
			payload  string
			active   bool
			metadata map[string]any
			noChange bool
		}{
			{`{}`, true, map[string]any{"team": "billing", "remove_me": true}, true},
			{`{"metadata":null,"is_active":null}`, true, map[string]any{"team": "billing", "remove_me": true}, true},
			{`{"is_active":false}`, false, map[string]any{"team": "billing", "remove_me": true}, false},
			{`{"metadata":{"team":"sales"}}`, false, map[string]any{"team": "sales"}, false},
			{`{"metadata":{}}`, false, map[string]any{}, false},
			{`{"is_active":true}`, true, map[string]any{}, false},
		} {
			response := webhookRequest(handler, "PATCH", target, tt.payload)
			body := readWebhookResponse(t, response)
			if response.Code != 200 || body["code"] != "UPDATED" || body["success"] != true || body["errors"] != nil {
				t.Fatalf("patch failed: status=%d body=%v", response.Code, body)
			}
			data := body["data"].(map[string]any)
			if data["url"] != original["url"] || data["created_at"] != original["created_at"] || data["is_active"] != tt.active || !reflect.DeepEqual(data["metadata"], tt.metadata) {
				t.Fatalf("payload %s: unexpected updated webhook %v", tt.payload, data)
			}
			if tt.noChange && data["updated_at"] != previous["updated_at"] {
				t.Error("a no-change patch changed updated_at")
			}
			if !tt.noChange && data["updated_at"] == previous["updated_at"] {
				t.Error("an update did not advance updated_at")
			}
			stored := readWebhookResponse(t, webhookRequest(handler, "GET", target, ""))
			if !reflect.DeepEqual(stored["data"], data) {
				t.Errorf("patch response differs from persisted record: %v", stored)
			}
			previous = data
		}
	})

	t.Run("missing records", func(t *testing.T) {
		for _, tt := range []struct{ method, payload string }{
			{"GET", ""}, {"PATCH", `{}`}, {"PATCH", `{"is_active":false}`}, {"DELETE", ""},
		} {
			response := webhookRequest(handler, tt.method, "/v1/webhooks/9223372036854775807", tt.payload)
			body := readWebhookResponse(t, response)
			if response.Code != 404 || body["code"] != "NOT_FOUND" || body["success"] != false || body["data"] != nil {
				t.Errorf("expected missing webhook: method=%s status=%d body=%v", tt.method, response.Code, body)
			}
		}
	})

	t.Run("delete", func(t *testing.T) {
		response := webhookRequest(handler, "DELETE", target, "")
		if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
			t.Fatalf("expected an empty 204 response: status=%d body=%q", response.Code, response.Body.String())
		}
		if got := response.Header().Get("Content-Type"); got != "" {
			t.Errorf("expected no Content-Type for an empty response, got %q", got)
		}
		for _, method := range []string{"GET", "DELETE"} {
			response := webhookRequest(handler, method, target, "")
			body := readWebhookResponse(t, response)
			if response.Code != 404 {
				t.Errorf("deleted webhook still available: method=%s body=%v", method, body)
			}
		}
	})

	t.Run("delete referenced webhook", func(t *testing.T) {
		ctx := context.Background()
		var eventID int64
		err := pool.QueryRow(ctx, `INSERT INTO events (type, reference, data) VALUES ('test.created', 'delete-restrict-test', '{}') RETURNING id`).Scan(&eventID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO deliveries (event_id, webhook_id, max_attempts) VALUES ($1, $2, 3)`, eventID, ids[1]); err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("/v1/webhooks/%d", ids[1])
		response := webhookRequest(handler, "DELETE", path, "")
		body := readWebhookResponse(t, response)
		if response.Code != 409 || body["code"] != "CONFLICT" || body["success"] != false || body["data"] != nil {
			t.Fatalf("expected deletion conflict: status=%d body=%v", response.Code, body)
		}
		if response := webhookRequest(handler, "GET", path, ""); response.Code != 200 {
			t.Error("referenced webhook was deleted")
		}
		if response := webhookRequest(handler, "PATCH", path, `{"is_active":false}`); response.Code != 200 {
			t.Error("referenced webhook cannot be deactivated")
		}
	})

	t.Run("database failures", func(t *testing.T) {
		if _, err := pool.Exec(context.Background(), "DROP TABLE webhooks CASCADE"); err != nil {
			t.Fatal(err)
		}
		for _, tt := range []struct{ method, path, payload string }{
			{"GET", "/v1/webhooks", ""}, {"GET", target, ""},
			{"PATCH", target, `{"is_active":false}`}, {"DELETE", target, ""},
		} {
			response := webhookRequest(handler, tt.method, tt.path, tt.payload)
			body := readWebhookResponse(t, response)
			if response.Code != 500 || body["code"] != "INTERNAL_SERVER_ERROR" || body["message"] != "An unexpected error occurred." || body["data"] != nil || body["success"] != false {
				t.Errorf("unexpected database failure response: status=%d body=%v", response.Code, body)
			}
		}
	})
}

func webhookTestMux(pool *pgxpool.Pool) http.Handler {
	main := http.NewServeMux()
	v1 := http.NewServeMux()
	v1.HandleFunc("POST /webhooks", func(w http.ResponseWriter, r *http.Request) { handlers.CreateWebhook(w, r, pool) })
	v1.HandleFunc("GET /webhooks", func(w http.ResponseWriter, r *http.Request) { handlers.ListWebhooks(w, r, pool) })
	v1.HandleFunc("GET /webhooks/{id}", func(w http.ResponseWriter, r *http.Request) { handlers.GetWebhook(w, r, pool) })
	v1.HandleFunc("PATCH /webhooks/{id}", func(w http.ResponseWriter, r *http.Request) { handlers.UpdateWebhook(w, r, pool) })
	v1.HandleFunc("DELETE /webhooks/{id}", func(w http.ResponseWriter, r *http.Request) { handlers.DeleteWebhook(w, r, pool) })
	main.Handle("/v1/", http.StripPrefix("/v1", v1))
	return main
}

func webhookRequest(handler http.Handler, method, target, payload string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, strings.NewReader(payload))
	handler.ServeHTTP(response, request)
	return response
}
