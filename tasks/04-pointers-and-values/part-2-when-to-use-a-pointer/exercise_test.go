package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLimitFor_ShouldUsePlanLimit_WhenNoManualLimit(t *testing.T) {
	// Arrange
	claimant := Claimant{MemberID: "M-1001", ManualLimitPence: -1}

	// Act and assert
	assert.Equal(t, 100000, LimitFor(claimant, 100000))
}

func TestLimitFor_ShouldUseManualLimit_WhenSet(t *testing.T) {
	// Arrange
	claimant := Claimant{MemberID: "M-1001", ManualLimitPence: 20000}

	// Act and assert
	assert.Equal(t, 20000, LimitFor(claimant, 100000))
}

func TestLimitFor_ShouldUseManualLimit_WhenSetToZero(t *testing.T) {
	// Arrange
	claimant := Claimant{MemberID: "M-1001", ManualLimitPence: 0}

	// Act and assert
	assert.Equal(t, 0, LimitFor(claimant, 100000))
}
