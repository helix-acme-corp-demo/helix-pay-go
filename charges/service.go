package charges

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/helix-acme-corp-demo/helix-pay-go/currency"
)

// Service provides operations on charges. Access it through Client.Charges.
type Service struct {
	http    *http.Client
	baseURL string
}

// NewService creates a charge service. This is called internally by the
// top-level client — you should not need to call it directly.
func NewService(httpClient *http.Client, baseURL string) *Service {
	return &Service{
		http:    httpClient,
		baseURL: baseURL,
	}
}

// Initiate submits a charge request to Helix Pay. The charge enters Pending
// status and is processed asynchronously. Use webhooks or Poll to track the
// outcome.
//
// Note: This method is called Initiate, not Create. Charges in Helix Pay are
// asynchronous — Initiate starts the process, Settle is called by the system
// when funds are captured.
func (s *Service) Initiate(ctx context.Context, req Request) (Charge, error) {
	body := initiateBody{
		CustomerID:     req.CustomerID,
		Amount:         req.Amount,
		Currency:       req.Currency.String(),
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       req.Metadata,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/charges", jsonReader(payload))
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return Charge{}, decodeError(resp)
	}

	var result chargeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: decode response: %w", err)
	}

	return result.toCharge(), nil
}

// Fetch retrieves a charge by its ID.
func (s *Service) Fetch(ctx context.Context, chargeID string) (Charge, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/charges/"+chargeID, nil)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: build request: %w", err)
	}

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Charge{}, decodeError(resp)
	}

	var result chargeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: decode response: %w", err)
	}

	return result.toCharge(), nil
}

// Void cancels a pending charge before it settles. Returns ErrChargeNotVoidable
// if the charge has already settled or been voided.
func (s *Service) Void(ctx context.Context, chargeID string) (Charge, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/charges/"+chargeID+"/void", nil)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: build request: %w", err)
	}

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Charge{}, decodeError(resp)
	}

	var result chargeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: decode response: %w", err)
	}

	return result.toCharge(), nil
}

// Refund initiates a refund for a settled charge. Amount is in the currency's
// smallest unit. Pass 0 to refund the full amount.
func (s *Service) Refund(ctx context.Context, chargeID string, amount int64) (Charge, error) {
	body := refundBody{Amount: amount}
	payload, err := json.Marshal(body)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/charges/"+chargeID+"/refund", jsonReader(payload))
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Charge{}, decodeError(resp)
	}

	var result chargeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Charge{}, fmt.Errorf("helixpay charges: decode response: %w", err)
	}

	return result.toCharge(), nil
}

// --- wire types ---

type initiateBody struct {
	CustomerID     string            `json:"customer_id"`
	Amount         int64             `json:"amount"`
	Currency       string            `json:"currency"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

type refundBody struct {
	Amount int64 `json:"amount,omitempty"`
}

type chargeResponse struct {
	ID             string            `json:"id"`
	CustomerID     string            `json:"customer_id"`
	Amount         int64             `json:"amount"`
	Currency       string            `json:"currency"`
	Status         string            `json:"status"`
	IdempotencyKey string            `json:"idempotency_key"`
	Metadata       map[string]string `json:"metadata"`
	CreatedAt      string            `json:"created_at"`
	SettledAt      string            `json:"settled_at,omitempty"`
}

func (r chargeResponse) toCharge() Charge {
	return Charge{
		ID:             r.ID,
		CustomerID:     r.CustomerID,
		Amount:         r.Amount,
		Currency:       parseCurrency(r.Currency),
		Status:         ParseStatus(r.Status),
		IdempotencyKey: r.IdempotencyKey,
		Metadata:       r.Metadata,
	}
}

func jsonReader(data []byte) *bytesReader {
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
	return &apiError{
		statusCode: resp.StatusCode,
		code:       body.Code,
		message:    body.Message,
		requestID:  body.RequestID,
	}
}

type apiError struct {
	statusCode int
	code       string
	message    string
	requestID  string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("helixpay charges: api error %d [%s] %s (request_id=%s)", e.statusCode, e.code, e.message, e.requestID)
}

func parseCurrency(s string) currency.Code {
	// Avoid circular import — defer to the currency package.
	// This is intentionally a thin wrapper.
	return currency.ParseCode(s)
}
