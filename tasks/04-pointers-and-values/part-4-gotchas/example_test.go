package cover

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var paidAt = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestMarkAllPaid_ShouldSetEveryClaimAsPaid(t *testing.T) {
	// Arrange
	claims := []Claim{{ID: "C-1"}, {ID: "C-2"}}

	// Act
	MarkAllPaid(claims, paidAt)

	// Assert
	assert.Equal(t, paidAt, claims[0].PaidAt)
	assert.Equal(t, paidAt, claims[1].PaidAt)
}

func TestLedger_Claims_ShouldNotLetCallersChangeTheLedger(t *testing.T) {
	// Arrange
	ledger := Ledger{}
	ledger.Add(Claim{ID: "C-1", AmountPence: 5000})

	// Act
	claims := ledger.Claims()
	claims[0].AmountPence = 0

	// Assert
	assert.Equal(t, 5000, ledger.Claims()[0].AmountPence)
}

func TestPracticeNameFor_ShouldReturnFalse_WhenNoDentist(t *testing.T) {
	// Act
	_, found := PracticeNameFor(nil)

	// Assert
	assert.False(t, found)
}
