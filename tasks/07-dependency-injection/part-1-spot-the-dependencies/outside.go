// Package reminders emails members about their payments.
package reminders

import (
	"context"
	"errors"
	"time"
)

// You don't need to change this file. These types stand in for things outside
// our code: an email server and a database. The real ones would talk over the
// network; these just keep things in memory.

// Email is one message to a member.
type Email struct {
	To      string
	Subject string
	Body    string
}

// SMTPSender sends email through our mail server.
type SMTPSender struct {
	Host string
	sent []Email
}

// Send sends one email.
func (sender *SMTPSender) Send(ctx context.Context, email Email) error {
	if sender.Host == "" {
		return errors.New("smtp: no mail server host set")
	}
	sender.sent = append(sender.sent, email)
	return nil
}

// Payment is a premium a member owes.
type Payment struct {
	MemberEmail string
	AmountPence int
	DueAt       time.Time
	IsPaid      bool
}

// PaymentsDB is the payments database.
type PaymentsDB struct {
	payments []Payment
}

// NewPaymentsDB connects to the payments database at address.
func NewPaymentsDB(address string, payments ...Payment) *PaymentsDB {
	return &PaymentsDB{payments: payments}
}

// Unpaid returns every payment that hasn't been paid.
func (database *PaymentsDB) Unpaid(ctx context.Context) ([]Payment, error) {
	var unpaid []Payment
	for _, payment := range database.payments {
		if !payment.IsPaid {
			unpaid = append(unpaid, payment)
		}
	}
	return unpaid, nil
}
