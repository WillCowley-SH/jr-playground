// Package cover tracks how much of a member's cover they've used.
package cover

import (
	"slices"
	"time"
)

// Claim is one bill a member has sent in.
type Claim struct {
	ID          string
	AmountPence int
	PaidAt      time.Time
}

// Dentist is a practice that sends us claims.
type Dentist struct {
	PracticeName string
}

// MarkAllPaid changes the claims in the slice you pass in. It doesn't return
// new ones.
func MarkAllPaid(claims []Claim, paidAt time.Time) {
	for index := range claims {
		claims[index].PaidAt = paidAt
	}
}

// Ledger keeps the claims paid in a payments run.
type Ledger struct {
	claims []Claim
}

// Add keeps its own copy of the claim, so changing yours afterwards doesn't
// change the ledger.
func (ledger *Ledger) Add(claim Claim) {
	ledger.claims = append(ledger.claims, claim)
}

// Claims returns a copy of the paid claims, so callers can't change the
// ledger's own list.
func (ledger *Ledger) Claims() []Claim {
	return slices.Clone(ledger.claims)
}

// PracticeNameFor returns the practice name of a claim's dentist, and false if
// the claim has no dentist (for example, a claim sent in by the member).
func PracticeNameFor(dentist *Dentist) (string, bool) {
	if dentist == nil {
		return "", false
	}

	return dentist.PracticeName, true
}
