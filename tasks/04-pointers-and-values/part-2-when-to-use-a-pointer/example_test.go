package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExcessFor_ShouldUsePlanExcess_WhenNoOverride(t *testing.T) {
	// Arrange
	member := Member{ID: "M-1001"}

	// Act and assert
	assert.Equal(t, 2500, ExcessFor(member, 2500))
}

func TestExcessFor_ShouldUseOverride_WhenOverrideIsZero(t *testing.T) {
	// Arrange
	noExcess := 0
	member := Member{ID: "M-1001", ExcessOverridePence: &noExcess}

	// Act and assert
	assert.Equal(t, 0, ExcessFor(member, 2500))
}
