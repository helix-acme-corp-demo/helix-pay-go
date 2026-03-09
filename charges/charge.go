package charges

import (
	"errors"
	"time"

	"github.com/helix-acme-corp-demo/helix-pay-go/currency"
)

// Charge represents a payment charge in Helix Pay.
type Charge struct {
	ID             string
	CustomerID     string
	Amount         int64
	Currency       currency.Code
	Status         Status
	IdempotencyKey string
	Metadata       map[string]string
	CreatedAt      time.Time
	SettledAt      time.Time
}

// Builder constructs a charge request. Use NewBuilder to start.
//
//	req, err := charges.NewBuilder("cust_123", 2500, currency.USD).
//	    WithIdempotencyKey(key).
//	    WithMetadata("order_id", "ord_789").
//	    Build()
type Builder struct {
	customerID     string
	amount         int64
	currency       currency.Code
	idempotencyKey string
	metadata       map[string]string
	errs           []error
}

// NewBuilder starts building a charge request. Amount is in the currency's
// smallest unit (e.g. cents for USD). Currency must be a valid currency.Code.
func NewBuilder(customerID string, amount int64, cur currency.Code) *Builder {
	b := &Builder{
		customerID: customerID,
		amount:     amount,
		currency:   cur,
		metadata:   make(map[string]string),
	}
	if customerID == "" {
		b.errs = append(b.errs, errors.New("customer id is required"))
	}
	if amount <= 0 {
		b.errs = append(b.errs, errors.New("amount must be positive"))
	}
	return b
}

// WithIdempotencyKey attaches an idempotency key to the charge. Helix Pay
// deduplicates charges with the same key within a 24-hour window.
func (b *Builder) WithIdempotencyKey(key string) *Builder {
	b.idempotencyKey = key
	return b
}

// WithMetadata attaches a key-value pair to the charge. Metadata is stored
// with the charge and returned in webhooks. Maximum 20 keys.
func (b *Builder) WithMetadata(key, value string) *Builder {
	if len(b.metadata) >= 20 {
		b.errs = append(b.errs, errors.New("metadata limited to 20 keys"))
		return b
	}
	b.metadata[key] = value
	return b
}

// Request is the validated, immutable charge request produced by Builder.Build.
type Request struct {
	CustomerID     string
	Amount         int64
	Currency       currency.Code
	IdempotencyKey string
	Metadata       map[string]string
}

// Build validates the builder state and returns an immutable Request.
// Returns an error if any required fields are missing or invalid.
func (b *Builder) Build() (Request, error) {
	if len(b.errs) > 0 {
		return Request{}, errors.Join(b.errs...)
	}

	meta := make(map[string]string, len(b.metadata))
	for k, v := range b.metadata {
		meta[k] = v
	}

	return Request{
		CustomerID:     b.customerID,
		Amount:         b.amount,
		Currency:       b.currency,
		IdempotencyKey: b.idempotencyKey,
		Metadata:       meta,
	}, nil
}
