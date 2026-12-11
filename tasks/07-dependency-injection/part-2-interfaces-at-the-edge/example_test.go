package reminders

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingSender is a fake EmailSender that keeps what it's asked to send.
type recordingSender struct {
	sent []Email
}

func (sender *recordingSender) Send(ctx context.Context, email Email) error {
	sender.sent = append(sender.sent, email)
	return nil
}

func TestSendReceipt_ShouldSayWhenPaymentArrived(t *testing.T) {
	// Arrange
	sender := &recordingSender{}
	payment := Payment{MemberEmail: "sam@example.com", AmountPence: 2400}
	receivedAt := time.Date(2026, time.March, 1, 9, 0, 0, 0, time.UTC)

	// Act
	err := SendReceipt(context.Background(), sender, payment, receivedAt)

	// Assert
	require.NoError(t, err)
	require.Len(t, sender.sent, 1)
	assert.Equal(t, "Thanks. We received £24.00 on 1 March 2026.", sender.sent[0].Body)
}
