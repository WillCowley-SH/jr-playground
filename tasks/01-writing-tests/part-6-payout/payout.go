// Package claims works out what BrightCare pays a member for a claim.
package claims

import "errors"

// Errors that Payout can return. Tests check for these with errors.Is,
// so the wording of the message can change without breaking them.
var (
	ErrInvalidAmount = errors.New("claim amount must be more than zero")
	ErrNotCovered    = errors.New("treatment is not covered by this policy")
	ErrLimitReached  = errors.New("annual limit already used up")
)

// Claim is one bill a member has sent in.
type Claim struct {
	Treatment string
	// AmountPence is the bill total. Money is kept in whole pence so sums
	// never pick up floating-point rounding errors.
	AmountPence int
}

// Policy is the cover a member has this year.
type Policy struct {
	CoveredTreatments []string
	// ExcessPence is taken off every claim before we pay anything.
	ExcessPence int
	// AnnualLimitPence is the most we pay in a policy year.
	AnnualLimitPence int
	// UsedPence is how much of the annual limit has already been paid out.
	UsedPence int
}

// Payout works out how much to pay for a claim, in pence.
//
// The rules, in order:
//  1. The claim amount must be more than zero.
//  2. The treatment must be on the policy.
//  3. The excess is taken off the claim amount.
//  4. A claim at or below the excess pays nothing (0, not an error).
//  5. The payout is capped at whatever is left of the annual limit.
//  6. If the annual limit is already used up, the claim is refused.
func Payout(claim Claim, policy Policy) (int, error) {
	if claim.AmountPence <= 0 {
		return 0, ErrInvalidAmount
	}
	if !IsCovered(policy, claim.Treatment) {
		return 0, ErrNotCovered
	}

	remaining := policy.AnnualLimitPence - policy.UsedPence
	if remaining <= 0 {
		return 0, ErrLimitReached
	}

	payout := claim.AmountPence - policy.ExcessPence
	return min(payout, remaining), nil
}
