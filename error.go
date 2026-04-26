package deepseek

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// APIError describes a non-2xx DeepSeek API response.
type APIError struct {
	StatusCode int
	Status     string
	Header     http.Header
	Body       []byte
	Message    string
}

// Error returns a readable summary of the API error.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}

	if e.Message != "" {
		return fmt.Sprintf("deepseek api error: %s (%d)", e.Message, e.StatusCode)
	}

	if e.Status != "" {
		return fmt.Sprintf("deepseek api error: %s", e.Status)
	}

	return fmt.Sprintf("deepseek api error: status %d", e.StatusCode)
}

func newAPIError(response *http.Response) error {
	body, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		return fmt.Errorf("read error response: %w", readErr)
	}

	return &APIError{
		StatusCode: response.StatusCode,
		Status:     response.Status,
		Header:     response.Header.Clone(),
		Body:       body,
		Message:    parseAPIErrorMessage(body),
	}
}

func parseAPIErrorMessage(body []byte) string {
	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
		Detail  string `json:"detail"`
	}

	if err := json.Unmarshal(body, &payload); err == nil {
		switch {
		case strings.TrimSpace(payload.Error.Message) != "":
			return strings.TrimSpace(payload.Error.Message)
		case strings.TrimSpace(payload.Message) != "":
			return strings.TrimSpace(payload.Message)
		case strings.TrimSpace(payload.Detail) != "":
			return strings.TrimSpace(payload.Detail)
		}
	}

	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return ""
	}

	return trimmed
}
