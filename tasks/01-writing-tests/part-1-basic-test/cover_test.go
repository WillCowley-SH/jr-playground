package claims

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoverFor_ShouldReturnLimit_WhenTreatmentIsOnPolicy(t *testing.T) {
	// Arrange
	policy := Policy{
		Plan: "plus",
		LimitsPence: map[string]int{
			"check-up": 6000,
			"filling":  15000,
			"x-ray":    8000,
		},
	}

	// Act
	limit, covered := CoverFor(policy, "filling")

	// Assert
	assert.True(t, covered)
	assert.Equal(t, 15000, limit)
}

func TestCoverFor_ShouldReturnLimit_WhenTreatmentIsTypedDifferently(t *testing.T) {
	// Arrange
	policy := Policy{
		Plan: "plus",
		LimitsPence: map[string]int{
			"check-up": 6000,
			"filling":  15000,
		},
	}
	typedOnClaimForm := "  Check-Up "

	// Act
	limit, covered := CoverFor(policy, typedOnClaimForm)

	// Assert
	assert.True(t, covered)
	assert.Equal(t, 6000, limit)
}

// There's nothing to set up here, so there's no Arrange.
func TestCoverFor_ShouldReturnNotCovered_WhenPolicyIsEmpty(t *testing.T) {
	// Act
	limit, covered := CoverFor(Policy{}, "filling")

	// Assert
	assert.False(t, covered)
	assert.Zero(t, limit)
}

// ✏️ YOUR TURN: write TestCoverFor_ShouldReturnNotCovered_WhenTreatmentIsNotOnPolicy below.
