package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"webhook-delivery-engine/handlers"
)

func TestHealthCheck(t *testing.T) {
	response := httptest.NewRecorder()

	handlers.HealthCheck(response, nil)

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, response.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response JSON: %v", err)
	}

	want := map[string]any{
		"success": true,
		"code":    "HEALTH_CHECK_PASSED",
		"message": "Our systems are running just fine",
		"data":    map[string]any{"status": "ok"},
		"errors":  nil,
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("unexpected response envelope: got %#v, want %#v", body, want)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("unexpected Content-Type: %q", got)
	}
}
