// Package approval decides whether to pay a claim, and how much.
package approval

import (
	"errors"
	"slices"
)

// ErrInvalidAmount means the claim amount isn't above zero.
var ErrInvalidAmount = errors.New("claim amount must be more than zero")

// Claim is one bill a member has sent in.
type Claim struct {
	ID          string
	Treatment   string
	AmountPence int
}

// Policy is the cover a member has this year.
type Policy struct {
	AnnualLimitPence int
	UsedPence        int
	ExcessPence      int
	// CoPaymentPercent is the share of each claim the member pays themselves,
	// after the excess. Lower-priced plans have one so their premiums stay low.
	CoPaymentPercent int
	// TreatmentLimitsPence caps what we pay for some treatments in one claim,
	// keyed by treatment. Treatments not listed have no cap of their own.
	TreatmentLimitsPence map[string]int
}

// Decision is what we've decided to do with a claim.
type Decision struct {
	ClaimID      string
	IsApproved   bool
	NeedsPreAuth bool
	PayablePence int
}

// preAuthOverPence is the claim amount above which the dentist must get our
// approval before treating. Source: DPI-640.
const preAuthOverPence = 40000

// preAuthTreatments always need approval before treating, whatever they cost,
// because they're the treatments most often claimed for when not needed.
// Source: DPI-640.
var preAuthTreatments = []string{"crown", "bridge", "implant"}

// Approve decides whether to pay a claim and how much. Claims that need
// pre-authorisation aren't approved here: a person checks them first.
func Approve(claim Claim, policy Policy) (Decision, error) {
	if claim.AmountPence <= 0 {
		return Decision{}, ErrInvalidAmount
	}

	isPreAuthTreatment := slices.Contains(preAuthTreatments, claim.Treatment)
	isOverPreAuthAmount := claim.AmountPence > preAuthOverPence
	if isPreAuthTreatment || isOverPreAuthAmount {
		return Decision{ClaimID: claim.ID, NeedsPreAuth: true}, nil
	}

	payablePence := payableFor(claim, policy)

	return Decision{ClaimID: claim.ID, IsApproved: true, PayablePence: payablePence}, nil
}

// FormHint returns the message the claim form shows under the amount box, so
// members know before they send it that a person will check their claim.
func FormHint(claim Claim) string {
	isPreAuthTreatment := slices.Contains(preAuthTreatments, claim.Treatment)
	isOverPreAuthAmount := claim.AmountPence > preAuthOverPence
	if isPreAuthTreatment || isOverPreAuthAmount {
		return "Your dentist needs our approval before this treatment."
	}

	return ""
}

// payableFor works out how much of a claim we pay. It's out of Approve because
// the rules stack up (excess, co-payment, the treatment's own cap, then what's
// left of the year's limit), and someone reading Approve only needs the answer.
func payableFor(claim Claim, policy Policy) int {
	// A claim smaller than the excess pays nothing, rather than a negative amount.
	afterExcessPence := max(claim.AmountPence-policy.ExcessPence, 0)

	coPaymentPence := afterExcessPence * policy.CoPaymentPercent / 100
	payablePence := afterExcessPence - coPaymentPence

	treatmentCapPence, hasTreatmentCap := policy.TreatmentLimitsPence[claim.Treatment]
	if hasTreatmentCap {
		payablePence = min(payablePence, treatmentCapPence)
	}

	remainingPence := policy.AnnualLimitPence - policy.UsedPence

	return min(payablePence, remainingPence)
}
