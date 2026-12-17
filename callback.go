package barion

import (
	"context"
	"net/http"
)

// CallbackHandler serves the callback Barion sends when a payment changes
// state. It fetches the current state of that payment and passes it to
// handle. A failure, including an error returned by handle, is answered with
// a 500 so that Barion retries the callback.
func (c *Client) CallbackHandler(handle func(context.Context, *PaymentState) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paymentID := r.FormValue("paymentId")
		if paymentID == "" {
			http.Error(w, "missing paymentId", http.StatusBadRequest)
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
