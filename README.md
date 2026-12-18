# go-barion

Go client for the [Barion](https://www.barion.com) payment gateway. Unofficial.

```sh
go get github.com/miklosn/go-barion
```

## Usage

```go
client := barion.New(barion.SandboxURL, posKey) // barion.LiveURL in production

payment, err := client.StartPayment(ctx, &barion.StartRequest{ /* ... */ })
// redirect the payer to payment.GatewayURL

http.Handle("/barion/callback", client.CallbackHandler(func(ctx context.Context, state *barion.PaymentState) error {
	// state.Status is the payment's current status
	return nil
}))
```

[example_test.go](example_test.go) has a complete request.

Supported calls: `StartPayment`, `GetPaymentState`, `Capture`, `CancelAuthorization`, `FinishReservation`, `Refund` and `CompletePayment`. Wallet, payout and shop management endpoints are not covered.

## Two-step payments

`PaymentTypeImmediate` charges the payer at once. The other two types hold the money until the shop decides:

| | `PaymentTypeReservation` | `PaymentTypeDelayedCapture` |
|---|---|---|
| After the payer pays | charged, held by Barion (`Reserved`) | card authorized only (`Authorized`) |
| Take the money | `FinishReservation` | `Capture` |
| Give it up | finish with a smaller amount | `CancelAuthorization` |
| Window | `ReservationPeriod`, up to a year | `DelayedCapturePeriod`, up to 7 days (21 for Hungarian shops) |

## Callbacks

Barion calls the `CallbackURL` of a payment whenever its state changes, passing only the payment id. `CallbackHandler` fetches the payment's state and hands it to your function. If your function returns an error the handler answers 500, so Barion sends the callback again; make the function safe to run more than once.

Barion's sandbox answers 429 when the state of one payment is read more than about once every five seconds, so avoid polling `GetPaymentState` alongside the callback.

## Errors

A request Barion rejects returns an `*barion.APIError` with the HTTP status and Barion's error codes:

```go
var apiError *barion.APIError
if errors.As(err, &apiError) {
	// apiError.Errors[0].ErrorCode, e.g. "PaymentStatusNotValid"
}
```

## Tests

`go test ./...` runs offline. With a sandbox shop's key the suite also exercises Barion's sandbox:

```sh
BARION_POS_KEY=... BARION_PAYEE=shop-owner@example.com go test -run TestSandbox ./...
```

## Sandbox UI

[sandbox/](sandbox) is a small web app for trying the client by hand: start a payment, pay it on Barion's test gateway, then capture, finish, cancel or refund it.

```sh
BARION_POS_KEY=... BARION_PAYEE=shop-owner@example.com go run ./sandbox
```

It listens on `localhost:8765` (`SANDBOX_ADDR`). Barion can only deliver callbacks to a public address; set `SANDBOX_URL` to a tunnel pointing at the app to see them.

Keep the POS key out of source control; pass it in from the environment or a secret manager.
