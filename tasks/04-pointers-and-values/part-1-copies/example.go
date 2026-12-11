// Package cover tracks how much of a member's cover they've used.
package cover

// Policy is the cover a member has this year.
type Policy struct {
	MemberID         string
	AnnualLimitPence int
	UsedPence        int
}

// WithClaimPaid returns a copy of the policy with a paid claim added to what's
// been used. The policy you pass in is left exactly as it was.
func WithClaimPaid(policy Policy, amountPence int) Policy {
	policy.UsedPence += amountPence

	return policy
}
