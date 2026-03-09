package currency

import "fmt"

// Code represents an ISO 4217 currency code supported by Helix Pay.
type Code struct {
	code     string
	decimals int
	symbol   string
}

// String returns the three-letter ISO 4217 code (e.g. "USD").
func (c Code) String() string { return c.code }

// Decimals returns the number of decimal places for this currency's
// smallest unit (e.g. 2 for USD cents, 0 for JPY).
func (c Code) Decimals() int { return c.decimals }

// Symbol returns the currency symbol (e.g. "$" for USD).
func (c Code) Symbol() string { return c.symbol }

// FormatAmount formats an integer amount in the currency's smallest unit
// as a human-readable string (e.g. 2500 USD → "$25.00").
func (c Code) FormatAmount(amount int64) string {
	if c.decimals == 0 {
		return fmt.Sprintf("%s%d", c.symbol, amount)
	}
	divisor := int64(1)
	for range c.decimals {
		divisor *= 10
	}
	whole := amount / divisor
	fraction := amount % divisor
	return fmt.Sprintf("%s%d.%0*d", c.symbol, whole, c.decimals, fraction)
}

// Supported currency codes. Helix Pay supports a limited set of currencies.
var (
	USD = Code{code: "USD", decimals: 2, symbol: "$"}
	EUR = Code{code: "EUR", decimals: 2, symbol: "€"}
	GBP = Code{code: "GBP", decimals: 2, symbol: "£"}
	JPY = Code{code: "JPY", decimals: 0, symbol: "¥"}
	AUD = Code{code: "AUD", decimals: 2, symbol: "A$"}
	CAD = Code{code: "CAD", decimals: 2, symbol: "C$"}
)

// ParseCode converts a string to a currency Code. Returns an empty Code
// for unrecognised values.
func ParseCode(s string) Code {
	switch s {
	case "USD":
		return USD
	case "EUR":
		return EUR
	case "GBP":
		return GBP
	case "JPY":
		return JPY
	case "AUD":
		return AUD
	case "CAD":
		return CAD
	default:
		return Code{}
	}
}
