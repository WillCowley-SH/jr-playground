package membership

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunCancellations_ShouldCancelEveryMember(t *testing.T) {
	// Arrange
	logger, _ := setupLogger(t)
	store := NewStore(Member{ID: "M-1001"}, Member{ID: "M-1002"})

	// Act
	RunCancellations(logger, store, []string{"M-1001", "M-1002"})

	// Assert
	first, _ := store.Member("M-1001")
	second, _ := store.Member("M-1002")
	assert.True(t, first.IsCancelled)
	assert.True(t, second.IsCancelled)
}

// ✏️ YOUR TURN: add your test for how many times a failure is logged here.
