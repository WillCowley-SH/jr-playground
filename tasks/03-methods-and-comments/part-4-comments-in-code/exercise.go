package lapse

import "time"

// ✏️ YOUR TURN: fix every comment in this file. Remove the ones that add
// nothing, and fix or add the ones that should be there.

// Reinstatement is a reinstatement.
type Reinstatement struct {
	// The member ID.
	MemberID string
	// Amount
	OwedPence int
	PaidAt    time.Time
}

// CanReinstate checks if the member can be reinstated.
func CanReinstate(reinstatement Reinstatement, lapsedOn time.Time) bool {
	// check if they've paid
	if reinstatement.PaidAt.IsZero() {
		// return false
		return false
	}

	// if reinstatement.OwedPence > 0 {
	// 	return false
	// }

	// TODO: what about part payments?

	// 30 days
	deadline := lapsedOn.AddDate(0, 0, 30)

	// check the date is before the deadline
	return !reinstatement.PaidAt.After(deadline)
}
