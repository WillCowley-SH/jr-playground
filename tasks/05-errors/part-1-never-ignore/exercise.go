package settings

import (
	"strconv"
	"time"
)

// ✏️ YOUR TURN: this function ignores every error it gets. Write tests that
// show what goes wrong, then fix it.

// Schedule is when the claims job runs.
type Schedule struct {
	StartsAt     time.Time
	EveryMinutes int
}

// ParseSchedule reads the schedule from the START_AT (for example
// "2026-03-01T02:00:00Z") and EVERY_MINUTES settings.
func ParseSchedule(startsAt string, everyMinutes string) Schedule {
	start, _ := time.Parse(time.RFC3339, startsAt)
	minutes, _ := strconv.Atoi(everyMinutes)

	return Schedule{StartsAt: start, EveryMinutes: minutes}
}
