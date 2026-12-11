package reminders

import (
	"context"
	"fmt"
	"time"
)

// SendReceipt emails a member to say their payment arrived. Everything it
// needs from outside (the sender, and the time) is passed in.
func SendReceipt(ctx context.Context, sender *SMTPSender, payment Payment, receivedAt time.Time) error {
	// Money stays in whole pence, never a float, so there's no rounding.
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
