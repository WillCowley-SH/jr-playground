package reminders

import (
	"context"
	"fmt"
	"time"
)

// ✏️ YOUR TURN: add interfaces where they earn their place, and remove the one
// that doesn't. Then you'll be able to test this.

// OverdueChecker decides whether a payment is overdue.
type OverdueChecker interface {
	IsOverdue(payment Payment, today time.Time) bool
}

// dueDateChecker is the OverdueChecker.
type dueDateChecker struct{}

// IsOverdue reports whether the payment was due before today.
func (checker dueDateChecker) IsOverdue(payment Payment, today time.Time) bool {
	return payment.DueAt.Before(today)
}

// SendOverdueReminders emails every member whose payment is overdue.
func SendOverdueReminders(ctx context.Context, database *PaymentsDB, sender *SMTPSender, checker OverdueChecker, today time.Time) error {
	unpaid, err := database.Unpaid(ctx)
	if err != nil {
		return fmt.Errorf("send overdue reminders: %w", err)
	}

	for _, payment := range unpaid {
		if !checker.IsOverdue(payment, today) {
			continue
		}

		email := Email{To: payment.MemberEmail, Subject: "Your payment is overdue"}
		if err := sender.Send(ctx, email); err != nil {
			return fmt.Errorf("send overdue reminder to %s: %w", payment.MemberEmail, err)
		}
	}

	return nil
}
