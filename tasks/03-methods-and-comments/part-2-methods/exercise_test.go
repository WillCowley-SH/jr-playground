package policy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var submittedAt = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestClaimIsPaid_ShouldReturnFalse_WhenNotPaid(t *testing.T) {
	// Arrange
	claim := Claim{ID: "C-1", AmountPence: 5000, SubmittedAt: submittedAt}

	// Act and assert
	assert.False(t, ClaimIsPaid(claim))
}

func TestClaimDaysToPay_ShouldReturnDays_WhenPaid(t *testing.T) {
	// Arrange
	claim := Claim{ID: "C-1", AmountPence: 5000, SubmittedAt: submittedAt, PaidAt: submittedAt.AddDate(0, 0, 4)}

	// Act
	days, isPaid := ClaimDaysToPay(claim)

	// Assert
	assert.True(t, isPaid)
	assert.Equal(t, 4, days)
}

func TestGetClaimAmount_ShouldReturnAmount(t *testing.T) {
	// Arrange
	claim := Claim{ID: "C-1", AmountPence: 5000}

	// Act and assert
	assert.Equal(t, 5000, GetClaimAmount(claim))
}
