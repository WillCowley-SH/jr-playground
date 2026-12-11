package policy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPolicy_RemainingPence_ShouldReturnLimitLessUsed(t *testing.T) {
	// Arrange
	policy := Policy{AnnualLimitPence: 100000, UsedPence: 30000}

	// Act
	remaining := policy.RemainingPence()

	// Assert
	assert.Equal(t, 70000, remaining)
}

func TestPolicy_HasReachedLimit_ShouldReturnTrue_WhenAllOfLimitIsUsed(t *testing.T) {
	// Arrange
	policy := Policy{AnnualLimitPence: 100000, UsedPence: 100000}

	// Act and assert
	assert.True(t, policy.HasReachedLimit())
}

func TestTotalUsedPence_ShouldAddUpEveryPolicy(t *testing.T) {
	// Arrange
	policies := []Policy{{UsedPence: 1000}, {UsedPence: 2500}}

	// Act
	total := TotalUsedPence(policies)

	// Assert
	assert.Equal(t, 3500, total)
}
