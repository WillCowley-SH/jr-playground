package reminders

import (
	"context"
	"fmt"
	"time"
)

// ✏️ YOUR TURN: write the fakes and tests for this in exercise_test.go. The
// doc comment says what it should do. Does it?

// RenewalNoticeDays is how many days before renewal the notice goes out.
const RenewalNoticeDays = 30

// Member is a BrightCare member.
type Member struct {
	Email                string
	RenewalDate          time.Time
	HasOptedOutOfNotices bool
}

// MemberStore reads members. It's an interface so tests can use a fake
// instead of the database.
type MemberStore interface {
	RenewingOn(ctx context.Context, date time.Time) ([]Member, error)
}

// SendRenewalNotices emails every member whose plan renews RenewalNoticeDays
// from today, unless they've opted out. If an email fails it carries on with
// the rest, and returns the failures at the end.
func SendRenewalNotices(ctx context.Context, members MemberStore, sender EmailSender, today time.Time) error {
	renewing, err := members.RenewingOn(ctx, today.AddDate(0, 0, RenewalNoticeDays))
	if err != nil {
		return fmt.Errorf("send renewal notices: %w", err)
	}

	for _, member := range renewing {
		if member.HasOptedOutOfNotices {
			continue
		}

		email := Email{To: member.Email, Subject: "Your plan renews soon"}
		if err := sender.Send(ctx, email); err != nil {
			return fmt.Errorf("send renewal notice to %s: %w", member.Email, err)
		}
	}

	return nil
}
