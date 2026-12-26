package config

import (
	"errors"
	"fmt"
	"net/http"

	"webhook-delivery-engine/includes"
)

func RequestBodyErrorResponse(err error, message string) (int, includes.APIResponseWrapper) {
	status := http.StatusBadRequest
	body := includes.APIResponseWrapper{
		Code:    includes.CodeBadRequest,
		Message: message,
	}
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		status = http.StatusRequestEntityTooLarge
		body.Code = includes.CodeRequestBodyTooLarge
		body.Message = fmt.Sprintf("Request body must not exceed %d bytes.", sizeError.Limit)
	}
	return status, body
}
