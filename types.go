package barion

import (
	"fmt"
	"strings"
	"time"
)

type PaymentType string

const (
	PaymentTypeImmediate      PaymentType = "Immediate"
	PaymentTypeReservation    PaymentType = "Reservation"
	PaymentTypeDelayedCapture PaymentType = "DelayedCapture"
)

type PaymentStatus string

const (
	PaymentStatusPrepared           PaymentStatus = "Prepared"
	PaymentStatusStarted            PaymentStatus = "Started"
	PaymentStatusInProgress         PaymentStatus = "InProgress"
	PaymentStatusWaiting            PaymentStatus = "Waiting"
	PaymentStatusReserved           PaymentStatus = "Reserved"
	PaymentStatusAuthorized         PaymentStatus = "Authorized"
	PaymentStatusCanceled           PaymentStatus = "Canceled"
	PaymentStatusSucceeded          PaymentStatus = "Succeeded"
	PaymentStatusFailed             PaymentStatus = "Failed"
	PaymentStatusPartiallySucceeded PaymentStatus = "PartiallySucceeded"
	PaymentStatusExpired            PaymentStatus = "Expired"
)

type FundingSource string

const (
	FundingSourceAll          FundingSource = "All"
	FundingSourceBalance      FundingSource = "Balance"
	FundingSourceBankCard     FundingSource = "BankCard"
	FundingSourceBankTransfer FundingSource = "BankTransfer"
)

type PaymentMethod string

const (
	PaymentMethodUnknown      PaymentMethod = "Unknown"
	PaymentMethodBarionWallet PaymentMethod = "BarionWallet"
	PaymentMethodBankCard     PaymentMethod = "BankCard"
	PaymentMethodGooglePay    PaymentMethod = "GooglePay"
	PaymentMethodApplePay     PaymentMethod = "ApplePay"
	PaymentMethodOpenBanking  PaymentMethod = "OpenBanking"
	PaymentMethodOther        PaymentMethod = "Other"
)

type Currency string

const (
	CurrencyCZK Currency = "CZK"
	CurrencyEUR Currency = "EUR"
	CurrencyHUF Currency = "HUF"
	CurrencyUSD Currency = "USD"
)

type Locale string

const (
	LocaleBG Locale = "bg-BG"
	LocaleCZ Locale = "cs-CZ"
	LocaleDE Locale = "de-DE"
	LocaleUS Locale = "en-US"
	LocaleES Locale = "es-ES"
	LocaleFR Locale = "fr-FR"
	LocaleHR Locale = "hr-HR"
	LocaleHU Locale = "hu-HU"
	LocaleIT Locale = "it-IT"
	LocalePL Locale = "pl-PL"
	LocaleRO Locale = "ro-RO"
	LocaleSK Locale = "sk-SK"
	LocaleSI Locale = "sl-SI"
)

type RecurrenceType string

const (
	RecurrenceTypeOneClickPayment          RecurrenceType = "OneClickPayment"
	RecurrenceTypeMerchantInitiatedPayment RecurrenceType = "MerchantInitiatedPayment"
	RecurrenceTypeRecurringPayment         RecurrenceType = "RecurringPayment"
)

type ChallengePreference string

const (
	ChallengePreferenceNoPreference      ChallengePreference = "NoPreference"
	ChallengePreferenceChallengeRequired ChallengePreference = "ChallengeRequired"
	ChallengePreferenceNoChallengeNeeded ChallengePreference = "NoChallengeNeeded"
)

// TimeSpan is a duration sent in Barion's d.hh:mm:ss format.
type TimeSpan time.Duration

func (t TimeSpan) MarshalText() ([]byte, error) {
	seconds := int64(time.Duration(t) / time.Second)
	return fmt.Appendf(nil, "%d.%02d:%02d:%02d", seconds/86400, seconds%86400/3600, seconds%3600/60, seconds%60), nil
}

// Time is a timestamp in a Barion response. Barion leaves the zone offset
// off some of them; those are read as UTC.
type Time struct{ time.Time }

func (t *Time) UnmarshalJSON(data []byte) error {
	value := strings.Trim(string(data), `"`)
	if value == "null" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		parsed, err = time.Parse("2006-01-02T15:04:05", value)
	}
	if err != nil {
		return fmt.Errorf("barion: invalid timestamp %q", value)
	}
	t.Time = parsed
	return nil
}
