package lapse

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLapsesOn_ShouldCountGraceFromDueDate(t *testing.T) {
	// Arrange
	dueAt := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	member := Member{ID: "M-1001", MissedPaymentAt: dueAt}

	// Act
	lapsesOn, isLapsing := LapsesOn(member)

	// Assert
	assert.True(t, isLapsing)
	assert.Equal(t, dueAt.AddDate(0, 0, 14), lapsesOn)
}
