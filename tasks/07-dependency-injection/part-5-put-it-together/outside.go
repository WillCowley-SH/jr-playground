// Package lapse warns members before their plan lapses for missed payments.
package lapse

import (
	"context"
	"time"
)

// You don't need to change this file. These types stand in for things outside
// our code: the real ones would talk over the network.

// Payment is a premium a member owes.
type Payment struct {
	MemberEmail string
	DueAt       time.Time
	IsPaid      bool
}

// PaymentsDB is the payments database.
type PaymentsDB struct {
	Address string
}

// NewPaymentsDB connects to the payments database at address.
func NewPaymentsDB(address string) *PaymentsDB {
	return &PaymentsDB{Address: address}
}

// DueBefore returns every payment, paid or not, that was due before date.
func (database *PaymentsDB) DueBefore(ctx context.Context, date time.Time) ([]Payment, error) {
	return nil, nil
}

// SMSSender sends text messages to members' phones.
type SMSSender struct {
	APIKey string
}

// NewSMSSender connects to the text message provider.
func NewSMSSender(apiKey string) *SMSSender {
	return &SMSSender{APIKey: apiKey}
}

// SendLapseWarning texts a member that their plan will lapse on lapsesOn.
func (sender *SMSSender) SendLapseWarning(ctx context.Context, memberEmail string, lapsesOn time.Time) error {
	return nil
}
