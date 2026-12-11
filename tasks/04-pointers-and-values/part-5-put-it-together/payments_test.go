package payments

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRun_SettleAll_ShouldAddUpWhatWasPaid(t *testing.T) {
	// Arrange
	runAt := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	run := NewRun(&runAt)
	dentist := "D-1"
	first, second := 9500, 3000
	run.Add(Payment{ClaimID: "C-1", DentistID: &dentist, AmountPence: &first})
	run.Add(Payment{ClaimID: "C-2", DentistID: &dentist, AmountPence: &second})

	// Act
	run.SettleAll()

	// Assert
	assert.Equal(t, 12500, run.SettledPence)
}
