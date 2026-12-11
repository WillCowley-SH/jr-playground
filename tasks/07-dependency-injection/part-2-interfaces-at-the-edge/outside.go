// Package reminders emails members about their payments.
package reminders

import (
	"context"
	"time"
)

// You don't need to change this file. These types stand in for things outside
// our code. Unlike Part 1, the sender behaves like a real one: it sends, and
// there's nothing to look at afterwards.

// Email is one message to a member.
type Email struct {
	To      string
	Subject string
	Body    string
}

// SMTPSender sends email through our mail server.
type SMTPSender struct {
	Host string
}

// Send sends one email. (In real life this goes over the network to a member's inbox.)
func (sender *SMTPSender) Send(ctx context.Context, email Email) error {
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
	Address string
}

// Unpaid returns every payment that hasn't been paid. (In real life this
// queries the database.)
func (database *PaymentsDB) Unpaid(ctx context.Context) ([]Payment, error) {
	return nil, nil
}
