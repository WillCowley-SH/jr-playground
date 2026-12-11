package renewal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestNeedsManualReview_ShouldReturnTrue_WhenMemberIsSuspended(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", JoinedAt: today.AddDate(-2, 0, 0), IsSuspended: true}
	claim := Claim{MemberID: "M-1001", AmountPence: 1000, SubmittedAt: today}

	// Act
	needsReview := NeedsManualReview(claim, member, true)

	// Assert
	assert.True(t, needsReview)
}

func TestNeedsManualReview_ShouldReturnFalse_WhenNewMemberClaimsForCheckUp(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", JoinedAt: today.AddDate(0, 0, -10)}
	claim := Claim{MemberID: "M-1001", AmountPence: 6000, SubmittedAt: today}

	// Act
	needsReview := NeedsManualReview(claim, member, true)

	// Assert
	assert.False(t, needsReview)
}

func TestClaimsForMember_ShouldReturnOnlyThatMembersClaims(t *testing.T) {
	// Arrange
	claims := []Claim{{MemberID: "M-1001"}, {MemberID: "M-2002"}, {MemberID: "M-1001"}}

	// Act
	memberClaims := ClaimsForMember(claims, "M-1001")

	// Assert
	assert.Len(t, memberClaims, 2)
}
