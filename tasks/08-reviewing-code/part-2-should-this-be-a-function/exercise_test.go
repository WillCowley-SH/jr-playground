package approval

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These check behaviour only, so they keep passing whatever you fold in.

func TestApproveReferral_ShouldCapPayment_WhenFeeIsOverCap(t *testing.T) {
	// Act
	decision, err := ApproveReferral(Referral{ID: "R-1", SpecialistFee: 40000})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, ReferralDecision{ReferralID: "R-1", IsApproved: true, PayablePence: 25000}, decision)
}

func TestApproveReferral_ShouldReturnError_WhenFeeIsZero(t *testing.T) {
	// Act
	_, err := ApproveReferral(Referral{ID: "R-1"})

	// Assert
	assert.ErrorIs(t, err, ErrInvalidAmount)
}

func TestQueueOrder_ShouldPutFastTrackedFirst(t *testing.T) {
	// Arrange
	referrals := []Referral{{ID: "R-1"}, {ID: "R-2", IsUrgent: true}, {ID: "R-3", DaysWaiting: 200}}

	// Act
	ordered := QueueOrder(referrals)

	// Assert
	assert.Equal(t, "R-2", ordered[0].ID)
	assert.Equal(t, "R-3", ordered[1].ID)
	assert.Equal(t, "R-1", ordered[2].ID)
}

func TestReferralNotice_ShouldSayFastTracked_WhenUrgent(t *testing.T) {
	// Act and assert
	assert.Equal(t, "Your referral has been fast-tracked.", ReferralNotice(Referral{IsUrgent: true}))
}
