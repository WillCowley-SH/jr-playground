package reminders

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var today = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)

// fakePaymentStore returns the payments it was given, or err.
type fakePaymentStore struct {
	payments []Payment
	err      error
}

func (store fakePaymentStore) Unpaid(ctx context.Context) ([]Payment, error) {
	return store.payments, store.err
}

// recordingSender keeps every email it's asked to send, and fails the ones to
// addresses in failFor.
type recordingSender struct {
	sentTo  []string
	failFor map[string]bool
}

func (sender *recordingSender) Send(ctx context.Context, email Email) error {
	if sender.failFor[email.To] {
		return errors.New("mail server unavailable")
	}
	sender.sentTo = append(sender.sentTo, email.To)
	return nil
}

func TestSendOverdueReminders_ShouldEmailOnlyOverdueMembers(t *testing.T) {
	// Arrange
	payments := fakePaymentStore{payments: []Payment{
		{MemberEmail: "late@example.com", DueAt: today.AddDate(0, 0, -3)},
		{MemberEmail: "fine@example.com", DueAt: today.AddDate(0, 0, 3)},
	}}
	sender := &recordingSender{}

	// Act
	err := SendOverdueReminders(context.Background(), payments, sender, today)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []string{"late@example.com"}, sender.sentTo)
}

func TestSendOverdueReminders_ShouldCarryOn_WhenOneEmailFails(t *testing.T) {
	// Arrange
	payments := fakePaymentStore{payments: []Payment{
		{MemberEmail: "bounces@example.com", DueAt: today.AddDate(0, 0, -3)},
		{MemberEmail: "late@example.com", DueAt: today.AddDate(0, 0, -3)},
	}}
	sender := &recordingSender{failFor: map[string]bool{"bounces@example.com": true}}

	// Act
	err := SendOverdueReminders(context.Background(), payments, sender, today)

	// Assert
	assert.ErrorContains(t, err, "bounces@example.com")
	assert.Equal(t, []string{"late@example.com"}, sender.sentTo)
}

func TestSendOverdueReminders_ShouldSendNothing_WhenPaymentsCannotBeRead(t *testing.T) {
	// Arrange
	databaseDown := errors.New("database unavailable")
	sender := &recordingSender{}

	// Act
	err := SendOverdueReminders(context.Background(), fakePaymentStore{err: databaseDown}, sender, today)

	// Assert
	assert.ErrorIs(t, err, databaseDown)
	assert.Empty(t, sender.sentTo)
}
