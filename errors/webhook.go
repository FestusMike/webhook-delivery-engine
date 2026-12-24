package errors

import (
	"errors"
	"log/slog"
	"net/http"
	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/services"
)

func WebhookErrorResponse(err error) (int, includes.APIResponseWrapper) {
	status := http.StatusInternalServerError
	body := includes.APIResponseWrapper{
		Code:    includes.CodeInternalServerError,
		Message: "An unexpected error occurred.",
	}
	switch {
	case errors.Is(err, services.ErrWebhookNotFound):
		status = http.StatusNotFound
		body.Code = includes.CodeNotFound
		body.Message = "Webhook not found."
	case errors.Is(err, services.ErrWebhookURLExists):
		status = http.StatusConflict
		body.Code = includes.CodeConflict
		body.Message = "A webhook with this URL already exists."
	case errors.Is(err, services.ErrWebhookInUse):
		status = http.StatusConflict
		body.Code = includes.CodeConflict
		body.Message = "This webhook has deliveries and cannot be deleted. You can deactivate it instead."
	default:
		slog.Error("Webhook operation failed", "error", err)
	}
	return status, body
}
