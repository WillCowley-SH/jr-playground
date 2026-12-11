package reminders

import (
	"context"
	"fmt"
	"time"
)

// EmailSender sends email to members. It's an interface so tests can use a
// fake that records emails instead of sending them.
//
// Implemented by:
//   - Send: [SMTPSender.Send]
type EmailSender interface {
	Send(ctx context.Context, email Email) error
}

// SMTPSender must keep matching EmailSender. If it stops, this line won't compile.
var _ EmailSender = (*SMTPSender)(nil)

// SendReceipt dates the email by when the money arrived, not when we processed
// it, because that's the date the member sees on their bank statement.
func SendReceipt(ctx context.Context, sender EmailSender, payment Payment, receivedAt time.Time) error {
	// Formatting the amount is our own logic, with nothing outside to fake, so
	// it's plain code here, not behind an interface.
	amount := fmt.Sprintf("£%d.%02d", payment.AmountPence/100, payment.AmountPence%100)
	receivedOn := receivedAt.Format("2 January 2006")

	email := Email{
		To:      payment.MemberEmail,
		Subject: "We've received your payment",
		Body:    fmt.Sprintf("Thanks. We received %s on %s.", amount, receivedOn),
	}

	if err := sender.Send(ctx, email); err != nil {
		return fmt.Errorf("send receipt to %s: %w", payment.MemberEmail, err)
	}

	return nil
}
