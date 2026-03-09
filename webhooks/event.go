package webhooks

import (
	"encoding/json"
	"fmt"
	"time"
)

// EventType identifies the kind of webhook event.
type EventType struct {
	slug string
}

// String returns the machine-readable event type slug.
func (t EventType) String() string { return t.slug }

// Supported event types. Subscribe to these in the Helix Pay dashboard.
var (
	ChargeInitiated = EventType{slug: "charge.initiated"}
	ChargeSettled   = EventType{slug: "charge.settled"}
	ChargeDeclined  = EventType{slug: "charge.declined"}
	ChargeVoided    = EventType{slug: "charge.voided"}
	ChargeRefunded  = EventType{slug: "charge.refunded"}
	CustomerCreated = EventType{slug: "customer.created"}
)

// ParseEventType converts a string to an EventType.
func ParseEventType(s string) EventType {
	switch s {
	case "charge.initiated":
		return ChargeInitiated
	case "charge.settled":
		return ChargeSettled
	case "charge.declined":
		return ChargeDeclined
	case "charge.voided":
		return ChargeVoided
	case "charge.refunded":
		return ChargeRefunded
	case "customer.created":
		return CustomerCreated
	default:
		return EventType{slug: s}
	}
}

// Event is a parsed webhook event from Helix Pay. The Data field contains
// the raw JSON payload — use DataAs to unmarshal it into a typed struct.
type Event struct {
	ID        string
	Type      EventType
	Data      json.RawMessage
	CreatedAt time.Time
}

// DataAs unmarshals the event's Data payload into the provided value.
//
//	var charge charges.Charge
//	if err := event.DataAs(&charge); err != nil { ... }
func (e Event) DataAs(v interface{}) error {
	if err := json.Unmarshal(e.Data, v); err != nil {
		return fmt.Errorf("helixpay webhooks: unmarshal event data: %w", err)
	}
	return nil
}

// ParseEvent parses a raw JSON webhook body into an Event. This does NOT
// verify the signature — always call Verifier.Authenticate first.
func ParseEvent(body []byte) (Event, error) {
	var wire eventWire
	if err := json.Unmarshal(body, &wire); err != nil {
		return Event{}, fmt.Errorf("helixpay webhooks: parse event: %w", err)
	}

	ts, _ := time.Parse(time.RFC3339, wire.CreatedAt)

	return Event{
		ID:        wire.ID,
		Type:      ParseEventType(wire.Type),
		Data:      wire.Data,
		CreatedAt: ts,
	}, nil
}

type eventWire struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Data      json.RawMessage `json:"data"`
	CreatedAt string          `json:"created_at"`
}
