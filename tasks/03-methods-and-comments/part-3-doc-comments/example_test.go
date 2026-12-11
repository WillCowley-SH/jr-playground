package quote

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

func TestQuoteFor_ShouldChargeOneMonth_WhenStartingOnTheFirst(t *testing.T) {
	// Act
	quote := QuoteFor("plus", 2400, time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC), today)

	// Assert
	assert.Equal(t, 2400, quote.FirstPaymentPence)
	assert.Equal(t, today.AddDate(0, 0, 30), quote.ValidUntil)
}

func TestQuoteFor_ShouldAddPartMonth_WhenStartingMidMonth(t *testing.T) {
	// Act
	quote := QuoteFor("plus", 3000, time.Date(2026, time.April, 16, 0, 0, 0, 0, time.UTC), today)

	// Assert
	assert.Equal(t, 4500, quote.FirstPaymentPence)
}
