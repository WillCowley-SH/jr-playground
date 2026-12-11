package reminders

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// EmailSender sends email to members. It's an interface so tests can use a
// fake instead of sending real emails.
//
// Implemented by:
//   - Send: [SMTPSender.Send]
type EmailSender interface {
	Send(ctx context.Context, email Email) error
}

// PaymentStore reads payments. It's an interface so tests can use a fake
// instead of the database.
//
// Implemented by:
//   - Unpaid: [PaymentsDB.Unpaid]
type PaymentStore interface {
	Unpaid(ctx context.Context) ([]Payment, error)
}

var (
	_ EmailSender  = (*SMTPSender)(nil)
	_ PaymentStore = (*PaymentsDB)(nil)
)

// Service sends payment reminders. NewService builds it once with everything
// it needs, and its methods use those fields.
type Service struct {
	payments PaymentStore
	sender   EmailSender
	logger   *slog.Logger
}

// NewService should be called once, in main, with the real dependencies.
func NewService(payments PaymentStore, sender EmailSender, logger *slog.Logger) *Service {
	return &Service{payments: payments, sender: sender, logger: logger}
}

// SendOverdueReminders emails every member whose payment was due before today.
// It logs each failed email and carries on, and returns an error only if it
// can't read the payments at all.
func (service *Service) SendOverdueReminders(ctx context.Context, today time.Time) error {
	unpaid, err := service.payments.Unpaid(ctx)
	if err != nil {
		return fmt.Errorf("send overdue reminders: %w", err)
	}

	for _, payment := range unpaid {
		if !payment.DueAt.Before(today) {
			continue
		}

		email := Email{To: payment.MemberEmail, Subject: "Your payment is overdue"}
		if err := service.sender.Send(ctx, email); err != nil {
			service.logger.Error("overdue reminder failed", "member_email", payment.MemberEmail, "error", err)
		}
	}

	return nil
}
