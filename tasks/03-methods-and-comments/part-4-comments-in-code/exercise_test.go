package lapse

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var lapsedOn = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestCanReinstate_ShouldReturnTrue_WhenPaidWithinThirtyDays(t *testing.T) {
	// Arrange
	reinstatement := Reinstatement{MemberID: "M-1001", OwedPence: 4800, PaidAt: lapsedOn.AddDate(0, 0, 30)}

	// Act and assert
	assert.True(t, CanReinstate(reinstatement, lapsedOn))
}

func TestCanReinstate_ShouldReturnFalse_WhenPaidAfterThirtyDays(t *testing.T) {
	// Arrange
	reinstatement := Reinstatement{MemberID: "M-1001", OwedPence: 4800, PaidAt: lapsedOn.AddDate(0, 0, 31)}

	// Act and assert
	assert.False(t, CanReinstate(reinstatement, lapsedOn))
}

func TestCanReinstate_ShouldReturnFalse_WhenNotPaid(t *testing.T) {
	// Arrange
	reinstatement := Reinstatement{MemberID: "M-1001", OwedPence: 4800}

	// Act and assert
	assert.False(t, CanReinstate(reinstatement, lapsedOn))
}
