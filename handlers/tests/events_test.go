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

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/config/middleware"
	"webhook-delivery-engine/config/testutil"
	"webhook-delivery-engine/dtos"
	"webhook-delivery-engine/enums"
	"webhook-delivery-engine/handlers"
	"webhook-delivery-engine/models"
	"webhook-delivery-engine/services"
)

func TestEventsRejectInvalidRequests(t *testing.T) {
	handler := eventTestMux(nil)
	for _, tt := range []struct {
		name, payload string
		status        int
		field         string
	}{
		{"empty body", "", 400, ""},
		{"malformed JSON", `{"type":`, 400, ""},
		{"null body", `null`, 400, ""},
		{"array body", `[]`, 400, ""},
		{"wrong type", `{"type":3}`, 400, ""},
		{"wrong reference", `{"reference":true}`, 400, ""},
		{"client status", `{"type":"order.created","reference":"r1","data":{},"status":"PROCESSED"}`, 400, ""},
		{"unknown field", `{"unexpected":true}`, 400, ""},
		{"multiple values", `{} {}`, 400, ""},
		{"trailing null", `{} null`, 400, ""},
		{"trailing garbage", `{} garbage`, 400, ""},
		{"missing type", `{"reference":"r1","data":{}}`, 422, "type"},
		{"blank reference", `{"type":"order.created","reference":" ","data":{}}`, 422, "reference"},
		{"missing data", `{"type":"order.created","reference":"r1"}`, 422, "data"},
		{"null data", `{"type":"order.created","reference":"r1","data":null}`, 422, "data"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response, body := eventRequest(t, handler, "POST", "/v1/events", tt.payload)
			code := "BAD_REQUEST"
			if tt.status == 422 {
				code = "VALIDATION_ERROR"
			}
			if response.Code != tt.status || body["code"] != code || body["success"] != false || body["data"] != nil {
				t.Fatalf("unexpected response: status=%d body=%v", response.Code, body)
			}
			if tt.field != "" && body["errors"].(map[string]any)[tt.field] == nil {
				t.Errorf("missing field error for %s: %v", tt.field, body)
			}
		})
	}
	for _, id := range []string{"0", "-1", "abc", "1.5", "9223372036854775808"} {
		response, body := eventRequest(t, handler, "GET", "/v1/events/"+id, "")
		if response.Code != 422 || body["errors"].(map[string]any)["id"] == nil {
			t.Errorf("invalid ID %s: status=%d body=%v", id, response.Code, body)
		}
	}
	for _, query := range []string{"page=0", "page=text", "page=9223372036854775807", "page_size=-1", "page_size=", "page_size=9223372036854775808"} {
		response, body := eventRequest(t, handler, "GET", "/v1/events?"+query, "")
		if response.Code != 422 || body["code"] != "VALIDATION_ERROR" {
			t.Errorf("invalid pagination %s: status=%d body=%v", query, response.Code, body)
		}
	}
}

func TestEventRequestBodyLimit(t *testing.T) {
	const limit = 128
	handler := middleware.LimitRequestBody(eventTestMux(nil), limit)
	for _, unknownLength := range []bool{false, true} {
		for _, payload := range []string{
			`{"type":"order.created","reference":"r1","data":{"large":"` + strings.Repeat("x", limit*2) + `"}}`,
			`{}` + strings.Repeat(" ", limit*2),
		} {
			request := httptest.NewRequest("POST", "/v1/events", strings.NewReader(payload))
			if unknownLength {
				request.ContentLength = -1
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			var body struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if response.Code != 413 || body.Code != "REQUEST_BODY_TOO_LARGE" {
				t.Errorf("unknownLength=%v: status=%d body=%s", unknownLength, response.Code, response.Body.String())
			}
		}
	}
}

func TestEventsWithPostgres(t *testing.T) {
	pool := testutil.NewTestPool(t)
	handler := eventTestMux(pool)
	ctx := context.Background()

	t.Run("empty collection", func(t *testing.T) {
		response, body := eventRequest(t, handler, "GET", "/v1/events", "")
		if response.Code != 200 || !reflect.DeepEqual(body["data"], []any{}) {
			t.Fatalf("expected an empty JSON array: status=%d body=%v", response.Code, body)
		}
		pagination := body["meta"].(map[string]any)["pagination"].(map[string]any)
		if pagination["total_items"] != float64(0) || pagination["total_pages"] != float64(0) {
			t.Errorf("unexpected empty pagination: %v", pagination)
		}
	})

	t.Run("unsupported JSONB values", func(t *testing.T) {
		for _, tt := range []struct{ name, data string }{
			{"null character in value", `{"note":"\u0000"}`},
			{"null character in key", `{"\u0000":"value"}`},
			{"unpaired high surrogate", `{"note":"\ud800"}`},
			{"unpaired low surrogate", `{"note":"\udc00"}`},
			{"number outside supported range", `{"amount":1e1000000}`},
		} {
			t.Run(tt.name, func(t *testing.T) {
				payload := fmt.Sprintf(`{"type":"test.created","reference":"invalid-jsonb","data":%s}`, tt.data)
				response, body := eventRequest(t, handler, "POST", "/v1/events", payload)
				if response.Code != 422 || body["code"] != "VALIDATION_ERROR" || body["success"] != false || body["data"] != nil {
					t.Fatalf("expected a data validation error: status=%d body=%v", response.Code, body)
				}
				validationErrors, ok := body["errors"].(map[string]any)
				if !ok || !reflect.DeepEqual(validationErrors["data"], []any{"Data contains unsupported Unicode characters or a number outside the supported range."}) {
					t.Errorf("unexpected data errors: %v", body["errors"])
				}
			})
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("invalid data persisted an event: count=%d", count)
		}
	})

	ids := make([]int64, 3)
	var first map[string]any
	for i, dataJSON := range []string{`{"amount":9007199254740993,"nested":[true,null,"hello"],"literal":"\\u0000","unicode":"\ud83d\ude00"}`, `[]`, `false`} {
		payload := fmt.Sprintf(`{"type":"  order.created  ","reference":"  event-%d  ","data":%s}`, i, dataJSON)
		response, body := eventRequest(t, handler, "POST", "/v1/events", payload)
		if response.Code != 202 || body["success"] != true || body["code"] != "ACCEPTED" || body["errors"] != nil {
			t.Fatalf("creation failed: status=%d body=%v", response.Code, body)
		}
		data := body["data"].(map[string]any)
		if len(data) != 8 || data["status"] != "PENDING" || data["processed_at"] != nil || data["type"] != "order.created" || data["reference"] != fmt.Sprintf("event-%d", i) {
			t.Fatalf("unexpected event response: %v", data)
		}
		var envelope struct {
			Data dtos.EventResponseDTO `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		created := envelope.Data
		ids[i] = created.ID
		if created.ID <= 0 || created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
			t.Fatalf("missing generated values: %+v", created)
		}
		if i == 0 {
			first = data
			if !strings.Contains(string(created.Data), "9007199254740993") {
				t.Errorf("JSON number lost precision: %s", created.Data)
			}
		}
		var storedType, storedReference, storedStatus string
		var matches bool
		if err := pool.QueryRow(ctx, `SELECT type, reference, status, data = $2::jsonb AND processed_at IS NULL AND last_error IS NULL FROM events WHERE id = $1`, created.ID, dataJSON).Scan(&storedType, &storedReference, &storedStatus, &matches); err != nil {
			t.Fatal(err)
		}
		if storedType != created.Type || storedReference != created.Reference || storedStatus != "PENDING" || !matches {
			t.Fatalf("event did not persist correctly: type=%s reference=%s status=%s matches=%v", storedType, storedReference, storedStatus, matches)
		}
	}

	t.Run("duplicate reference", func(t *testing.T) {
		response, body := eventRequest(t, handler, "POST", "/v1/events", `{"type":"different.type","reference":" event-0 ","data":{"replacement":true}}`)
		if response.Code != 409 || body["code"] != "CONFLICT" || body["success"] != false || body["data"] != nil {
			t.Fatalf("expected a reference conflict: status=%d body=%v", response.Code, body)
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM events").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 3 {
			t.Fatalf("duplicate request inserted a row: count=%d", count)
		}
	})

	t.Run("retrieve", func(t *testing.T) {
		response, body := eventRequest(t, handler, "GET", fmt.Sprintf("/v1/events/%d", ids[0]), "")
		if response.Code != 200 || body["code"] != "RETRIEVED" || !reflect.DeepEqual(body["data"], first) {
			t.Fatalf("retrieved event differs from created event: status=%d body=%v", response.Code, body)
		}
	})

	t.Run("pagination", func(t *testing.T) {
		for _, tt := range []struct {
			query          string
			page, size     int
			ids            []int64
			next, previous bool
		}{
			{"", 1, 20, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page_size=0", 1, 20, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page_size=200", 1, 100, []int64{ids[2], ids[1], ids[0]}, false, false},
			{"?page_size=2&total_items=999", 1, 2, []int64{ids[2], ids[1]}, true, false},
			{"?page=2&page_size=2", 2, 2, []int64{ids[0]}, false, true},
			{"?page=10&page_size=2", 10, 2, []int64{}, false, true},
		} {
			response, body := eventRequest(t, handler, "GET", "/v1/events"+tt.query, "")
			if response.Code != 200 || body["success"] != true || body["code"] != "RETRIEVED" {
				t.Fatalf("list failed: status=%d body=%v", response.Code, body)
			}
			gotIDs := []int64{}
			for _, item := range body["data"].([]any) {
				gotIDs = append(gotIDs, int64(item.(map[string]any)["id"].(float64)))
			}
			pages := 1
			if tt.size == 2 {
				pages = 2
			}
			wantPagination := map[string]any{
				"page": float64(tt.page), "page_size": float64(tt.size), "total_items": float64(3),
				"total_pages": float64(pages), "has_next": tt.next, "has_previous": tt.previous,
			}
			if !reflect.DeepEqual(gotIDs, tt.ids) || !reflect.DeepEqual(body["meta"].(map[string]any)["pagination"], wantPagination) {
				t.Errorf("query=%s unexpected list: %v", tt.query, body)
			}
		}
	})

	t.Run("missing record", func(t *testing.T) {
		response, body := eventRequest(t, handler, "GET", "/v1/events/9223372036854775807", "")
		if response.Code != 404 || body["code"] != "NOT_FOUND" || body["success"] != false || body["data"] != nil {
			t.Fatalf("expected a missing event: status=%d body=%v", response.Code, body)
		}
	})

	t.Run("service controls initial status", func(t *testing.T) {
		created, err := services.CreateEvent(ctx, pool, models.Event{
			Type: "service.created", Reference: "service-ref", Data: json.RawMessage(`{}`), Status: enums.EventProcessed,
		})
		if err != nil {
			t.Fatal(err)
		}
		if created.Status != enums.EventPending {
			t.Fatalf("service accepted caller status: %s", created.Status)
		}
	})

	t.Run("database failures", func(t *testing.T) {
		// This pool belongs only to this test's generated temporary database.
		if _, err := pool.Exec(ctx, "DROP TABLE events CASCADE"); err != nil {
			t.Fatal(err)
		}
		for _, tt := range []struct{ method, path, payload string }{
			{"POST", "/v1/events", `{"type":"order.created","reference":"failure","data":{}}`},
			{"GET", "/v1/events", ""}, {"GET", fmt.Sprintf("/v1/events/%d", ids[0]), ""},
		} {
			response, body := eventRequest(t, handler, tt.method, tt.path, tt.payload)
			if response.Code != 500 || body["code"] != "INTERNAL_SERVER_ERROR" || body["message"] != "An unexpected error occurred." || body["data"] != nil || body["success"] != false {
				t.Errorf("database details leaked: status=%d body=%v", response.Code, body)
			}
		}
	})
}

func eventTestMux(pool *pgxpool.Pool) http.Handler {
	main := http.NewServeMux()
	v1 := http.NewServeMux()
	v1.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) { handlers.CreateEvent(w, r, pool) })
	v1.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) { handlers.ListEvents(w, r, pool) })
	v1.HandleFunc("GET /events/{id}", func(w http.ResponseWriter, r *http.Request) { handlers.GetEvent(w, r, pool) })
	main.Handle("/v1/", http.StripPrefix("/v1", v1))
	return main
}

func eventRequest(t *testing.T, handler http.Handler, method, path, payload string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(payload)))
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("unexpected content type: %q", contentType)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"success", "code", "message", "data", "errors"} {
		if _, ok := body[field]; !ok {
			t.Errorf("response missing %s", field)
		}
	}
	return response, body
}
