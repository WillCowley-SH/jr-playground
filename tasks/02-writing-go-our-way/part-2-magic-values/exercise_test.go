package renewal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExcessFor(t *testing.T) {
	// Arrange
	tests := []struct {
		name       string
		plan       string
		age        int
		wantExcess int
	}{
		{name: "essential adult pays £50", plan: "essential", age: 40, wantExcess: 5000},
		{name: "plus adult pays £25", plan: "plus", age: 40, wantExcess: 2500},
		{name: "premium adult pays nothing", plan: "premium", age: 40, wantExcess: 0},
		{name: "kids plan pays nothing", plan: "kids", age: 9, wantExcess: 0},
		{name: "under 18 pays nothing on any plan", plan: "essential", age: 17, wantExcess: 0},
		{name: "unknown plan returns -1", plan: "gold", age: 40, wantExcess: -1},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			excess := ExcessFor(testCase.plan, testCase.age)

			// Assert
			assert.Equal(t, testCase.wantExcess, excess)
		})
	}
}
