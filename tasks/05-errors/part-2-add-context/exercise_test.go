package membership

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChangePlan_ShouldReturnErrUnknownPlan_WhenPlanDoesNotExist(t *testing.T) {
	// Arrange
	store := NewStore(Member{ID: "M-1001", Plan: "plus"})

	// Act
	err := ChangePlan(store, "M-1001", "gold")

	// Assert
	assert.ErrorIs(t, err, ErrUnknownPlan)
}

func TestChangePlan_ShouldReturnErrMemberNotFound_WhenNoSuchMember(t *testing.T) {
	// Arrange
	store := NewStore()

	// Act
	err := ChangePlan(store, "M-9999", "plus")

	// Assert
	assert.ErrorIs(t, err, ErrMemberNotFound)
}

func TestChangePlan_ShouldReturnSaveError_WhenSaveFails(t *testing.T) {
	// Arrange
	databaseDown := errors.New("database unavailable")
	store := NewStore(Member{ID: "M-1001", Plan: "plus"})
	store.failSavesWith = databaseDown

	// Act
	err := ChangePlan(store, "M-1001", "premium")

	// Assert
	assert.ErrorIs(t, err, databaseDown)
}
