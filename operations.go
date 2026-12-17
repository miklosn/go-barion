package barion

import (
	"context"
	"net/http"

	"github.com/shopspring/decimal"
)

type TransactionToFinish struct {
	TransactionID     string `json:"TransactionId"`
	Total             decimal.Decimal
	Comment           string                     `json:",omitempty"`
	PayeeTransactions []PayeeTransactionToFinish `json:",omitempty"`
	Items             []Item                     `json:",omitempty"`
}

type PayeeTransactionToFinish struct {
	TransactionID string `json:"TransactionId"`
	Total         decimal.Decimal
	Comment       string `json:",omitempty"`
}

type FinishResponse struct {
	IsSuccessful     bool
	PaymentID        string `json:"PaymentId"`
	PaymentRequestID string `json:"PaymentRequestId"`
	Status           PaymentStatus
	Transactions     []ProcessedTransaction
}

type TransactionToRefund struct {
	TransactionID    string `json:"TransactionId"`
	POSTransactionID string `json:"POSTransactionId"`
	AmountToRefund   decimal.Decimal
	Comment          string `json:",omitempty"`
}

type RefundResponse struct {
	PaymentID            string `json:"PaymentId"`
	RefundedTransactions []RefundedTransaction
}

type RefundedTransaction struct {
	TransactionID    string `json:"TransactionId"`
	POSTransactionID string `json:"POSTransactionId"`
	Total            decimal.Decimal
	Comment          string
	Status           string
}

type CompleteResponse struct {
	IsSuccessful     bool
	PaymentID        string `json:"PaymentId"`
	PaymentRequestID string `json:"PaymentRequestId"`
	PaymentStatus    PaymentStatus
	TraceID          string `json:"TraceId"`
}

type finishRequest struct {
	PaymentID    string                `json:"PaymentId"`
	Transactions []TransactionToFinish `json:",omitempty"`
}

func (c *Client) finish(ctx context.Context, path string, request finishRequest) (*FinishResponse, error) {
	response := &FinishResponse{}
	if err := c.do(ctx, http.MethodPost, path, request, response); err != nil {
		return nil, err
	}
	return response, nil
}

// Capture finalizes an authorized delayed capture payment.
func (c *Client) Capture(ctx context.Context, paymentID string, transactions []TransactionToFinish) (*FinishResponse, error) {
	return c.finish(ctx, "/v2/Payment/Capture", finishRequest{paymentID, transactions})
}

// CancelAuthorization releases an authorized delayed capture payment.
func (c *Client) CancelAuthorization(ctx context.Context, paymentID string) (*FinishResponse, error) {
	return c.finish(ctx, "/v2/Payment/CancelAuthorization", finishRequest{PaymentID: paymentID})
}

// FinishReservation finalizes a reserved payment.
func (c *Client) FinishReservation(ctx context.Context, paymentID string, transactions []TransactionToFinish) (*FinishResponse, error) {
	return c.finish(ctx, "/v2/Payment/FinishReservation", finishRequest{paymentID, transactions})
}

func (c *Client) Refund(ctx context.Context, paymentID string, transactions []TransactionToRefund) (*RefundResponse, error) {
	request := struct {
		PaymentID            string `json:"PaymentId"`
		TransactionsToRefund []TransactionToRefund
	}{paymentID, transactions}
	response := &RefundResponse{}
	if err := c.do(ctx, http.MethodPost, "/v2/Payment/Refund", request, response); err != nil {
		return nil, err
	}
	return response, nil
}

// CompletePayment completes a payment that was prepared for a 3-D Secure
// authenticated token payment.
func (c *Client) CompletePayment(ctx context.Context, paymentID string) (*CompleteResponse, error) {
	response := &CompleteResponse{}
	if err := c.do(ctx, http.MethodPost, "/v2/Payment/Complete", finishRequest{PaymentID: paymentID}, response); err != nil {
		return nil, err
	}
	return response, nil
}
