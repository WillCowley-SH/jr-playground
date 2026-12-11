package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPolicy_RecordClaim_ShouldReduceRemaining(t *testing.T) {
	// Arrange
	policy := Policy{MemberID: "M-1001", AnnualLimitPence: 100000}

	// Act
	policy.RecordClaim(30000)
	policy.RecordClaim(5000)

	// Assert
	assert.Equal(t, 65000, policy.RemainingPence())
}
