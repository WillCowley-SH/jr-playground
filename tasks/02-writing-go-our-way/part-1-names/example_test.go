package renewal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestIsDueForReminder_ShouldReturnTrue_WhenRenewalIsInsideWindow(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", RenewalDate: today.AddDate(0, 0, 10)}

	// Act
	isDue := IsDueForReminder(member, today)

	// Assert
	assert.True(t, isDue)
}

func TestIsDueForReminder_ShouldReturnFalse_WhenMemberHasOptedOut(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", RenewalDate: today.AddDate(0, 0, 10), HasOptedOutOfReminders: true}

	// Act
	isDue := IsDueForReminder(member, today)

	// Assert
	assert.False(t, isDue)
}
