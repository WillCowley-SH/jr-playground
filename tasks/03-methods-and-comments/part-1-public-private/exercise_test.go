package premium_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	premium "brightcare/methods/part-1-public-private"
)

// These tests use the package from outside, like real callers do. Whatever
// they use must stay exported. Everything else can be private.

func TestFamilyMonthlyPremium_ShouldApplyDiscount_WhenThreeOrMorePeople(t *testing.T) {
	// Act
	pence, found := premium.FamilyMonthlyPremium(premium.PlanEssential, []int{35, 33, 8})

	// Assert
	assert.True(t, found)
	assert.Equal(t, 4050, pence)
}

func TestFamilyMonthlyPremium_ShouldNotApplyDiscount_WhenTwoPeople(t *testing.T) {
	// Act
	pence, found := premium.FamilyMonthlyPremium(premium.PlanEssential, []int{35, 33})

	// Assert
	assert.True(t, found)
	assert.Equal(t, 3000, pence)
}

func TestFamilyMonthlyPremium_ShouldReturnFalse_WhenPlanDoesNotExist(t *testing.T) {
	// Act
	_, found := premium.FamilyMonthlyPremium("gold", []int{35})

	// Assert
	assert.False(t, found)
}
