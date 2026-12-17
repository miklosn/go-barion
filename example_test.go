package barion_test

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/miklosn/go-barion"
	"github.com/shopspring/decimal"
)

func Example() {
	client := barion.New(barion.SandboxURL, os.Getenv("BARION_POS_KEY"))

	http.Handle("/barion/callback", client.CallbackHandler(func(ctx context.Context, state *barion.PaymentState) error {
		log.Printf("payment %s is now %s", state.PaymentRequestID, state.Status)
		return nil
	}))

	payment, err := client.StartPayment(context.Background(), &barion.StartRequest{
		PaymentType:      barion.PaymentTypeImmediate,
		GuestCheckout:    true,
		FundingSources:   []barion.FundingSource{barion.FundingSourceAll},
		PaymentRequestID: "ORDER-1",
		RedirectURL:      "https://shop.example.com/thanks",
		CallbackURL:      "https://shop.example.com/barion/callback",
		Locale:           barion.LocaleHU,
		Currency:         barion.CurrencyHUF,
		Transactions: []barion.PaymentTransaction{{
			POSTransactionID: "ORDER-1/1",
			Payee:            "shop@example.com",
			Total:            decimal.NewFromInt(3700),
			Items: []barion.Item{{
				Name:        "Phone case",
				Description: "Matte black",
				Quantity:    decimal.NewFromInt(1),
				Unit:        "piece",
				UnitPrice:   decimal.NewFromInt(3700),
				ItemTotal:   decimal.NewFromInt(3700),
			}},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Print("send the payer to ", payment.GatewayURL)

	log.Fatal(http.ListenAndServe(":3000", nil))
}
