package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"webhook-delivery-engine/config/middleware"
)

func TestWebhookRequestBodyLimit(t *testing.T) {
	const limit = 128
	handler := middleware.LimitRequestBody(webhookTestMux(nil), limit)
	for _, method := range []string{"POST", "PATCH"} {
		path := "/v1/webhooks"
		if method == "PATCH" {
			path += "/1"
		}
		for _, unknownLength := range []bool{false, true} {
			for _, payload := range []string{
				`{"metadata":{"large":"` + strings.Repeat("x", limit*2) + `"}}`,
				`{}` + strings.Repeat(" ", limit*2),
			} {
				request := httptest.NewRequest(method, path, strings.NewReader(payload))
				if unknownLength {
					request.ContentLength = -1
				}
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, request)
				body := readWebhookResponse(t, response)
				if response.Code != 413 || body["code"] != "REQUEST_BODY_TOO_LARGE" || body["success"] != false {
					t.Errorf("method=%s unknownLength=%v: status=%d body=%v", method, unknownLength, response.Code, body)
				}
			}
		}
	}
}
