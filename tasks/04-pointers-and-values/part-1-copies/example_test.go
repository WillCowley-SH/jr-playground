package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithClaimPaid_ShouldReturnPolicyWithClaimAdded(t *testing.T) {
	// Arrange
	policy := Policy{MemberID: "M-1001", AnnualLimitPence: 100000, UsedPence: 20000}

	// Act
	updated := WithClaimPaid(policy, 5000)

	// Assert
	assert.Equal(t, 25000, updated.UsedPence)
}

func TestWithClaimPaid_ShouldLeaveOriginalAlone(t *testing.T) {
	// Arrange
	policy := Policy{MemberID: "M-1001", AnnualLimitPence: 100000, UsedPence: 20000}

	// Act
	WithClaimPaid(policy, 5000)

	// Assert
	assert.Equal(t, 20000, policy.UsedPence)
}
