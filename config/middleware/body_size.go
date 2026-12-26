package middleware

import (
	"log/slog"
	"net/http"

	"webhook-delivery-engine/config"
	"webhook-delivery-engine/includes"
)

func LimitRequestBody(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.ContentLength > maxBytes {
			status, body := config.RequestBodyErrorResponse(&http.MaxBytesError{Limit: maxBytes}, "")
			if err := includes.EncodeResponse(response, status, body); err != nil {
				slog.Error("Failed to send response", "error", err)
			}
			return
		}

		request.Body = http.MaxBytesReader(response, request.Body, maxBytes)
		next.ServeHTTP(response, request)
	})
}
