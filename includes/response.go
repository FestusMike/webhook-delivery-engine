package includes

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// EncodeResponse validates the response code and prepares JSON before sending
// headers. Validation or encoding failures send a generic 500 response and
// return the original error for the caller to log.
// Call this before writing headers or body; do not send another response on error.
func EncodeResponse(response http.ResponseWriter, status int, body APIResponseWrapper) error {
	var encoded []byte
	var responseErr error
	if !body.Code.IsValid() {
		responseErr = fmt.Errorf("unregistered response code %q", body.Code)
	} else {
		encoded, responseErr = json.MarshalIndent(body, "", "  ")
	}
	if responseErr != nil {
		status = http.StatusInternalServerError
		fallback := APIResponseWrapper{
			Success: false,
			Code:    CodeInternalServerError,
			Message: "An unexpected error occurred.",
		}
		// These fixed fields contain only JSON-safe values.
		encoded, _ = json.MarshalIndent(fallback, "", "  ")
	}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	if _, err := response.Write(append(encoded, '\n')); err != nil {
		return err
	}
	return responseErr
}
