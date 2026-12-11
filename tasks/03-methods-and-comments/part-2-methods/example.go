// Package policy holds a member's cover for the year.
package policy

import "slices"

// Policy is the cover a member has this year.
type Policy struct {
	MemberID          string
	CoveredTreatments []string
	AnnualLimitPence  int
	UsedPence         int
}

// RemainingPence can be negative: the claims team can pay over the limit by
// hand, for example after a complaint.
func (policy Policy) RemainingPence() int {
	return policy.AnnualLimitPence - policy.UsedPence
}

// HasReachedLimit is true once nothing more can be paid this year, including
// when the limit has been overpaid by hand.
func (policy Policy) HasReachedLimit() bool {
	return policy.RemainingPence() <= 0
}

// Covers matches the treatment name exactly. Callers tidy up names from the
// claim form (case, spaces) before asking.
func (policy Policy) Covers(treatment string) bool {
	return slices.Contains(policy.CoveredTreatments, treatment)
}

// TotalUsedPence adds up what's been paid out across several policies, for
// example everyone on a family plan.
func TotalUsedPence(policies []Policy) int {
	total := 0

	for _, policy := range policies {
		total += policy.UsedPence
	}

	return total
}
