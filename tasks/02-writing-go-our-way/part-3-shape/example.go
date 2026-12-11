// Package renewal works out when BrightCare members' plans renew.
package renewal

import "time"

// ManualReviewOverPence is the claim amount above which a person checks it
// before it's paid. Source: the 2026 claims process on Confluence.
const ManualReviewOverPence = 50000

// NewMemberDays is how long a new member's claims get a person's check, because
// most claims made in bad faith come in a plan's first few months.
// Source: the 2026 claims process on Confluence.
const NewMemberDays = 90

// Member holds only what a claims check needs to know about a member.
type Member struct {
	ID          string
	JoinedAt    time.Time
	IsSuspended bool
}

// Claim is one bill a member has sent in.
type Claim struct {
	MemberID    string
	AmountPence int
	SubmittedAt time.Time
}

// NeedsManualReview reports whether a person should check a claim before
// it's paid: the member is suspended, the claim is large, or a new member is
// claiming for something other than a check-up.
func NeedsManualReview(claim Claim, member Member, isCheckUp bool) bool {
	if member.IsSuspended {
		return true
	}

	if claim.AmountPence > ManualReviewOverPence {
		return true
	}

	newMemberUntil := member.JoinedAt.AddDate(0, 0, NewMemberDays)
	isNewMember := claim.SubmittedAt.Before(newMemberUntil)

	return isNewMember && !isCheckUp
}

// ClaimsForMember keeps the claims in the order they were sent in, and returns
// nil (not an empty slice) when the member has none.
func ClaimsForMember(claims []Claim, memberID string) []Claim {
	var memberClaims []Claim

	for _, claim := range claims {
		if claim.MemberID != memberID {
			continue
		}

		memberClaims = append(memberClaims, claim)
	}

	return memberClaims
}
