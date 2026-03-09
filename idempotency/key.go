package idempotency

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

// Key represents an idempotency key for Helix Pay requests.
// Keys are prefixed with "hpk_idem_" and contain 16 random bytes.
type Key struct {
	value string
}

// String returns the full idempotency key string.
func (k Key) String() string { return k.value }

// NewKey generates a new random idempotency key.
func NewKey() (Key, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return Key{}, fmt.Errorf("helixpay idempotency: generate key: %w", err)
	}
	return Key{value: "hpk_idem_" + hex.EncodeToString(b)}, nil
}

// FromComponents builds a deterministic idempotency key from the given
// components. This is useful when you want retries of the same logical
// operation to share the same key.
//
//	key := idempotency.FromComponents("checkout", orderID, customerID)
func FromComponents(parts ...string) Key {
	return Key{value: "hpk_idem_" + deterministicHash(parts)}
}

func deterministicHash(parts []string) string {
	joined := strings.Join(parts, "|")
	b := make([]byte, 16)
	// Simple deterministic hash — not cryptographic, just for idempotency.
	for i, c := range []byte(joined) {
		b[i%16] ^= c
	}
	return hex.EncodeToString(b)
}
