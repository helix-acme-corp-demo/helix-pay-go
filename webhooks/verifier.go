package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Verifier authenticates inbound webhook requests from Helix Pay.
// Create one via the top-level client (Client.Webhooks) or directly
// with NewVerifier.
//
// Helix Pay signs webhooks using HMAC-SHA256. The signature is sent in the
// X-HelixPay-Signature header in the format "t=<unix_ts>,v1=<hex_sig>".
//
// The tolerance window defaults to 5 minutes. Requests older than the
// tolerance are rejected to prevent replay attacks.
type Verifier struct {
	secret    string
	tolerance time.Duration
}

// NewVerifier creates a webhook verifier with the given signing secret.
// The secret is found in the Helix Pay dashboard under Developers → Webhooks.
func NewVerifier(secret string) *Verifier {
	return &Verifier{
		secret:    secret,
		tolerance: 5 * time.Minute,
	}
}

// Authenticate verifies the webhook signature on an incoming HTTP request.
// It reads the request body, verifies the HMAC signature, and checks the
// timestamp tolerance. On success it returns the raw body bytes (which you
// can then pass to ParseEvent).
//
// Usage:
//
//	body, err := client.Webhooks.Authenticate(r)
//	if err != nil {
//	    http.Error(w, "invalid signature", http.StatusUnauthorized)
//	    return
//	}
//	event, err := webhooks.ParseEvent(body)
func (v *Verifier) Authenticate(r *http.Request) ([]byte, error) {
	sig := r.Header.Get("X-HelixPay-Signature")
	if sig == "" {
		return nil, &VerificationError{Reason: "missing X-HelixPay-Signature header"}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("helixpay webhooks: read body: %w", err)
	}

	ts, signatures := parseSignatureHeader(sig)
	if ts == "" {
		return nil, &VerificationError{Reason: "malformed signature header — missing timestamp"}
	}
	if len(signatures) == 0 {
		return nil, &VerificationError{Reason: "malformed signature header — missing v1 signature"}
	}

	// Check timestamp tolerance.
	unix, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return nil, &VerificationError{Reason: "malformed signature header — invalid timestamp"}
	}
	signed := time.Unix(unix, 0)
	if time.Since(signed) > v.tolerance {
		return nil, &VerificationError{Reason: fmt.Sprintf("timestamp too old (%s ago, tolerance %s)", time.Since(signed).Round(time.Second), v.tolerance)}
	}

	// Compute expected signature: HMAC-SHA256(secret, "<timestamp>.<body>").
	expected := computeSignature(v.secret, ts, body)

	for _, candidate := range signatures {
		if hmac.Equal([]byte(expected), []byte(candidate)) {
			return body, nil
		}
	}

	return nil, &VerificationError{Reason: "signature mismatch"}
}

// VerificationError is returned when webhook authentication fails.
type VerificationError struct {
	Reason string
}

func (e *VerificationError) Error() string {
	return fmt.Sprintf("helixpay: webhook verification failed — %s", e.Reason)
}

// parseSignatureHeader splits "t=123,v1=abc,v1=def" into the timestamp and
// a slice of v1 signature hex strings.
func parseSignatureHeader(header string) (string, []string) {
	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts = kv[1]
		case "v1":
			sigs = append(sigs, kv[1])
		}
	}
	return ts, sigs
}

func computeSignature(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
