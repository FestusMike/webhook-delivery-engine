package dtos

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type WebhookRequestDTO struct {
	URL      string         `json:"url"`
	Metadata map[string]any `json:"metadata"`
	IsActive *bool          `json:"is_active"`
}

func (wr *WebhookRequestDTO) SetActiveByDefault() {
	if wr.IsActive == nil {
		active := true
		wr.IsActive = &active
	}
}

func (wr *WebhookRequestDTO) Validate() map[string][]string {
	wr.SetActiveByDefault()
	wr.URL = strings.TrimSpace(wr.URL)
	fields := map[string][]string{}

	if messages := validateWebhookURL(wr.URL); len(messages) > 0 {
		fields["url"] = messages
	}

	if _, err := json.Marshal(wr.Metadata); err != nil {
		fields["metadata"] = []string{"Metadata must contain valid JSON values."}
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

type WebhookResponseDTO struct {
	ID        int64          `json:"id"`
	URL       string         `json:"url"`
	Metadata  map[string]any `json:"metadata"`
	IsActive  bool           `json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type WebhookUpdateDTO struct {
	URL      *string        `json:"url"`
	Metadata map[string]any `json:"metadata"`
	IsActive *bool          `json:"is_active"`
}

func (wu *WebhookUpdateDTO) Validate() map[string][]string {
	fields := map[string][]string{}
	if wu.URL != nil {
		*wu.URL = strings.TrimSpace(*wu.URL)
		if messages := validateWebhookURL(*wu.URL); len(messages) > 0 {
			fields["url"] = messages
		}
	}
	if _, err := json.Marshal(wu.Metadata); err != nil {
		fields["metadata"] = []string{"Metadata must contain valid JSON values."}
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func validateWebhookURL(address string) []string {
	if address == "" {
		return []string{"URL is required."}
	}
	parsed, err := url.Parse(address)
	if err != nil {
		return []string{"Enter a valid URL."}
	}
	var messages []string
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		messages = append(messages, "URL must be an absolute HTTP or HTTPS address with a host.")
	}
	if parsed.User != nil {
		messages = append(messages, "URL must not contain embedded credentials.")
	}
	if strings.Contains(address, "#") {
		messages = append(messages, "URL must not contain a fragment.")
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			messages = append(messages, "URL port must be between 1 and 65535.")
		}
	} else if strings.HasSuffix(parsed.Host, ":") {
		messages = append(messages, "URL port must not be empty.")
	}
	return messages
}
