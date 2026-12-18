// Command sandbox is a local web UI for trying the client against Barion's
// sandbox: start a payment, pay it on Barion's test gateway, then capture,
// finish, cancel or refund it.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/miklosn/go-barion"
	"github.com/shopspring/decimal"
)

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Parse(pageHTML))

type payment struct {
	ID         string
	RequestID  string
	GatewayURL string
}

type callbackEvent struct {
	At        time.Time
	PaymentID string
	Status    barion.PaymentStatus
}

type app struct {
	client  *barion.Client
	payee   string
	baseURL string

	mu       sync.Mutex
	payments []payment
	events   []callbackEvent
	states   map[string]*barion.PaymentState
}

func main() {
	posKey, payee := os.Getenv("BARION_POS_KEY"), os.Getenv("BARION_PAYEE")
	if posKey == "" || payee == "" {
		log.Fatal("set BARION_POS_KEY and BARION_PAYEE (the sandbox shop owner's e-mail address)")
	}
	addr := envOr("SANDBOX_ADDR", "localhost:8765")
	a := &app{
		client:  barion.New(barion.SandboxURL, posKey),
		payee:   payee,
		baseURL: envOr("SANDBOX_URL", "http://"+addr),
		states:  map[string]*barion.PaymentState{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.index)
	mux.HandleFunc("POST /start", a.start)
	mux.HandleFunc("GET /return", a.returned)
	mux.HandleFunc("GET /payment/{id}", a.show)
	mux.HandleFunc("POST /payment/{id}/{action}", a.act)
	mux.Handle("POST /callback", a.client.CallbackHandler(a.recordCallback))

	log.Printf("sandbox UI on %s (callbacks expected at %s/callback)", "http://"+addr, a.baseURL)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	data := map[string]any{
		"Payments": append([]payment(nil), a.payments...),
		"Events":   append([]callbackEvent(nil), a.events...),
		"Message":  r.URL.Query().Get("message"),
		"BaseURL":  a.baseURL,
	}
	a.mu.Unlock()
	render(w, "index", data)
}

func (a *app) start(w http.ResponseWriter, r *http.Request) {
	amount, err := decimal.NewFromString(r.FormValue("amount"))
	if err != nil {
		redirect(w, r, "/", "invalid amount")
		return
	}
	requestID := fmt.Sprintf("sandbox-%d", time.Now().UnixMilli())
	request := &barion.StartRequest{
		PaymentType:      barion.PaymentType(r.FormValue("type")),
		GuestCheckout:    true,
		FundingSources:   []barion.FundingSource{barion.FundingSourceAll},
		PaymentRequestID: requestID,
		RedirectURL:      a.baseURL + "/return",
		CallbackURL:      a.baseURL + "/callback",
		Locale:           barion.LocaleUS,
		Currency:         barion.Currency(r.FormValue("currency")),
		Transactions: []barion.PaymentTransaction{{
			POSTransactionID: requestID + "/1",
			Payee:            a.payee,
			Total:            amount,
			Items: []barion.Item{{
				Name:        "Sandbox item",
				Description: "go-barion sandbox",
				Quantity:    decimal.NewFromInt(1),
				Unit:        "piece",
				UnitPrice:   amount,
				ItemTotal:   amount,
			}},
		}},
	}
	switch request.PaymentType {
	case barion.PaymentTypeReservation:
		request.ReservationPeriod = barion.TimeSpan(24 * time.Hour)
	case barion.PaymentTypeDelayedCapture:
		request.DelayedCapturePeriod = barion.TimeSpan(24 * time.Hour)
	}

	started, err := a.client.StartPayment(r.Context(), request)
	if err != nil {
		redirect(w, r, "/", err.Error())
		return
	}
	a.mu.Lock()
	a.payments = append([]payment{{started.PaymentID, requestID, started.GatewayURL}}, a.payments...)
	a.mu.Unlock()
	redirect(w, r, "/payment/"+started.PaymentID, "")
}

// returned is where Barion sends the payer back after the gateway page.
func (a *app) returned(w http.ResponseWriter, r *http.Request) {
	redirect(w, r, "/payment/"+url.PathEscape(r.URL.Query().Get("paymentId")), "")
}

func (a *app) show(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state, err := a.fetchState(r.Context(), id)
	if err != nil {
		redirect(w, r, "/", err.Error())
		return
	}
	raw, _ := json.MarshalIndent(state, "", "  ")

	gatewayURL := ""
	a.mu.Lock()
	for _, p := range a.payments {
		if p.ID == id {
			gatewayURL = p.GatewayURL
		}
	}
	a.mu.Unlock()

	render(w, "payment", map[string]any{
		"State":      state,
		"Raw":        string(raw),
		"GatewayURL": gatewayURL,
		"Message":    r.URL.Query().Get("message"),
	})
}

func (a *app) act(w http.ResponseWriter, r *http.Request) {
	id, action := r.PathValue("id"), r.PathValue("action")
	message, err := a.run(r.Context(), id, action)
	if err != nil {
		message = err.Error()
	}
	redirect(w, r, "/payment/"+url.PathEscape(id), message)
}

// run applies action to the full amount of every transaction the shop started.
// Fees have no POS transaction id and refunds point at the transaction they
// refund, so both are skipped.
func (a *app) run(ctx context.Context, id, action string) (string, error) {
	a.mu.Lock()
	state := a.states[id]
	a.mu.Unlock()
	if state == nil {
		return "", errors.New("open the payment page first")
	}
	var err error
	var toFinish []barion.TransactionToFinish
	var toRefund []barion.TransactionToRefund
	for _, t := range state.Transactions {
		if t.POSTransactionID == "" || t.RelatedID != "" {
			continue
		}
		toFinish = append(toFinish, barion.TransactionToFinish{TransactionID: t.TransactionID, Total: t.Total})
		toRefund = append(toRefund, barion.TransactionToRefund{TransactionID: t.TransactionID, POSTransactionID: t.POSTransactionID, AmountToRefund: t.Total})
	}

	switch action {
	case "capture":
		_, err = a.client.Capture(ctx, id, toFinish)
	case "finish":
		_, err = a.client.FinishReservation(ctx, id, toFinish)
	case "cancel":
		_, err = a.client.CancelAuthorization(ctx, id)
	case "refund":
		_, err = a.client.Refund(ctx, id, toRefund)
	default:
		return "", fmt.Errorf("unknown action %q", action)
	}
	if err != nil {
		return "", err
	}
	return action + " succeeded", nil
}

// fetchState reads a payment's state and remembers it for run. Barion allows
// roughly one state read per payment every five seconds, so a rate-limited
// read is retried for a while.
func (a *app) fetchState(ctx context.Context, id string) (*barion.PaymentState, error) {
	for attempt := 0; ; attempt++ {
		state, err := a.client.GetPaymentState(ctx, id)
		if err == nil {
			a.mu.Lock()
			a.states[id] = state
			a.mu.Unlock()
			return state, nil
		}
		var apiError *barion.APIError
		if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusTooManyRequests || attempt == 5 {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func (a *app) recordCallback(_ context.Context, state *barion.PaymentState) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append([]callbackEvent{{time.Now(), state.PaymentID, state.Status}}, a.events...)
	return nil
}

func render(w http.ResponseWriter, name string, data any) {
	if err := page.ExecuteTemplate(w, name, data); err != nil {
		log.Print(err)
	}
}

func redirect(w http.ResponseWriter, r *http.Request, path, message string) {
	if message != "" {
		path += "?message=" + url.QueryEscape(message)
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}
