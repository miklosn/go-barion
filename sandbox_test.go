package barion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

// TestSandbox runs against Barion's sandbox when BARION_POS_KEY and
// BARION_PAYEE (the shop owner's e-mail address) are set.
func TestSandbox(t *testing.T) {
	posKey, payee := os.Getenv("BARION_POS_KEY"), os.Getenv("BARION_PAYEE")
	if posKey == "" || payee == "" {
		t.Skip("BARION_POS_KEY or BARION_PAYEE not set")
	}
	client := New(SandboxURL, posKey)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	requestID := fmt.Sprintf("go-barion-test-%d", time.Now().Unix())
	amount := decimal.NewFromInt(100)
	started, err := client.StartPayment(ctx, &StartRequest{
		PaymentType:      PaymentTypeImmediate,
		PaymentWindow:    TimeSpan(30 * time.Minute),
		GuestCheckout:    true,
		FundingSources:   []FundingSource{FundingSourceAll},
		PaymentRequestID: requestID,
		RedirectURL:      "https://example.com/redirect",
		CallbackURL:      "https://example.com/callback",
		Locale:           LocaleHU,
		Currency:         CurrencyHUF,
		Transactions: []PaymentTransaction{{
			POSTransactionID: requestID + "/1",
			Payee:            payee,
			Total:            amount,
			Items: []Item{{
				Name:        "test item",
				Description: "go-barion sandbox test",
				Quantity:    decimal.NewFromInt(1),
				Unit:        "piece",
				UnitPrice:   amount,
				ItemTotal:   amount,
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != PaymentStatusPrepared || started.GatewayURL == "" || len(started.Transactions) != 1 {
		t.Fatalf("unexpected start response: %+v", started)
	}

	state, err := client.GetPaymentState(ctx, started.PaymentID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != PaymentStatusPrepared || state.PaymentRequestID != requestID || !state.Total.Equal(amount) {
		t.Errorf("unexpected state: status %q, request id %q, total %s", state.Status, state.PaymentRequestID, state.Total)
	}
	if state.CreatedAt.IsZero() || len(state.Transactions) != 1 {
		t.Errorf("state not fully decoded: created at %s, %d transactions", state.CreatedAt, len(state.Transactions))
	}

	_, err = client.Refund(ctx, started.PaymentID, []TransactionToRefund{{
		TransactionID:    started.Transactions[0].TransactionID,
		POSTransactionID: requestID + "/1",
		AmountToRefund:   amount,
	}})
	var apiError *APIError
	if !errors.As(err, &apiError) || len(apiError.Errors) == 0 || apiError.Errors[0].ErrorCode != "PaymentStatusNotValid" {
		t.Errorf("refund of an unpaid payment: got %v, want PaymentStatusNotValid", err)
	}
}
