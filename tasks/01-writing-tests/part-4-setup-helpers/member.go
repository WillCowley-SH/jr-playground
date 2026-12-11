// Package claims works out what BrightCare pays its members.
package claims

import "time"

// WaitingPeriodDays is how long after joining a member must wait before they
// can claim. Source: the 2026 plan summary.
const WaitingPeriodDays = 90

// Member is a BrightCare member as the claims service sees them.
type Member struct {
	ID          string
	Name        string
	Plan        string
	PlanStart   time.Time
	IsSuspended bool
	// ArrearsPence is how much the member owes in unpaid premiums.
	ArrearsPence int
}

// CanClaim reports whether a member can make a claim on the given day. They
// can't if their policy is suspended, if they owe premiums, or if they're
// still in the waiting period after joining.
func CanClaim(member Member, on time.Time) bool {
	if member.IsSuspended || member.ArrearsPence > 0 {
		return false
	}
	firstClaimDay := member.PlanStart.AddDate(0, 0, WaitingPeriodDays)
	return !on.Before(firstClaimDay)
}
