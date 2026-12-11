// This test file is in package premium_test, not premium, so it can only use
// what the package exports: exactly like any other code that imports it.
package premium_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	premium "brightcare/methods/part-1-public-private"
)

func TestMonthlyPremium_ShouldAddLoading_WhenMemberIsFortyOrOver(t *testing.T) {
	// Act
	pence, found := premium.MonthlyPremium(premium.PlanPlus, 40)

	// Assert
	assert.True(t, found)
	assert.Equal(t, 2880, pence)
}

func TestMonthlyPremium_ShouldReturnBasePrice_WhenMemberIsUnderForty(t *testing.T) {
	// Act
	pence, found := premium.MonthlyPremium(premium.PlanEssential, 39)

	// Assert
	assert.True(t, found)
	assert.Equal(t, 1500, pence)
}
