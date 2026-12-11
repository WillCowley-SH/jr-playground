package pricing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetQuote_ShouldUseFullPrice_WhenNoPromo(t *testing.T) {
	// Act
	quote, found := GetQuote("plus", 2)

	// Assert
	assert.True(t, found)
	assert.Equal(t, 4800, quote.Total())
}

func TestGetQuote_ShouldTakeOffPromo_WhenPromoCodeApplied(t *testing.T) {
	// Arrange
	applied := ApplyPromoCode("SPRING10")

	// Act
	quote, found := GetQuote("plus", 1)

	// Assert
	assert.True(t, applied)
	assert.True(t, found)
	assert.Equal(t, 2160, quote.Total())
}

func TestApplyPromoCode_ShouldReturnFalse_WhenCodeUnknown(t *testing.T) {
	// Act and assert
	assert.False(t, ApplyPromoCode("FREEDENTIST"))
}
