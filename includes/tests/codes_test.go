package tests

import (
	"testing"

	"webhook-delivery-engine/includes"
)

func TestResponseCodeIsValid(t *testing.T) {
	for _, code := range []includes.ResponseCode{
		includes.CodeSuccess,
		includes.CodeCreated,
		includes.CodeAccepted,
		includes.CodeRetrieved,
		includes.CodeUpdated,
		includes.CodeDeleted,
		includes.CodeHealthCheckPassed,
		includes.CodeBadRequest,
		includes.CodeRequestBodyTooLarge,
		includes.CodeValidationError,
		includes.CodeNotFound,
		includes.CodeConflict,
		includes.CodeUnauthorized,
		includes.CodeForbidden,
		includes.CodeMethodNotAllowed,
		includes.CodeTooManyRequests,
		includes.CodeInternalServerError,
	} {
		if !code.IsValid() {
			t.Errorf("registered code %q rejected", code)
		}
	}
	for _, code := range []includes.ResponseCode{"", "UNREGISTERED_CODE", "success", "SUCCESS "} {
		if code.IsValid() {
			t.Errorf("unregistered code %q accepted", code)
		}
	}
}
