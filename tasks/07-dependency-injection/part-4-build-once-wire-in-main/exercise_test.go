package reminders

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSendCardExpiring_ShouldEmailMember(t *testing.T) {
	// Arrange
	sender := &recordingSender{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Act
	SendCardExpiring(context.Background(), sender, logger, "sam@example.com")

	// Assert
	assert.Equal(t, []string{"sam@example.com"}, sender.sentTo)
}

// ✏️ YOUR TURN: SendWelcome can't be tested as it is. Once it's a method on
// Service, add a test for it here.
