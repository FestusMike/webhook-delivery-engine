package handlers

import (
	"log/slog"
	"net/http"

	"webhook-delivery-engine/dtos"
	"webhook-delivery-engine/includes"
)

func HealthCheck(response http.ResponseWriter, _ *http.Request) {
	body := includes.APIResponseWrapper{
		Success: true,
		Code:    includes.CodeHealthCheckPassed,
		Message: "Our systems are running just fine",
		Data:    dtos.HealthCheckResponse{Status: "ok"},
	}

	if err := includes.EncodeResponse(response, http.StatusOK, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}
