package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webhook-delivery-engine/config"
	"webhook-delivery-engine/config/middleware"
	"webhook-delivery-engine/includes"
)

func TestRequestBodyLimit(t *testing.T) {
	const limit = 64
	for _, unknownLength := range []bool{false, true} {
		for _, size := range []int{0, limit - 1, limit, limit + 1} {
			name := "known"
			if unknownLength {
				name = "unknown"
			}
			t.Run(name+"/"+strings.Repeat("x", size), func(t *testing.T) {
				called := false
				next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					called = true
					data, err := io.ReadAll(r.Body)
					if len(data) > limit {
						t.Errorf("handler read %d bytes, limit is %d", len(data), limit)
					}
					if err != nil {
						status, body := config.RequestBodyErrorResponse(err, "Unable to read request body.")
						if err := includes.EncodeResponse(w, status, body); err != nil {
							t.Error(err)
						}
						return
					}
					w.WriteHeader(http.StatusNoContent)
				})
				request := httptest.NewRequest("POST", "/future-api", strings.NewReader(strings.Repeat("x", size)))
				if unknownLength {
					request.ContentLength = -1
				}
				response := httptest.NewRecorder()
				middleware.LimitRequestBody(next, limit).ServeHTTP(response, request)
				if size <= limit {
					if response.Code != 204 || !called || response.Body.Len() != 0 {
						t.Fatalf("expected request to pass: status=%d called=%v", response.Code, called)
					}
					return
				}
				if !unknownLength && called {
					t.Error("known oversized request reached the handler")
				}
				if response.Code != 413 {
					t.Fatalf("expected 413, got %d: %s", response.Code, response.Body.String())
				}
				var body map[string]any
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body["success"] != false || body["code"] != "REQUEST_BODY_TOO_LARGE" || body["data"] != nil || body["errors"] != nil || body["message"] != "Request body must not exceed 64 bytes." {
					t.Errorf("unexpected response envelope: %v", body)
				}
			})
		}
	}
}
