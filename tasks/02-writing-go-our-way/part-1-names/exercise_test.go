package renewal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// These tests check what the code does, not what it's called. Keep every case
// passing while you rename. (Rename the identifiers here too.)

func TestGetTot_ShouldAddUpPaidClaims_WhenTheyAreInTheYear(t *testing.T) {
	// Arrange
	claims := []Clm{
		{Amt: 5000, Pd: true, Dt: time.Date(2026, time.February, 3, 0, 0, 0, 0, time.UTC)},
		{Amt: 2500, Pd: true, Dt: time.Date(2026, time.June, 9, 0, 0, 0, 0, time.UTC)},
	}

	// Act
	total, count := GetTot(claims, 2026)

	// Assert
	assert.Equal(t, 7500, total)
	assert.Equal(t, 2, count)
}

func TestGetTot_ShouldSkipClaims_WhenTheyAreUnpaidOrInAnotherYear(t *testing.T) {
	// Arrange
	claims := []Clm{
		{Amt: 5000, Pd: true, Dt: time.Date(2026, time.February, 3, 0, 0, 0, 0, time.UTC)},
		{Amt: 9900, Pd: false, Dt: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)},
		{Amt: 1200, Pd: true, Dt: time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC)},
	}

	// Act
	total, count := GetTot(claims, 2026)

	// Assert
	assert.Equal(t, 5000, total)
	assert.Equal(t, 1, count)
}
