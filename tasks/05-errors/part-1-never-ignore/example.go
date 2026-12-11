// Package settings reads the settings for a claims job.
package settings

import (
	"fmt"
	"strconv"
)

// BatchSize returns how many claims the job handles at once, read from the
// BATCH_SIZE setting.
func BatchSize(raw string) (int, error) {
	size, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("batch size %q is not a number: %w", raw, err)
	}

	if size <= 0 {
		return 0, fmt.Errorf("batch size must be more than 0, got %d", size)
	}

	return size, nil
}
