package renewal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestMarkRenewed_ShouldMoveRenewalDateOnAYear_WhenMemberExists(t *testing.T) {
	// Arrange
	members := []Mbr{
		{ID: "M-1001", Sts: "active", RD: today},
		{ID: "M-1002", Sts: "lapsed", RD: today.AddDate(0, 0, -20)},
	}

	// Act
	renewed := MarkRenewed(members, "M-1002", today)

	// Assert
	assert.True(t, renewed)
	assert.Equal(t, today.AddDate(0, 0, 365), members[1].RD)
	assert.Equal(t, "active", members[1].Sts)
}

func TestMarkRenewed_ShouldReturnFalse_WhenMemberDoesNotExist(t *testing.T) {
	// Arrange
	members := []Mbr{{ID: "M-1001", Sts: "active", RD: today}}

	// Act
	renewed := MarkRenewed(members, "M-9999", today)

	// Assert
	assert.False(t, renewed)
}

func TestGetDue_ShouldReturnActiveMembersInsideWindow(t *testing.T) {
	// Arrange
	members := []Mbr{
		{ID: "M-1001", Sts: "active", RD: today.AddDate(0, 0, 10)},
		{ID: "M-1002", Sts: "active", RD: today.AddDate(0, 0, 45)},
		{ID: "M-1003", Sts: "cancelled", RD: today.AddDate(0, 0, 10)},
		{ID: "M-1004", Sts: "active", RD: today.AddDate(0, 0, 10), Opt: true},
	}

	// Act
	due := GetDue(members, today)

	// Assert
	assert.Equal(t, []string{"M-1001"}, due)
}
