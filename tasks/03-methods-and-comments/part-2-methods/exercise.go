package policy

import "time"

// ✏️ YOUR TURN: these are all about one Claim. Turn them into methods on
// Claim, and drop anything that doesn't earn its place.

// Claim is one bill a member has sent in.
type Claim struct {
	ID          string
	AmountPence int
	SubmittedAt time.Time
	PaidAt      time.Time
}

// ClaimIsPaid reports whether the claim has been paid.
func ClaimIsPaid(c Claim) bool {
	return !c.PaidAt.IsZero()
}

// ClaimDaysToPay returns how many whole days the claim took to pay, and false
// if it hasn't been paid yet.
func ClaimDaysToPay(c Claim) (int, bool) {
	if !ClaimIsPaid(c) {
		return 0, false
	}
	return int(c.PaidAt.Sub(c.SubmittedAt).Hours() / 24), true
}

// GetClaimAmount returns the claim's amount in pence.
func GetClaimAmount(c Claim) int {
	return c.AmountPence
}
