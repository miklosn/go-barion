package barion

import (
	"fmt"
	"strings"
)

// APIError is returned when Barion rejects a request. Errors is empty when
// the response carried no Barion error list.
type APIError struct {
	StatusCode int
	Errors     []ErrorDetail
}

// ErrorDetail is one entry of Barion's error list. The AuthData and EndPoint
// fields of the API are left out on purpose: they can echo the POS key.
type ErrorDetail struct {
	ErrorCode   string
	Title       string
	Description string
	HappenedAt  Time
}

func (e *APIError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("barion: HTTP %d", e.StatusCode)
	}
	details := make([]string, len(e.Errors))
	for i, detail := range e.Errors {
		details[i] = detail.ErrorCode + ": " + detail.Description
	}
	return fmt.Sprintf("barion: HTTP %d: %s", e.StatusCode, strings.Join(details, "; "))
}
