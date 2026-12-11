package reminders

import (
	"context"
	"fmt"
	"os"
	"time"
)

// ✏️ YOUR TURN: this function creates or reaches for everything it needs by
// itself. Find each one, and pass it in instead.

// SendOverdueReminders emails every member whose payment is overdue.
func SendOverdueReminders(ctx context.Context) error {
	database := NewPaymentsDB(os.Getenv("PAYMENTS_DB"))
	sender := &SMTPSender{Host: os.Getenv("SMTP_HOST")}
	today := time.Now()

	unpaid, err := database.Unpaid(ctx)
	if err != nil {
		return fmt.Errorf("send overdue reminders: %w", err)
	}

	for _, payment := range unpaid {
		if !payment.DueAt.Before(today) {
			continue
		}

		email := Email{To: payment.MemberEmail, Subject: "Your payment is overdue"}
		if err := sender.Send(ctx, email); err != nil {
			return fmt.Errorf("send overdue reminder to %s: %w", payment.MemberEmail, err)
		}
	}

	return nil
}
