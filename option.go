package helixpay

import "net/http"

// Option configures the Helix Pay client. Pass options to Dial.
type Option interface {
	apply(cfg *clientConfig)
}

type optionFunc struct {
	fn func(cfg *clientConfig)
}

func (o *optionFunc) apply(cfg *clientConfig) { o.fn(cfg) }

// WithEnvironment sets the target environment. Defaults to Sandbox.
func WithEnvironment(env Environment) Option {
	return &optionFunc{fn: func(cfg *clientConfig) {
		cfg.environment = env
	}}
}

// WithMerchantID sets the merchant identifier for all requests.
// This is required — Dial returns an error if it is not set.
func WithMerchantID(id string) Option {
	return &optionFunc{fn: func(cfg *clientConfig) {
		cfg.merchantID = id
	}}
}

// WithHTTPClient overrides the default HTTP client used for API requests.
func WithHTTPClient(c *http.Client) Option {
	return &optionFunc{fn: func(cfg *clientConfig) {
		cfg.httpClient = c
	}}
}

// WithWebhookSecret sets the shared secret used to verify inbound webhooks.
// You can find this in the Helix Pay dashboard under Developers → Webhooks.
func WithWebhookSecret(secret string) Option {
	return &optionFunc{fn: func(cfg *clientConfig) {
		cfg.webhookSecret = secret
	}}
}
