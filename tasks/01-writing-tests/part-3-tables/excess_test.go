package claims

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExcessFor(t *testing.T) {
	// Arrange
	tests := []struct {
		name       string
		plan       string
		wantExcess int
		wantFound  bool
	}{
		{name: "essential has a £50 excess", plan: "essential", wantExcess: 5000, wantFound: true},
		{name: "plus has a £25 excess", plan: "plus", wantExcess: 2500, wantFound: true},
		{name: "premium has no excess", plan: "premium", wantExcess: 0, wantFound: true},
		// ✏️ YOUR TURN: add rows here.
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			excess, found := ExcessFor(testCase.plan)

			// Assert
			assert.Equal(t, testCase.wantExcess, excess)
			assert.Equal(t, testCase.wantFound, found)
		})
	}
}
