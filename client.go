package helixpay

import (
	"fmt"
	"net/http"

	"github.com/helix-acme-corp-demo/helix-pay-go/charges"
	"github.com/helix-acme-corp-demo/helix-pay-go/customers"
	"github.com/helix-acme-corp-demo/helix-pay-go/webhooks"
)

// Environment represents a Helix Pay deployment environment.
type Environment struct {
	name    string
	baseURL string
}

// Sandbox is the testing environment. No real money is moved.
var Sandbox = Environment{name: "sandbox", baseURL: "https://sandbox.helixpay.io/v1"}

// Production is the live environment. Real money is moved.
var Production = Environment{name: "production", baseURL: "https://api.helixpay.io/v1"}

// Name returns the environment name.
func (e Environment) Name() string { return e.name }

// BaseURL returns the API base URL for this environment.
func (e Environment) BaseURL() string { return e.baseURL }

// Client is the top-level Helix Pay API client. Create one using Dial.
// Client provides access to all Helix Pay services through its fields.
type Client struct {
	Charges   *charges.Service
	Customers *customers.Service
	Webhooks  *webhooks.Verifier

	config *clientConfig
	http   *http.Client
}

// Dial creates a new Helix Pay client. The apiKey is your merchant API key
// (starts with "hpk_"). Use functional options to configure the client.
//
//	client, err := helixpay.Dial("hpk_live_abc123",
//	    helixpay.WithEnvironment(helixpay.Production),
//	    helixpay.WithMerchantID("merch_456"),
//	)
func Dial(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	cfg := &clientConfig{
		apiKey:      apiKey,
		environment: Sandbox,
		httpClient:  http.DefaultClient,
	}

	for _, opt := range opts {
		opt.apply(cfg)
	}

	if cfg.merchantID == "" {
		return nil, ErrMissingMerchantID
	}

	transport := &authenticatedTransport{
		apiKey:    cfg.apiKey,
		merchant:  cfg.merchantID,
		transport: cfg.httpClient.Transport,
	}
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   cfg.httpClient.Timeout,
	}

	baseURL := cfg.environment.BaseURL()

	return &Client{
		Charges:   charges.NewService(httpClient, baseURL),
		Customers: customers.NewService(httpClient, baseURL),
		Webhooks:  webhooks.NewVerifier(cfg.webhookSecret),
		config:    cfg,
		http:      httpClient,
	}, nil
}

type clientConfig struct {
	apiKey        string
	merchantID    string
	environment   Environment
	httpClient    *http.Client
	webhookSecret string
}

type authenticatedTransport struct {
	apiKey    string
	merchant  string
	transport http.RoundTripper
}

func (t *authenticatedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", fmt.Sprintf("Bearer %s", t.apiKey))
	clone.Header.Set("X-Helix-Merchant", t.merchant)
	clone.Header.Set("X-Helix-Version", "2024-03-01")

	rt := t.transport
	if rt == nil {
		rt = http.DefaultTransport
	}
	return rt.RoundTrip(clone)
}
