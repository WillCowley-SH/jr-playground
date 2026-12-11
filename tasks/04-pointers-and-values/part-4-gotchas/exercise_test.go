package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReferralQueue_Waiting_ShouldReturnEveryReferralAdded(t *testing.T) {
	// Arrange
	queue := ReferralQueue{}
	queue.Add(Referral{ID: "R-1"})
	queue.Add(Referral{ID: "R-2"})

	// Act and assert
	assert.Len(t, queue.Waiting(), 2)
}

// ✏️ YOUR TURN: add a test for each bug here.
