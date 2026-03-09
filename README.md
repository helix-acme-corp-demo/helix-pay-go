# Helix Pay Go SDK

Official Go SDK for the [Helix Pay](https://helixpay.io) payment platform.

## Installation

```bash
go get github.com/helix-acme-corp-demo/helix-pay-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    helixpay "github.com/helix-acme-corp-demo/helix-pay-go"
    "github.com/helix-acme-corp-demo/helix-pay-go/charges"
    "github.com/helix-acme-corp-demo/helix-pay-go/currency"
    "github.com/helix-acme-corp-demo/helix-pay-go/customers"
    "github.com/helix-acme-corp-demo/helix-pay-go/idempotency"
)

func main() {
    // Create a client using functional options.
    client, err := helixpay.Dial("hpk_live_abc123",
        helixpay.WithMerchantID("merch_456"),
        helixpay.WithEnvironment(helixpay.Production),
        helixpay.WithWebhookSecret("whsec_..."),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Register a customer (idempotent by email).
    cust, err := client.Customers.Register(ctx,
        customers.NewRegistration("alice@example.com", "Alice Smith"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Build a charge request.
    key, _ := idempotency.NewKey()
    req, err := charges.NewBuilder(cust.ID, 2500, currency.USD).
        WithIdempotencyKey(key.String()).
        WithMetadata("order_id", "ord_789").
        Build()
    if err != nil {
        log.Fatal(err)
    }

    // Initiate the charge (async — listen for webhooks).
    charge, err := client.Charges.Initiate(ctx, req)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Charge %s initiated: %s\n", charge.ID, charge.Status)
}
```

## Webhook Handling

```go
package main

import (
    "fmt"
    "log"
    "net/http"

    helixpay "github.com/helix-acme-corp-demo/helix-pay-go"
    "github.com/helix-acme-corp-demo/helix-pay-go/charges"
    "github.com/helix-acme-corp-demo/helix-pay-go/webhooks"
)

func main() {
    client, err := helixpay.Dial("hpk_live_abc123",
        helixpay.WithMerchantID("merch_456"),
        helixpay.WithWebhookSecret("whsec_your_secret"),
    )
    if err != nil {
        log.Fatal(err)
    }

    listener := webhooks.NewListener(client.Webhooks)

    listener.On(webhooks.ChargeSettled, func(event webhooks.Event) error {
        var charge charges.Charge
        if err := event.DataAs(&charge); err != nil {
            return err
        }
        fmt.Printf("Charge %s settled for %d\n", charge.ID, charge.Amount)
        return nil
    })

    listener.On(webhooks.ChargeDeclined, func(event webhooks.Event) error {
        var charge charges.Charge
        if err := event.DataAs(&charge); err != nil {
            return err
        }
        fmt.Printf("Charge %s declined\n", charge.ID)
        return nil
    })

    http.Handle("/webhooks/helixpay", listener)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

## Key Concepts

### Client Initialization

Use `Dial` with functional options — not a config struct:

```go
client, err := helixpay.Dial(apiKey,
    helixpay.WithMerchantID(merchantID),       // Required
    helixpay.WithEnvironment(helixpay.Sandbox), // Defaults to Sandbox
    helixpay.WithWebhookSecret(secret),         // For webhook verification
    helixpay.WithHTTPClient(customClient),      // Optional
)
```

### Charges Use a Builder Pattern

Charges are built, not constructed directly:

```go
req, err := charges.NewBuilder(customerID, amount, currency.USD).
    WithIdempotencyKey(key.String()).
    WithMetadata("key", "value").
    Build()
```

### Naming Conventions

| Operation | Method |
|---|---|
| Create a charge | `client.Charges.Initiate(ctx, req)` |
| Get a charge | `client.Charges.Fetch(ctx, id)` |
| Cancel a charge | `client.Charges.Void(ctx, id)` |
| Refund a charge | `client.Charges.Refund(ctx, id, amount)` |
| Create a customer | `client.Customers.Register(ctx, reg)` |
| Get a customer | `client.Customers.Lookup(ctx, id)` |
| Find by email | `client.Customers.FindByEmail(ctx, email)` |

### Error Handling

Use `errors.Is` for sentinel errors:

```go
charge, err := client.Charges.Initiate(ctx, req)
if errors.Is(err, helixpay.ErrIdempotencyConflict) {
    // Same key, different params — this is a bug in your code.
}
if errors.Is(err, helixpay.ErrRateLimited) {
    // Back off and retry.
}
```

### Webhook Signature Verification

Webhooks are signed with HMAC-SHA256. The signature is in the `X-HelixPay-Signature` header:

```
X-HelixPay-Signature: t=1234567890,v1=abc123def456...
```

Always verify before processing:

```go
body, err := client.Webhooks.Authenticate(r)
if err != nil {
    http.Error(w, "unauthorized", http.StatusUnauthorized)
    return
}
event, err := webhooks.ParseEvent(body)
```

## Testing

Use the fakes in `testutil` instead of mocking:

```go
fakeCharges := testutil.NewFakeCharges()
fakeCharges.SetOutcome(charges.Declined)

charge, err := fakeCharges.Initiate(ctx, req)
// charge.Status == charges.Declined
```

## Package Structure

| Package | Description |
|---|---|
| `helixpay` (root) | Client, options, errors |
| `charges` | Charge builder, service, status types |
| `customers` | Customer registration and lookup |
| `webhooks` | Signature verification, events, listener |
| `idempotency` | Key generation (random and deterministic) |
| `currency` | Currency codes and amount formatting |
| `testutil` | Fakes for testing (no mocks!) |
