package errors

import (
	"errors"
	"log/slog"
	"net/http"

	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/services"
)

func EventErrorResponse(err error) (int, includes.APIResponseWrapper) {
	status := http.StatusInternalServerError
	body := includes.APIResponseWrapper{
		Code:    includes.CodeInternalServerError,
		Message: "An unexpected error occurred.",
	}
	switch {
	case errors.Is(err, services.ErrEventNotFound):
		status = http.StatusNotFound
		body.Code = includes.CodeNotFound
		body.Message = "Event not found."
	case errors.Is(err, services.ErrEventReferenceExists):
		status = http.StatusConflict
		body.Code = includes.CodeConflict
		body.Message = "An event with this reference already exists."
	case errors.Is(err, services.ErrEventDataInvalid):
		status = http.StatusUnprocessableEntity
		body.Code = includes.CodeValidationError
		body.Message = "Please correct the invalid fields."
		body.Errors = map[string][]string{
			"data": {"Data contains unsupported Unicode characters or a number outside the supported range."},
		}
	default:
		slog.Error("Event operation failed", "error", err)
	}
	return status, body
}
