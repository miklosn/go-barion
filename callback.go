package barion

import (
	"context"
	"net/http"
	"regexp"
)

// Payment ids are GUIDs, written with or without dashes.
var paymentIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-?([0-9a-fA-F]{4}-?){3}[0-9a-fA-F]{12}$`)

// CallbackHandler serves the callback Barion sends when a payment changes
// state. It fetches the current state of that payment and passes it to
// handle. A failure, including an error returned by handle, is answered with
// a 500 so that Barion retries the callback. Requests without a well-formed
// payment id are rejected without calling Barion.
func (c *Client) CallbackHandler(handle func(context.Context, *PaymentState) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paymentID := r.FormValue("paymentId")
		if !paymentIDPattern.MatchString(paymentID) {
			http.Error(w, "missing or malformed paymentId", http.StatusBadRequest)
			return
		}
		state, err := c.GetPaymentState(r.Context(), paymentID)
		if err == nil {
			err = handle(r.Context(), state)
		}
		if err != nil {
			c.logger.ErrorContext(r.Context(), "barion callback failed", "paymentId", paymentID, "error", err)
			http.Error(w, "callback failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}
