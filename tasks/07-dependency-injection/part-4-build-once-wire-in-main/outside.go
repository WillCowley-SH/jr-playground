// Package reminders emails members about their payments.
package reminders

import (
	"context"
	"time"
)

// You don't need to change this file. These types stand in for things outside
// our code: the real ones would talk over the network.

// Email is one message to a member.
type Email struct {
	To      string
	Subject string
}

// Payment is a premium a member owes.
type Payment struct {
	MemberEmail string
	DueAt       time.Time
}

// SMTPSender sends email through our mail server.
type SMTPSender struct {
	Host string
}

// NewSMTPSender connects to the mail server at host.
func NewSMTPSender(host string) *SMTPSender {
	return &SMTPSender{Host: host}
}

// Send sends one email.
func (sender *SMTPSender) Send(ctx context.Context, email Email) error {
	return nil
}

// PaymentsDB is the payments database.
type PaymentsDB struct {
	Address string
}

// NewPaymentsDB connects to the payments database at address.
func NewPaymentsDB(address string) *PaymentsDB {
	return &PaymentsDB{Address: address}
}

// Unpaid returns every payment that hasn't been paid.
func (database *PaymentsDB) Unpaid(ctx context.Context) ([]Payment, error) {
	return nil, nil
}
