package helpers

import (
	"net/http"
	"strconv"
)

func WebhookID(request *http.Request) (int64, map[string][]string) {
	id, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, map[string][]string{"id": {"Webhook ID must be a positive integer."}}
	}
	return id, nil
}
