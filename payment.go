package barion

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/shopspring/decimal"
)

type StartRequest struct {
	PaymentType             PaymentType
	ReservationPeriod       TimeSpan `json:",omitempty"`
	DelayedCapturePeriod    TimeSpan `json:",omitempty"`
	PaymentWindow           TimeSpan `json:",omitempty"`
	GuestCheckout           bool     `json:"GuestCheckOut"`
	InitiateRecurrence      bool     `json:",omitempty"`
	RecurrenceID            string   `json:"RecurrenceId,omitempty"`
	FundingSources          []FundingSource
	PaymentRequestID        string         `json:"PaymentRequestId"`
	PayerHint               string         `json:",omitempty"`
	CardHolderNameHint      string         `json:",omitempty"`
	RecurrenceType          RecurrenceType `json:",omitempty"`
	TraceID                 string         `json:"TraceId,omitempty"`
	RedirectURL             string         `json:"RedirectUrl"`
	CallbackURL             string         `json:"CallbackUrl"`
	Transactions            []PaymentTransaction
	OrderNumber             string           `json:",omitempty"`
	ShippingAddress         *ShippingAddress `json:",omitempty"`
	Locale                  Locale
	Currency                Currency
	PayerPhoneNumber        string                   `json:",omitempty"`
	PayerWorkPhoneNumber    string                   `json:",omitempty"`
	PayerHomeNumber         string                   `json:",omitempty"`
	BillingAddress          *BillingAddress          `json:",omitempty"`
	PayerAccountInformation *PayerAccountInformation `json:",omitempty"`
	PurchaseInformation     *PurchaseInformation     `json:",omitempty"`
	ChallengePreference     ChallengePreference      `json:",omitempty"`
}

type PaymentTransaction struct {
	POSTransactionID  string `json:"POSTransactionId"`
	Payee             string
	Total             decimal.Decimal
	Comment           string             `json:",omitempty"`
	PayeeTransactions []PayeeTransaction `json:",omitempty"`
	Items             []Item
}

type PayeeTransaction struct {
	POSTransactionID string `json:"POSTransactionId"`
	Payee            string
	Total            decimal.Decimal
	Comment          string `json:",omitempty"`
}

type Item struct {
	Name        string
	Description string
	ImageURL    string `json:"ImageUrl,omitempty"`
	Quantity    decimal.Decimal
	Unit        string
	UnitPrice   decimal.Decimal
	ItemTotal   decimal.Decimal
	SKU         string `json:",omitempty"`
}

type BillingAddress struct {
	Country string
	City    string `json:",omitempty"`
	Region  string `json:",omitempty"`
	Zip     string `json:",omitempty"`
	Street  string `json:",omitempty"`
	Street2 string `json:",omitempty"`
	Street3 string `json:",omitempty"`
}

type ShippingAddress struct {
	Country  string
	City     string `json:",omitempty"`
	Region   string `json:",omitempty"`
	Zip      string `json:",omitempty"`
	Street   string `json:",omitempty"`
	Street2  string `json:",omitempty"`
	Street3  string `json:",omitempty"`
	FullName string `json:",omitempty"`
}

// PayerAccountInformation and PurchaseInformation carry the optional 3-D
// Secure hints. Their indicator fields take the values listed in Barion's
// documentation.
type PayerAccountInformation struct {
	AccountID                     string     `json:"AccountId,omitempty"`
	AccountCreated                *time.Time `json:",omitempty"`
	AccountCreationIndicator      string     `json:",omitempty"`
	AccountLastChanged            *time.Time `json:",omitempty"`
	AccountChangeIndicator        string     `json:",omitempty"`
	PasswordLastChanged           *time.Time `json:",omitempty"`
	PasswordChangeIndicator       string     `json:",omitempty"`
	PurchasesInTheLast6Months     int        `json:",omitempty"`
	ShippingAddressAdded          *time.Time `json:",omitempty"`
	ShippingAddressUsageIndicator string     `json:",omitempty"`
	ProvisionAttempts             int        `json:",omitempty"`
	TransactionalActivityPerDay   int        `json:",omitempty"`
	TransactionalActivityPerYear  int        `json:",omitempty"`
	PaymentMethodAdded            *time.Time `json:",omitempty"`
	SuspiciousActivityIndicator   string     `json:",omitempty"`
}

type PurchaseInformation struct {
	DeliveryTimeframe        string            `json:",omitempty"`
	DeliveryEmailAddress     string            `json:",omitempty"`
	PreOrderDate             *time.Time        `json:",omitempty"`
	AvailabilityIndicator    string            `json:",omitempty"`
	ReOrderIndicator         string            `json:",omitempty"`
	ShippingAddressIndicator string            `json:",omitempty"`
	RecurringExpiry          *time.Time        `json:",omitempty"`
	RecurringFrequency       int               `json:",omitempty"`
	PurchaseType             string            `json:",omitempty"`
	GiftCardPurchase         *GiftCardPurchase `json:",omitempty"`
	PurchaseDate             *time.Time        `json:",omitempty"`
}

type GiftCardPurchase struct {
	Amount decimal.Decimal
	Count  int
}

type StartResponse struct {
	PaymentID             string `json:"PaymentId"`
	PaymentRequestID      string `json:"PaymentRequestId"`
	Status                PaymentStatus
	QRURL                 string `json:"QRUrl"`
	RecurrenceResult      string
	Transactions          []ProcessedTransaction
	GatewayURL            string `json:"GatewayUrl"`
	CallbackURL           string `json:"CallbackUrl"`
	RedirectURL           string `json:"RedirectUrl"`
	ThreeDSAuthClientData string
	TraceID               string `json:"TraceId"`
}

type ProcessedTransaction struct {
	POSTransactionID string `json:"POSTransactionId"`
	TransactionID    string `json:"TransactionId"`
	Status           string
	Currency         Currency
	TransactionTime  Time
	RelatedID        string `json:"RelatedId"`
}

type PaymentState struct {
	PaymentID             string `json:"PaymentId"`
	PaymentRequestID      string `json:"PaymentRequestId"`
	OrderNumber           string
	POSID                 string `json:"POSId"`
	POSName               string
	POSOwnerEmail         string
	POSOwnerCountry       string
	Status                PaymentStatus
	PaymentType           PaymentType
	PaymentMethod         PaymentMethod
	AllowedFundingSources []FundingSource
	FundingSource         FundingSource
	FundingInformation    FundingInformation
	RecurrenceType        RecurrenceType
	TraceID               string `json:"TraceId"`
	GuestCheckout         bool
	CreatedAt             Time
	CompletedAt           Time
	ValidUntil            Time
	ReservedUntil         Time
	DelayedCaptureUntil   Time
	Transactions          []Transaction
	Total                 decimal.Decimal
	Currency              Currency
	SuggestedLocale       Locale
	FraudRiskScore        int
	CallbackURL           string `json:"CallbackUrl"`
	RedirectURL           string `json:"RedirectUrl"`
}

type FundingInformation struct {
	BankCard          BankCard
	AuthorizationCode string
	ProcessResult     string
}

type BankCard struct {
	MaskedPan      string
	BankCardType   string
	ValidThruYear  string
	ValidThruMonth string
}

type Transaction struct {
	TransactionID    string `json:"TransactionId"`
	POSTransactionID string `json:"POSTransactionId"`
	TransactionTime  Time
	Total            decimal.Decimal
	Currency         Currency
	Payer            User
	Payee            User
	Comment          string
	Status           string
	TransactionType  string
	Items            []Item
	RelatedID        string `json:"RelatedId"`
}

type User struct {
	Name struct {
		LoginName        string
		FirstName        string
		LastName         string
		OrganizationName string
	}
	Email string
}

// StartPayment prepares a payment. Send the payer to the GatewayURL of the
// response.
func (c *Client) StartPayment(ctx context.Context, request *StartRequest) (*StartResponse, error) {
	response := &StartResponse{}
	if err := c.do(ctx, http.MethodPost, "/v2/Payment/Start", request, response); err != nil {
		return nil, err
	}
	return response, nil
}

func (c *Client) GetPaymentState(ctx context.Context, paymentID string) (*PaymentState, error) {
	state := &PaymentState{}
	if err := c.do(ctx, http.MethodGet, "/v4/payment/"+url.PathEscape(paymentID)+"/paymentstate", nil, state); err != nil {
		return nil, err
	}
	return state, nil
}
