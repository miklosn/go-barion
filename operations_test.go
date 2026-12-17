package barion

import (
	"context"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"
)

func TestPaymentOperations(t *testing.T) {
	const paymentID = "8a879c1fa4c9ea118bbd001dd8b71cc4"
	toFinish := []TransactionToFinish{{TransactionID: "tx-1", Total: decimal.NewFromInt(10)}}

	tests := []struct {
		path     string
		listedIn string
		call     func(*Client) error
	}{
		{"/v2/Payment/Capture", "Transactions", func(c *Client) error {
			_, err := c.Capture(context.Background(), paymentID, toFinish)
			return err
		}},
		{"/v2/Payment/FinishReservation", "Transactions", func(c *Client) error {
			_, err := c.FinishReservation(context.Background(), paymentID, toFinish)
			return err
		}},
		{"/v2/Payment/CancelAuthorization", "", func(c *Client) error {
			_, err := c.CancelAuthorization(context.Background(), paymentID)
			return err
		}},
		{"/v2/Payment/Refund", "TransactionsToRefund", func(c *Client) error {
			_, err := c.Refund(context.Background(), paymentID, []TransactionToRefund{{TransactionID: "tx-1", AmountToRefund: decimal.NewFromInt(10)}})
			return err
		}},
		{"/v2/Payment/Complete", "", func(c *Client) error {
			_, err := c.CompletePayment(context.Background(), paymentID)
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			client, recorded := newTestClient(t, http.StatusOK, `{"PaymentId": "`+paymentID+`", "IsSuccessful": true}`)
			if err := test.call(client); err != nil {
				t.Fatal(err)
			}
			if recorded.method != http.MethodPost || recorded.path != test.path {
				t.Errorf("sent %s %s", recorded.method, recorded.path)
			}
			if recorded.body["PaymentId"] != paymentID {
				t.Errorf("PaymentId sent as %v", recorded.body["PaymentId"])
			}
			if test.listedIn == "" {
				return
			}
			transactions, _ := recorded.body[test.listedIn].([]any)
			if len(transactions) != 1 || transactions[0].(map[string]any)["TransactionId"] != "tx-1" {
				t.Errorf("%s sent as %v", test.listedIn, recorded.body[test.listedIn])
			}
		})
	}
}
