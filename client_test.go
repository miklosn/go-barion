package barion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

type recordedRequest struct {
	method string
	path   string
	posKey string
	body   map[string]any
}

// newTestClient returns a client talking to a server that answers every
// request with the given status and body, and records the last request.
func newTestClient(t *testing.T, status int, response string) (*Client, *recordedRequest) {
	t.Helper()
	recorded := &recordedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorded.method = r.Method
		recorded.path = r.URL.Path
		recorded.posKey = r.Header.Get("x-pos-key")
		recorded.body = nil
		if data, _ := io.ReadAll(r.Body); len(data) > 0 {
			if err := json.Unmarshal(data, &recorded.body); err != nil {
				t.Errorf("request body is not JSON: %v", err)
			}
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)
	return New(server.URL, "test-pos-key", WithHTTPClient(server.Client())), recorded
}

func TestStartPayment(t *testing.T) {
	client, recorded := newTestClient(t, http.StatusOK, `{
		"PaymentId": "31dfdaff269e4aa0b7a12e1c0cc2f933",
		"PaymentRequestId": "ORDER-1",
		"Status": "Prepared",
		"Transactions": [{
			"POSTransactionId": "ORDER-1/1",
			"TransactionId": "a4ead1d965bd48b3934847504c67ec8c",
			"Status": "Prepared",
			"Currency": "HUF",
			"TransactionTime": "0001-01-01T00:00:00",
			"RelatedId": null
		}],
		"RecurrenceResult": "None",
		"ThreeDSAuthClientData": null,
		"GatewayUrl": "https://secure.test.barion.com/Pay?Id=31dfdaff269e4aa0b7a12e1c0cc2f933",
		"Errors": []
	}`)

	response, err := client.StartPayment(context.Background(), &StartRequest{
		PaymentType:      PaymentTypeImmediate,
		PaymentWindow:    TimeSpan(30 * time.Minute),
		GuestCheckout:    true,
		FundingSources:   []FundingSource{FundingSourceAll},
		PaymentRequestID: "ORDER-1",
		RedirectURL:      "https://shop.example.com/done",
		CallbackURL:      "https://shop.example.com/callback",
		Locale:           LocaleHU,
		Currency:         CurrencyHUF,
		Transactions: []PaymentTransaction{{
			POSTransactionID: "ORDER-1/1",
			Payee:            "shop@example.com",
			Total:            decimal.NewFromInt(37),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if recorded.method != http.MethodPost || recorded.path != "/v2/Payment/Start" {
		t.Errorf("sent %s %s", recorded.method, recorded.path)
	}
	if recorded.posKey != "test-pos-key" {
		t.Errorf("x-pos-key header = %q", recorded.posKey)
	}
	if _, inBody := recorded.body["POSKey"]; inBody {
		t.Error("POS key sent in the request body")
	}
	for field, want := range map[string]any{
		"CallbackUrl":   "https://shop.example.com/callback",
		"PaymentWindow": "0.00:30:00",
		"GuestCheckOut": true,
	} {
		if recorded.body[field] != want {
			t.Errorf("%s sent as %v, want %v", field, recorded.body[field], want)
		}
	}
	if _, sent := recorded.body["ReservationPeriod"]; sent {
		t.Error("unset ReservationPeriod was sent")
	}

	if response.PaymentID != "31dfdaff269e4aa0b7a12e1c0cc2f933" || response.Status != PaymentStatusPrepared {
		t.Errorf("unexpected response: %+v", response)
	}
	if !strings.HasPrefix(response.GatewayURL, "https://secure.test.barion.com/Pay") {
		t.Errorf("GatewayURL = %q", response.GatewayURL)
	}
}

func TestGetPaymentState(t *testing.T) {
	client, recorded := newTestClient(t, http.StatusOK, `{
		"PaymentId": "8a879c1fa4c9ea118bbd001dd8b71cc4",
		"PaymentRequestId": "ORDER-1",
		"OrderNumber": null,
		"Status": "Succeeded",
		"PaymentType": "Immediate",
		"FundingSource": null,
		"FundingInformation": {"BankCard": {"MaskedPan": null, "BankCardType": "Unknown"}, "AuthorizationCode": null},
		"AllowedFundingSources": ["All"],
		"CreatedAt": "2020-07-19T09:42:14.021Z",
		"ReservedUntil": null,
		"Transactions": [{
			"TransactionId": "8b879c1fa4c9ea118bbd001dd8b71cc4",
			"POSTransactionId": "ORDER-1/1",
			"Total": 37.00,
			"Payer": null,
			"Payee": {"Name": {"LoginName": "shop@example.com", "OrganizationName": null}, "Email": "shop@example.com"},
			"Items": [{"Name": "phone case", "Quantity": 1.00, "UnitPrice": 37.00, "ItemTotal": 37.00}],
			"RelatedId": null
		}],
		"Total": 37.00,
		"Currency": "HUF",
		"FraudRiskScore": null,
		"Errors": []
	}`)

	state, err := client.GetPaymentState(context.Background(), "8a879c1fa4c9ea118bbd001dd8b71cc4")
	if err != nil {
		t.Fatal(err)
	}

	if recorded.method != http.MethodGet || recorded.path != "/v4/payment/8a879c1fa4c9ea118bbd001dd8b71cc4/paymentstate" {
		t.Errorf("sent %s %s", recorded.method, recorded.path)
	}
	if recorded.posKey != "test-pos-key" {
		t.Errorf("x-pos-key header = %q", recorded.posKey)
	}
	if state.Status != PaymentStatusSucceeded || state.PaymentRequestID != "ORDER-1" {
		t.Errorf("unexpected state: %+v", state)
	}
	if len(state.AllowedFundingSources) != 1 || state.AllowedFundingSources[0] != FundingSourceAll {
		t.Errorf("AllowedFundingSources = %v", state.AllowedFundingSources)
	}
	if !state.Total.Equal(decimal.NewFromInt(37)) {
		t.Errorf("Total = %s", state.Total)
	}
	if want := time.Date(2020, 7, 19, 9, 42, 14, 21e6, time.UTC); !state.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %s", state.CreatedAt)
	}
	if !state.ReservedUntil.IsZero() {
		t.Errorf("ReservedUntil = %s", state.ReservedUntil)
	}
	if len(state.Transactions) != 1 || state.Transactions[0].Payee.Email != "shop@example.com" {
		t.Errorf("Transactions = %+v", state.Transactions)
	}
}

func TestAPIError(t *testing.T) {
	client, _ := newTestClient(t, http.StatusBadRequest, `{"Errors": [{
		"ErrorCode": "NotExistingPaymentId",
		"Title": "The given payment id is invalid",
		"Description": "The given payment id is invalid!",
		"AuthData": "secret-pos-key",
		"EndPoint": "https://api.test.barion.com/v2/Payment/GetPaymentState?POSKey=secret-pos-key"
	}]}`)

	_, err := client.GetPaymentState(context.Background(), "missing")

	var apiError *APIError
	if !errors.As(err, &apiError) {
		t.Fatalf("error is %T, want *APIError", err)
	}
	if apiError.StatusCode != http.StatusBadRequest || len(apiError.Errors) != 1 || apiError.Errors[0].ErrorCode != "NotExistingPaymentId" {
		t.Errorf("unexpected error: %+v", apiError)
	}
	if strings.Contains(err.Error(), "secret-pos-key") {
		t.Errorf("error message leaks the POS key: %s", err)
	}
}

func TestAPIErrorWithoutJSONBody(t *testing.T) {
	client, _ := newTestClient(t, http.StatusTooManyRequests, "<html>429 Too Many Requests</html>")

	_, err := client.GetPaymentState(context.Background(), "any")

	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("error = %v, want *APIError with status 429", err)
	}
}

func TestCallbackHandler(t *testing.T) {
	client, _ := newTestClient(t, http.StatusOK, `{"PaymentId": "8a879c1fa4c9ea118bbd001dd8b71cc4", "Status": "Succeeded"}`)

	tests := []struct {
		name       string
		target     string
		handlerErr error
		wantStatus int
		wantCalled bool
	}{
		{"handled", "/callback?paymentId=8a879c1fa4c9ea118bbd001dd8b71cc4", nil, http.StatusOK, true},
		{"handler fails", "/callback?paymentId=8a879c1fa4c9ea118bbd001dd8b71cc4", errors.New("database down"), http.StatusInternalServerError, true},
		{"missing payment id", "/callback", nil, http.StatusBadRequest, false},
		{"malformed payment id", "/callback?paymentId=../../v2/Accounts", nil, http.StatusBadRequest, false},
		{"dashed payment id", "/callback?paymentId=8a879c1f-a4c9-ea11-8bbd-001dd8b71cc4", nil, http.StatusOK, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			called := false
			handler := client.CallbackHandler(func(_ context.Context, state *PaymentState) error {
				called = true
				if state.Status != PaymentStatusSucceeded {
					t.Errorf("Status = %q", state.Status)
				}
				return test.handlerErr
			})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, test.target, nil))

			if response.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if called != test.wantCalled {
				t.Errorf("handler called = %v, want %v", called, test.wantCalled)
			}
		})
	}
}

func TestTimeSpan(t *testing.T) {
	for duration, want := range map[time.Duration]string{
		30 * time.Minute: "0.00:30:00",
		4 * time.Hour:    "0.04:00:00",
		169 * time.Hour:  "7.01:00:00",
	} {
		got, err := TimeSpan(duration).MarshalText()
		if err != nil || string(got) != want {
			t.Errorf("TimeSpan(%s) = %q, %v; want %q", duration, got, err, want)
		}
	}
}
