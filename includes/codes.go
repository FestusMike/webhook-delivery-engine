package includes

type ResponseCode string

// Keep response codes here and use these constants when filling the wrapper.
// When adding a new code, include it in IsValid below.
const (
	CodeSuccess           ResponseCode = "SUCCESS"
	CodeCreated           ResponseCode = "CREATED"
	CodeAccepted          ResponseCode = "ACCEPTED"
	CodeRetrieved         ResponseCode = "RETRIEVED"
	CodeUpdated           ResponseCode = "UPDATED"
	CodeDeleted           ResponseCode = "DELETED"
	CodeHealthCheckPassed ResponseCode = "HEALTH_CHECK_PASSED"

	CodeBadRequest          ResponseCode = "BAD_REQUEST"
	CodeRequestBodyTooLarge ResponseCode = "REQUEST_BODY_TOO_LARGE"
	CodeValidationError     ResponseCode = "VALIDATION_ERROR"
	CodeNotFound            ResponseCode = "NOT_FOUND"
	CodeConflict            ResponseCode = "CONFLICT"
	CodeUnauthorized        ResponseCode = "UNAUTHORIZED"
	CodeForbidden           ResponseCode = "FORBIDDEN"
	CodeMethodNotAllowed    ResponseCode = "METHOD_NOT_ALLOWED"
	CodeTooManyRequests     ResponseCode = "TOO_MANY_REQUESTS"
	CodeInternalServerError ResponseCode = "INTERNAL_SERVER_ERROR"
)

func (code ResponseCode) IsValid() bool {
	switch code {
	case CodeSuccess, CodeCreated, CodeAccepted, CodeRetrieved, CodeUpdated,
		CodeDeleted, CodeHealthCheckPassed, CodeBadRequest, CodeValidationError,
		CodeNotFound, CodeConflict, CodeUnauthorized, CodeForbidden,
		CodeMethodNotAllowed, CodeTooManyRequests, CodeInternalServerError, CodeRequestBodyTooLarge:
		return true
	default:
		return false
	}
}
