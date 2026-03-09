package testutil

import (
	"context"
	"sync"

	"github.com/helix-acme-corp-demo/helix-pay-go/charges"
	"github.com/helix-acme-corp-demo/helix-pay-go/currency"
	"github.com/helix-acme-corp-demo/helix-pay-go/customers"
	"github.com/helix-acme-corp-demo/helix-pay-go/webhooks"
)

// FakeCharges is an in-memory fake of the charges service for testing.
// It records initiated charges and lets you control the outcome.
type FakeCharges struct {
	mu       sync.Mutex
	charges  map[string]charges.Charge
	nextID   int
	outcome  charges.Status
}

// NewFakeCharges creates a FakeCharges that settles all charges by default.
func NewFakeCharges() *FakeCharges {
	return &FakeCharges{
		charges: make(map[string]charges.Charge),
		outcome: charges.Settled,
	}
}

// SetOutcome controls the status assigned to new charges.
func (f *FakeCharges) SetOutcome(status charges.Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.outcome = status
}

// Initiate records a charge and returns it with the configured outcome status.
func (f *FakeCharges) Initiate(_ context.Context, req charges.Request) (charges.Charge, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	c := charges.Charge{
		ID:             chargeID(f.nextID),
		CustomerID:     req.CustomerID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Status:         f.outcome,
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       req.Metadata,
	}
	f.charges[c.ID] = c
	return c, nil
}

// Fetch returns a previously initiated charge.
func (f *FakeCharges) Fetch(_ context.Context, chargeID string) (charges.Charge, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.charges[chargeID]
	if !ok {
		return charges.Charge{}, &notFoundError{resource: "charge", id: chargeID}
	}
	return c, nil
}

// Initiated returns all charges that were initiated.
func (f *FakeCharges) Initiated() []charges.Charge {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make([]charges.Charge, 0, len(f.charges))
	for _, c := range f.charges {
		result = append(result, c)
	}
	return result
}

// FakeCustomers is an in-memory fake of the customers service.
type FakeCustomers struct {
	mu        sync.Mutex
	customers map[string]customers.Customer
	byEmail   map[string]string
	nextID    int
}

// NewFakeCustomers creates an empty FakeCustomers.
func NewFakeCustomers() *FakeCustomers {
	return &FakeCustomers{
		customers: make(map[string]customers.Customer),
		byEmail:   make(map[string]string),
	}
}

// Register creates a customer or returns an existing one if the email matches.
func (f *FakeCustomers) Register(_ context.Context, reg customers.Registration) (customers.Customer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if id, ok := f.byEmail[reg.Email]; ok {
		return f.customers[id], nil
	}

	f.nextID++
	c := customers.Customer{
		ID:       customerID(f.nextID),
		Email:    reg.Email,
		Name:     reg.Name,
		Metadata: reg.Metadata,
	}
	f.customers[c.ID] = c
	f.byEmail[c.Email] = c.ID
	return c, nil
}

// Lookup retrieves a customer by ID.
func (f *FakeCustomers) Lookup(_ context.Context, customerID string) (customers.Customer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.customers[customerID]
	if !ok {
		return customers.Customer{}, &notFoundError{resource: "customer", id: customerID}
	}
	return c, nil
}

// FindByEmail searches for a customer by email.
func (f *FakeCustomers) FindByEmail(_ context.Context, email string) (customers.Customer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[email]
	if !ok {
		return customers.Customer{}, &notFoundError{resource: "customer", id: email}
	}
	return f.customers[id], nil
}

// FakeEvent builds a webhook Event for testing without real signatures.
func FakeEvent(eventType webhooks.EventType, data []byte) webhooks.Event {
	return webhooks.Event{
		ID:   "evt_fake_001",
		Type: eventType,
		Data: data,
	}
}

// SampleCharge returns a Charge populated with realistic test data.
func SampleCharge() charges.Charge {
	return charges.Charge{
		ID:             "chrg_test_001",
		CustomerID:     "cust_test_001",
		Amount:         2500,
		Currency:       currency.USD,
		Status:         charges.Settled,
		IdempotencyKey: "hpk_idem_test001",
		Metadata:       map[string]string{"order_id": "ord_test_001"},
	}
}

// --- helpers ---

func chargeID(n int) string {
	return "chrg_fake_" + itoa(n)
}

func customerID(n int) string {
	return "cust_fake_" + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

type notFoundError struct {
	resource string
	id       string
}

func (e *notFoundError) Error() string {
	return "helixpay testutil: " + e.resource + " not found: " + e.id
}
