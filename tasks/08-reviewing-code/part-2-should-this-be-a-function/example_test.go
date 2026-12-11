package approval

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The maths lives in payableFor, so that's where the detailed tests go: every
// rule, and the edges between them.
func TestPayableFor(t *testing.T) {
	// Arrange
	tests := []struct {
		name        string
		claim       Claim
		policy      Policy
		wantPayable int
	}{
		{
			name:        "takes off the excess",
			claim:       Claim{Treatment: "filling", AmountPence: 10000},
			policy:      Policy{AnnualLimitPence: 100000, ExcessPence: 2500},
			wantPayable: 7500,
		},
		{
			name:        "pays nothing when the claim is below the excess",
			claim:       Claim{Treatment: "filling", AmountPence: 2000},
			policy:      Policy{AnnualLimitPence: 100000, ExcessPence: 2500},
			wantPayable: 0,
		},
		{
			name:        "takes the co-payment off after the excess",
			claim:       Claim{Treatment: "filling", AmountPence: 12500},
			policy:      Policy{AnnualLimitPence: 100000, ExcessPence: 2500, CoPaymentPercent: 20},
			wantPayable: 8000,
		},
		{
			name:        "caps at the treatment's own limit",
			claim:       Claim{Treatment: "hygienist", AmountPence: 12500},
			policy:      Policy{AnnualLimitPence: 100000, TreatmentLimitsPence: map[string]int{"hygienist": 6000}},
			wantPayable: 6000,
		},
		{
			name:        "caps at what's left of the year's limit",
			claim:       Claim{Treatment: "filling", AmountPence: 10000},
			policy:      Policy{AnnualLimitPence: 100000, UsedPence: 97000},
			wantPayable: 3000,
		},
		{
			name:        "applies every rule in order",
			claim:       Claim{Treatment: "hygienist", AmountPence: 12500},
			policy:      Policy{AnnualLimitPence: 100000, UsedPence: 96000, ExcessPence: 2500, CoPaymentPercent: 20, TreatmentLimitsPence: map[string]int{"hygienist": 6000}},
			wantPayable: 4000,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			payable := payableFor(testCase.claim, testCase.policy)

			// Assert
			assert.Equal(t, testCase.wantPayable, payable)
		})
	}
}

// Approve's tests check the decision it makes. The amount comes from
// payableFor, which is tested above, so one approved case is enough here.
func TestApprove_ShouldApproveWithPayableAmount_WhenNoPreAuthNeeded(t *testing.T) {
	// Arrange
	claim := Claim{ID: "C-1", Treatment: "filling", AmountPence: 10000}
	policy := Policy{AnnualLimitPence: 100000, ExcessPence: 2500}

	// Act
	decision, err := Approve(claim, policy)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, Decision{ClaimID: "C-1", IsApproved: true, PayablePence: 7500}, decision)
}

func TestApprove_ShouldHoldForPreAuth_WhenTreatmentNeedsIt(t *testing.T) {
	// Act
	decision, err := Approve(Claim{ID: "C-1", Treatment: "crown", AmountPence: 30000}, Policy{AnnualLimitPence: 100000})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, Decision{ClaimID: "C-1", NeedsPreAuth: true}, decision)
}

func TestApprove_ShouldHoldForPreAuth_WhenAmountIsOverThreshold(t *testing.T) {
	// Act
	decision, err := Approve(Claim{ID: "C-1", Treatment: "filling", AmountPence: 45000}, Policy{AnnualLimitPence: 100000})

	// Assert
	require.NoError(t, err)
	assert.True(t, decision.NeedsPreAuth)
}

func TestApprove_ShouldReturnError_WhenAmountIsZero(t *testing.T) {
	// Act
	_, err := Approve(Claim{ID: "C-1", Treatment: "filling"}, Policy{AnnualLimitPence: 100000})

	// Assert
	assert.ErrorIs(t, err, ErrInvalidAmount)
}

func TestFormHint_ShouldWarn_WhenAmountIsOverPreAuthThreshold(t *testing.T) {
	// Act and assert
	assert.NotEqual(t, "", FormHint(Claim{Treatment: "filling", AmountPence: 45000}))
}
