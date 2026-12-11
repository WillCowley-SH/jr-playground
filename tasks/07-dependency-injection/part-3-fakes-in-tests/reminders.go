// Package reminders emails members about their payments.
package reminders

import (
	"context"
	"errors"
	"fmt"
	"time"
)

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

// EmailSender sends email to members. It's an interface so tests can use a
// fake instead of sending real emails.
type EmailSender interface {
	Send(ctx context.Context, email Email) error
}

// PaymentStore reads payments. It's an interface so tests can use a fake
// instead of the database.
type PaymentStore interface {
	Unpaid(ctx context.Context) ([]Payment, error)
}

// SendOverdueReminders emails every member whose payment was due before today.
// If an email fails it carries on with the rest, and returns every failure
// together at the end.
func SendOverdueReminders(ctx context.Context, payments PaymentStore, sender EmailSender, today time.Time) error {
	unpaid, err := payments.Unpaid(ctx)
	if err != nil {
		return fmt.Errorf("send overdue reminders: %w", err)
	}

	var sendErrs []error

	for _, payment := range unpaid {
		if !payment.DueAt.Before(today) {
			continue
		}

		email := Email{To: payment.MemberEmail, Subject: "Your payment is overdue"}
		if err := sender.Send(ctx, email); err != nil {
			sendErrs = append(sendErrs, fmt.Errorf("send overdue reminder to %s: %w", payment.MemberEmail, err))
		}
	}

	return errors.Join(sendErrs...)
}
