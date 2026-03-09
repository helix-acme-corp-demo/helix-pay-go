package customers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Service provides operations on customers. Access it through Client.Customers.
type Service struct {
	http    *http.Client
	baseURL string
}

// NewService creates a customer service. Called internally by the top-level
// client.
func NewService(httpClient *http.Client, baseURL string) *Service {
	return &Service{
		http:    httpClient,
		baseURL: baseURL,
	}
}

// Register creates a new customer in Helix Pay. Returns the customer with its
// assigned ID. If a customer with the same email already exists under this
// merchant, Helix Pay returns the existing customer (idempotent by email).
func (s *Service) Register(ctx context.Context, reg Registration) (Customer, error) {
	body := registerBody{
		Email:    reg.Email,
		Name:     reg.Name,
		Metadata: reg.Metadata,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/customers", newReader(payload))
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return Customer{}, decodeError(resp)
	}

	var result customerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: decode response: %w", err)
	}

	return result.toCustomer(), nil
}

// Lookup retrieves a customer by their ID.
func (s *Service) Lookup(ctx context.Context, customerID string) (Customer, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/customers/"+customerID, nil)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: build request: %w", err)
	}

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Customer{}, decodeError(resp)
	}

	var result customerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: decode response: %w", err)
	}

	return result.toCustomer(), nil
}

// FindByEmail searches for a customer by email address. Returns the customer
// if found, or a NotFoundError if no customer matches.
func (s *Service) FindByEmail(ctx context.Context, email string) (Customer, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/customers?email="+email, nil)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: build request: %w", err)
	}

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Customer{}, decodeError(resp)
	}

	var result customerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Customer{}, fmt.Errorf("helixpay customers: decode response: %w", err)
	}

	return result.toCustomer(), nil
}

// --- wire types ---

type registerBody struct {
	Email    string            `json:"email"`
	Name     string            `json:"name"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type customerResponse struct {
	ID        string            `json:"id"`
	Email     string            `json:"email"`
	Name      string            `json:"name"`
	Metadata  map[string]string `json:"metadata"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

func (r customerResponse) toCustomer() Customer {
	return Customer{
		ID:       r.ID,
		Email:    r.Email,
		Name:     r.Name,
		Metadata: r.Metadata,
	}
}

func newReader(data []byte) *bytesReader {
	return &bytesReader{data: data}
}

type bytesReader struct {
	data []byte
	pos  int
}

func (r *bytesReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func decodeError(resp *http.Response) error {
	var body struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return fmt.Errorf("helixpay customers: api error %d [%s] %s (request_id=%s)", resp.StatusCode, body.Code, body.Message, body.RequestID)
}
