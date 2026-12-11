// Package cover tracks how much of a member's cover they've used.
package cover

// Policy is the cover a member has this year.
type Policy struct {
	MemberID         string
	AnnualLimitPence int
	usedPence        int
}

// RecordClaim doesn't check the limit: that's decided before a claim is paid,
// and by then it has to be recorded whatever the total.
func (policy *Policy) RecordClaim(amountPence int) {
	policy.usedPence += amountPence
}

// RemainingPence can be negative if RecordClaim took the policy over its limit.
func (policy *Policy) RemainingPence() int {
	return policy.AnnualLimitPence - policy.usedPence
}
