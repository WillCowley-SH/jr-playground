package settings

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseSchedule_ShouldReadBothSettings(t *testing.T) {
	// Act
	schedule := ParseSchedule("2026-03-01T02:00:00Z", "60")

	// Assert
	assert.Equal(t, time.Date(2026, time.March, 1, 2, 0, 0, 0, time.UTC), schedule.StartsAt)
	assert.Equal(t, 60, schedule.EveryMinutes)
}

// ✏️ YOUR TURN: add tests for bad settings here.
