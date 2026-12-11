package claims

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseClaimAmount(t *testing.T) {
	t.Run("reads pounds and pence", func(t *testing.T) {
		// Act
		got, err := ParseClaimAmount("12.50")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 1250, got)
	})

	t.Run("reads whole pounds", func(t *testing.T) {
		// Act
		got, err := ParseClaimAmount("80")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 8000, got)
	})
}

func TestParseClaimAmount_Errors(t *testing.T) {
	// Arrange
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "rejects an empty amount", input: "", wantErr: ErrEmptyAmount},
		{name: "rejects only spaces", input: "   ", wantErr: ErrEmptyAmount},
		{name: "rejects a negative amount", input: "-5.00", wantErr: ErrNegativeAmount},
		{name: "rejects letters", input: "ten", wantErr: ErrNotAnAmount},
		// ✏️ YOUR TURN: add a row here.
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			_, err := ParseClaimAmount(testCase.input)

			// Assert
			assert.ErrorIs(t, err, testCase.wantErr)
		})
	}
}
