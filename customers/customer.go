package customers

import "time"

// Customer represents a Helix Pay customer record. Customers are identified
// by a merchant-scoped ID (prefixed "cust_").
type Customer struct {
	ID        string
	Email     string
	Name      string
	Metadata  map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Registration holds the fields required to register a new customer.
// Use NewRegistration to create one.
type Registration struct {
	Email    string
	Name     string
	Metadata map[string]string
}

// NewRegistration creates a customer registration. Email is required.
func NewRegistration(email string, name string) Registration {
	return Registration{
		Email:    email,
		Name:     name,
		Metadata: make(map[string]string),
	}
}

// Tag attaches a metadata key-value pair to the registration.
func (r Registration) Tag(key, value string) Registration {
	r.Metadata[key] = value
	return r
}
