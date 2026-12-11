package membership

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

// setupLogger returns a logger that writes to a buffer, so a test can check
// what was logged.
func setupLogger(t *testing.T) (*slog.Logger, *bytes.Buffer) {
	t.Helper()

	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	return logger, &logs
}

// logLines returns each line written to the log.
func logLines(logs *bytes.Buffer) []string {
	return strings.Split(strings.TrimSpace(logs.String()), "\n")
}

func TestRunRenewals_ShouldLogEachFailureOnce(t *testing.T) {
	// Arrange
	logger, logs := setupLogger(t)
	store := NewStore(Member{ID: "M-1001"})

	// Act
	RunRenewals(logger, store, []string{"M-1001", "M-9999"}, today)

	// Assert
	lines := logLines(logs)
	assert.Len(t, lines, 1)
	assert.Contains(t, lines[0], "renew member M-9999: member not found")
}
