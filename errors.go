package helixpay

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by the SDK. Use errors.Is to check.
var (
	// ErrMissingAPIKey is returned when Dial is called with an empty API key.
	ErrMissingAPIKey = errors.New("helixpay: api key is required (starts with hpk_)")

	// ErrMissingMerchantID is returned when Dial is called without WithMerchantID.
	ErrMissingMerchantID = errors.New("helixpay: merchant id is required (use WithMerchantID)")

	// ErrUnauthorized indicates the API key was rejected.
	ErrUnauthorized = errors.New("helixpay: unauthorized — check your api key and merchant id")

	// ErrRateLimited indicates the request was throttled. Retry after the
	// duration in the Retry-After header.
	ErrRateLimited = errors.New("helixpay: rate limited — retry after backoff")

	// ErrIdempotencyConflict indicates a request with the same idempotency key
	// was already processed with different parameters.
	ErrIdempotencyConflict = errors.New("helixpay: idempotency conflict — same key, different params")
)

// APIError is returned when the Helix Pay API responds with a non-2xx status.
// It preserves the status code and the machine-readable error code from the
// response body.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("helixpay: api error %d [%s] %s (request_id=%s)", e.StatusCode, e.Code, e.Message, e.RequestID)
}

// Unwrap maps well-known API error codes to sentinel errors so callers
// can use errors.Is for common cases.
func (e *APIError) Unwrap() error {
	switch e.Code {
	case "unauthorized":
		return ErrUnauthorized
	case "rate_limited":
		return ErrRateLimited
	case "idempotency_conflict":
		return ErrIdempotencyConflict
	default:
		return nil
	}
}

// ChargeDeclinedError is returned when a charge is declined by the issuer.
// It includes a machine-readable decline code for programmatic handling.
type ChargeDeclinedError struct {
	ChargeID    string
	DeclineCode string
	Message     string
}

func (e *ChargeDeclinedError) Error() string {
	return fmt.Sprintf("helixpay: charge %s declined [%s] %s", e.ChargeID, e.DeclineCode, e.Message)
}

// WebhookVerificationError is returned when a webhook signature cannot be
// verified. The caller should respond with HTTP 401 and discard the payload.
type WebhookVerificationError struct {
	Reason string
}

func (e *WebhookVerificationError) Error() string {
	return fmt.Sprintf("helixpay: webhook verification failed — %s", e.Reason)
}
