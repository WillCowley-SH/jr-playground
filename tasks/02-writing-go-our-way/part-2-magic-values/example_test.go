package renewal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestReminderFor_ShouldReturnFinalReminder_WhenSevenDaysAreLeft(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", Status: PlanStatusActive, RenewalDate: today.AddDate(0, 0, FinalReminderDays)}

	// Act
	template, hasReminder := ReminderFor(member, today)

	// Assert
	assert.True(t, hasReminder)
	assert.Equal(t, TemplateFinalReminder, template)
}

func TestReminderFor_ShouldReturnNothing_WhenPlanIsCancelled(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001", Status: PlanStatusCancelled, RenewalDate: today.AddDate(0, 0, FinalReminderDays)}

	// Act
	_, hasReminder := ReminderFor(member, today)

	// Assert
	assert.False(t, hasReminder)
}

func TestFindMember_ShouldReturnFalse_WhenNoMemberHasTheID(t *testing.T) {
	// Arrange
	members := []Member{{ID: "M-1001"}, {ID: "M-1002"}}

	// Act
	_, found := FindMember(members, "M-9999")

	// Assert
	assert.False(t, found)
}
