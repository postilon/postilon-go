package postilon

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// ErrMissingAPIKey is returned by every call of a client made without an API key.
var ErrMissingAPIKey = errors.New("postilon: an API key is required (ps_live_… or ps_test_…)")

// Error is an error answered by the Postilon API: {"error": {"code", "message"}} with an HTTP
// status. See https://postilon.com/docs/errors for the codes. Network failures are not
// wrapped: they are the error the http.Client returned.
type Error struct {
	// Status is the HTTP status, such as 403.
	Status int
	// Code is the error code, such as domain_not_verified; http_error when the body was not
	// a Postilon error.
	Code    string
	Message string
	// RateLimitReset is set for 429 rate_limit_exceeded: when the rate limit window resets, in
	// Unix seconds (the X-RateLimit-Reset header). Retry after this time. Otherwise 0.
	RateLimitReset int64
}

func (e *Error) Error() string {
	return fmt.Sprintf("postilon: %d %s: %s", e.Status, e.Code, e.Message)
}

// errorFromResponse builds the error for a non-2xx response from its status, headers and body.
func errorFromResponse(status int, header http.Header, body []byte) *Error {
	e := &Error{Status: status, Code: "http_error", Message: fmt.Sprintf("HTTP %d", status)}
	var parsed struct {
		Error map[string]any `json:"error"`
	}
	// A body that is not JSON (a proxy's error page, say) keeps the generic code and message.
	if json.Unmarshal(body, &parsed) == nil {
		if code, ok := parsed.Error["code"].(string); ok {
			e.Code = code
			if msg, ok := parsed.Error["message"].(string); ok && msg != "" {
				e.Message = msg
			}
		}
	}
	if status == http.StatusTooManyRequests && e.Code == "rate_limit_exceeded" {
		if n, err := strconv.ParseInt(header.Get("X-RateLimit-Reset"), 10, 64); err == nil && n > 0 {
			e.RateLimitReset = n
		}
	}
	return e
}
