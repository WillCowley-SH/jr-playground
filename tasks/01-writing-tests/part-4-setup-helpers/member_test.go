package claims

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// claimDay is the day every test makes its claim on. Tests use a fixed date,
// never time.Now(), so they give the same result whenever they run.
var claimDay = time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)

// setupMember returns a member who can claim on claimDay: on a plan since
// January, not suspended, nothing owed. Pass changes to adjust it for one
// test, for example:
//
//	setupMember(t, func(member *Member) { member.IsSuspended = true })
func setupMember(t *testing.T, changes ...func(*Member)) Member {
	t.Helper()

	member := Member{
		ID:           "M-1001",
		Name:         "Sam Patel",
		Plan:         "plus",
		PlanStart:    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		IsSuspended:  false,
		ArrearsPence: 0,
	}
	for _, change := range changes {
		change(&member)
	}
	return member
}

func TestCanClaim_ShouldReturnTrue_WhenMemberIsInGoodStanding(t *testing.T) {
	// Arrange
	member := setupMember(t)

	// Act
	got := CanClaim(member, claimDay)

	// Assert
	assert.True(t, got)
}

func TestCanClaim_ShouldReturnFalse_WhenMemberIsSuspended(t *testing.T) {
	// Arrange
	member := setupMember(t, func(member *Member) {
		member.IsSuspended = true
	})

	// Act
	got := CanClaim(member, claimDay)

	// Assert
	assert.False(t, got)
}

func TestCanClaim_ShouldReturnFalse_WhenMemberOwesPremiums(t *testing.T) {
	// Arrange
	member := setupMember(t, func(member *Member) {
		member.ArrearsPence = 1500
	})

	// Act
	got := CanClaim(member, claimDay)

	// Assert
	assert.False(t, got)
}

func TestCanClaim_ShouldReturnFalse_WhenInWaitingPeriod(t *testing.T) {
	// Arrange
	member := setupMember(t, func(member *Member) {
		member.PlanStart = claimDay.AddDate(0, 0, -30)
	})

	// Act
	got := CanClaim(member, claimDay)

	// Assert
	assert.False(t, got)
}

// ✏️ YOUR TURN: add your two waiting-period tests here.
