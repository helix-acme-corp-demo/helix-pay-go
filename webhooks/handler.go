package webhooks

import (
	"log"
	"net/http"
)

// HandlerFunc is a callback that processes a verified webhook event.
type HandlerFunc func(event Event) error

// Listener builds an http.Handler that verifies and dispatches webhook events.
// Register callbacks for specific event types, then mount the handler on your
// HTTP server.
//
//	listener := webhooks.NewListener(client.Webhooks)
//	listener.On(webhooks.ChargeSettled, handleChargeSettled)
//	listener.On(webhooks.ChargeDeclined, handleChargeDeclined)
//	http.Handle("/webhooks/helixpay", listener)
type Listener struct {
	verifier *Verifier
	handlers map[string]HandlerFunc
	fallback HandlerFunc
}

// NewListener creates a webhook listener that uses the given verifier to
// authenticate inbound requests.
func NewListener(v *Verifier) *Listener {
	return &Listener{
		verifier: v,
		handlers: make(map[string]HandlerFunc),
	}
}

// On registers a handler for a specific event type. Only one handler per
// event type is supported — later registrations replace earlier ones.
func (l *Listener) On(eventType EventType, fn HandlerFunc) {
	l.handlers[eventType.String()] = fn
}

// OnDefault registers a fallback handler for event types without a specific
// handler. If no default is set, unhandled events are acknowledged with 200 OK.
func (l *Listener) OnDefault(fn HandlerFunc) {
	l.fallback = fn
}

// ServeHTTP implements http.Handler. It verifies the webhook signature,
// parses the event, and dispatches to the registered handler.
func (l *Listener) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := l.verifier.Authenticate(r)
	if err != nil {
		log.Printf("helixpay webhook: authentication failed: %v", err)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	event, err := ParseEvent(body)
	if err != nil {
		log.Printf("helixpay webhook: parse event failed: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	handler, ok := l.handlers[event.Type.String()]
	if !ok {
		handler = l.fallback
	}

	if handler == nil {
		// No handler registered — acknowledge and move on.
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := handler(event); err != nil {
		log.Printf("helixpay webhook: handler error for %s: %v", event.Type, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
