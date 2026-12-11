package quote

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRefundFor_ShouldRefundEverything_WhenCancelledInCoolingOff(t *testing.T) {
	// Act
	refund := RefundFor(28800, today, today.AddDate(0, 0, 10), 360)

	// Assert
	assert.Equal(t, 28800, refund)
}

func TestRefundFor_ShouldRefundUnusedDays_WhenCancelledAfterCoolingOff(t *testing.T) {
	// Act
	refund := RefundFor(36000, today, today.AddDate(0, 0, 90), 360)

	// Assert
	assert.Equal(t, 27000, refund)
}

func TestCancellation_IsCancelled_ShouldReturnFalse_WhenNoCancelDate(t *testing.T) {
	// Act and assert
	assert.False(t, Cancellation{PaidPence: 100, StartedAt: today}.IsCancelled())
}
