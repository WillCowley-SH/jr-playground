package reminders

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

type fakePaymentStore struct {
	payments []Payment
}

func (store fakePaymentStore) Unpaid(ctx context.Context) ([]Payment, error) {
	return store.payments, nil
}

type recordingSender struct {
	sentTo []string
}

func (sender *recordingSender) Send(ctx context.Context, email Email) error {
	sender.sentTo = append(sender.sentTo, email.To)
	return nil
}

// setupService builds a Service with fakes, ready for a test.
func setupService(t *testing.T, payments ...Payment) (*Service, *recordingSender) {
	t.Helper()

	sender := &recordingSender{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return NewService(fakePaymentStore{payments: payments}, sender, logger), sender
}

func TestService_SendOverdueReminders_ShouldEmailOnlyOverdueMembers(t *testing.T) {
	// Arrange
	service, sender := setupService(t,
		Payment{MemberEmail: "late@example.com", DueAt: today.AddDate(0, 0, -3)},
		Payment{MemberEmail: "fine@example.com", DueAt: today.AddDate(0, 0, 3)},
	)

	// Act
	err := service.SendOverdueReminders(context.Background(), today)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"late@example.com"}, sender.sentTo)
}
