package claims

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// This is the worked example. Read it before you write payout_test.go:
// your tests should follow the same shape.

func TestIsCovered(t *testing.T) {
	// Arrange
	policy := Policy{CoveredTreatments: []string{"check-up", "filling"}}

	tests := []struct {
		name      string
		treatment string
		want      bool
	}{
		{
			name:      "covers a treatment that is on the policy",
			treatment: "filling",
			want:      true,
		},
		{
			name:      "does not cover a treatment that is not on the policy",
			treatment: "crown",
			want:      false,
		},
		{
			name:      "ignores letter case",
			treatment: "Check-Up",
			want:      true,
		},
		{
			name:      "ignores spaces at either end",
			treatment: "  filling ",
			want:      true,
		},
		{
			name:      "does not cover an empty treatment",
			treatment: "",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := IsCovered(policy, tt.treatment)

			// Assert
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsCovered_EmptyPolicyCoversNothing(t *testing.T) {
	// Act and assert
	assert.False(t, IsCovered(Policy{}, "filling"))
}
