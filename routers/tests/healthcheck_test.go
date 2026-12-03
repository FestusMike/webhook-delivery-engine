package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"webhook-delivery-engine/routers"
)

func TestHealthCheck(t *testing.T) {
	response := httptest.NewRecorder()

	routers.HealthCheck(response, nil)

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, response.Code)
	}

	var body struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response JSON: %v", err)
	}

	if body.Status != "ok" {
		t.Errorf("expected status %q, got %q", "ok", body.Status)
	}

	expectedMessage := "The server is running just fine"
	if body.Message != expectedMessage {
		t.Errorf("expected message %q, got %q",
			expectedMessage, body.Message)
	}
}