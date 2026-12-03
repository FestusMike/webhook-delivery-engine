package routers

import(
	"net/http"
	"encoding/json"
	"log/slog"
)

func HealthCheck(response http.ResponseWriter, _ *http.Request) {
    response.Header().Set("Content-Type", "application/json")

	data := map[string]string{
        "status":  "ok",
        "message": "The server is running just fine",
    }
    encoder := json.NewEncoder(response)

	encoder.SetIndent("", "  ")

	err := encoder.Encode(data)
    
	if err != nil {
        slog.Error("Failed to write JSON response", "error", err)
    }
}