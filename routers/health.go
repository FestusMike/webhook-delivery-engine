package routers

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

	status := http.StatusOK
	if !body.Code.IsValid() {
		slog.Error("Invalid response code", "code", body.Code)
		body = includes.APIResponseWrapper{
			Success: false,
			Code:    includes.CodeInternalServerError,
			Message: "An unexpected error occurred.",
		}
		status = http.StatusInternalServerError
	}

	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}
