// Package lapse decides when a member's plan lapses for missed payments.
package lapse

import (
	"context"
	"fmt"
	"time"
)

// GraceDays is how long after a missed payment a plan stays active.
// Source: DPI-412, agreed with the compliance team.
const GraceDays = 14

// Member is a BrightCare member as the payments service sees them.
type Member struct {
	ID    string
	Email string
	// MissedPaymentAt is when the first unpaid premium was due. It's the zero
	// time when every premium has been paid.
	MissedPaymentAt time.Time
}

// Notifier tells a member about their plan. It's an interface so tests can use
// a fake that records messages instead of sending them.
//
// Implemented by:
//   - SendLapseWarning: [EmailNotifier.SendLapseWarning]
type Notifier interface {
	SendLapseWarning(ctx context.Context, member Member, lapsesOn time.Time) error
}

// EmailNotifier is the real Notifier, used everywhere except tests.
type EmailNotifier struct{}

// SendLapseWarning shows lapsesOn to the member as a date only, never a time.
func (notifier EmailNotifier) SendLapseWarning(ctx context.Context, member Member, lapsesOn time.Time) error {
	// Sending is out of scope for this task.
	return nil
}

// LapsesOn returns the day the member's plan lapses, and false if they're up
// to date with payments.
func LapsesOn(member Member) (time.Time, bool) {
	if member.MissedPaymentAt.IsZero() {
		return time.Time{}, false
	}

	// The grace period counts from the due date, not from when we noticed the
	// payment was missed, so a slow payments run doesn't give extra days.
	return member.MissedPaymentAt.AddDate(0, 0, GraceDays), true
}

// WarnIfLapsing does nothing for members who are up to date, so the job can
// safely call it for everyone.
func WarnIfLapsing(ctx context.Context, notifier Notifier, member Member) error {
	lapsesOn, isLapsing := LapsesOn(member)
	if !isLapsing {
		return nil
	}

	// TODO(DPI-430): stop warning twice when the job runs twice in a day.
	if err := notifier.SendLapseWarning(ctx, member, lapsesOn); err != nil {
		return fmt.Errorf("warn member %s of lapse: %w", member.ID, err)
	}

	return nil
}
