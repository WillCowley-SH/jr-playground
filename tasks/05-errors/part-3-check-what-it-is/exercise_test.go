package claimapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMessageFor_ShouldSayNotFound_WhenClaimNotFound(t *testing.T) {
	// Act and assert
	assert.Equal(t, "We couldn't find that claim.", MessageFor(ErrClaimNotFound))
}

func TestMessageFor_ShouldNameTheField_WhenAmountIsWrong(t *testing.T) {
	// Act and assert
	assert.Equal(t, "Please check the amount.", MessageFor(Validate(Claim{MemberID: "M-1001"})))
}

// ✏️ YOUR TURN: add tests with wrapped errors here.
