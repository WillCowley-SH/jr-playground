package membership

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestRenew_ShouldSayWhichMember_WhenMemberNotFound(t *testing.T) {
	// Arrange
	store := NewStore()

	// Act
	err := Renew(store, "M-9999", today)

	// Assert
	assert.ErrorIs(t, err, ErrMemberNotFound)
	assert.EqualError(t, err, "renew member M-9999: member not found")
}

func TestRenew_ShouldKeepOriginalError_WhenSaveFails(t *testing.T) {
	// Arrange
	databaseDown := errors.New("database unavailable")
	store := NewStore(Member{ID: "M-1001"})
	store.failSavesWith = databaseDown

	// Act
	err := Renew(store, "M-1001", today)

	// Assert
	assert.ErrorIs(t, err, databaseDown)
	assert.EqualError(t, err, "renew member M-1001: save: database unavailable")
}
