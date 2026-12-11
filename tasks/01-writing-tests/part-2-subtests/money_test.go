package claims

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatPence(t *testing.T) {
	t.Run("shows pounds and pence", func(t *testing.T) {
		// Act
		got := FormatPence(1250)

		// Assert
		assert.Equal(t, "£12.50", got)
	})

	t.Run("pads pence under ten with a zero", func(t *testing.T) {
		// Act
		got := FormatPence(105)

		// Assert
		assert.Equal(t, "£1.05", got)
	})

	t.Run("shows zero as £0.00", func(t *testing.T) {
		// Act
		got := FormatPence(0)

		// Assert
		assert.Equal(t, "£0.00", got)
	})

	// ✏️ YOUR TURN: add a subtest here for a refund (a negative amount).
}
