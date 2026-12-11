package reminders

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

// ✏️ YOUR TURN: these pass the same things around, and one reaches for a
// global. Turn them into methods on Service, and wire everything in main.

// welcomeSender sends welcome emails. It's set up when the program starts.
var welcomeSender EmailSender

func init() {
	welcomeSender = NewSMTPSender(os.Getenv("SMTP_HOST"))
}

// SendWelcome emails a new member.
func SendWelcome(ctx context.Context, memberEmail string) error {
	if err := welcomeSender.Send(ctx, Email{To: memberEmail, Subject: "Welcome to BrightCare"}); err != nil {
		return fmt.Errorf("send welcome to %s: %w", memberEmail, err)
	}
	return nil
}

// SendCardExpiring emails a member whose payment card is about to expire.
func SendCardExpiring(ctx context.Context, sender EmailSender, logger *slog.Logger, memberEmail string) {
	if err := sender.Send(ctx, Email{To: memberEmail, Subject: "Your card is about to expire"}); err != nil {
		logger.Error("card expiring email failed", "member_email", memberEmail, "error", err)
	}
}
