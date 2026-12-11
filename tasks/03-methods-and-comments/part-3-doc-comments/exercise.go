package quote

import "time"

// ✏️ YOUR TURN: write proper doc comments for everything in this file.
// Check them with: CHECK_DOCS=1 go test ./part-3-doc-comments/ -run TestDocComments -v

type Cancellation struct {
	PaidPence   int
	StartedAt   time.Time
	CancelledAt time.Time
}

/* refund */
func RefundFor(paidPence int, startedAt, cancelledAt time.Time, lengthDays int) int {
	daysUsed := int(cancelledAt.Sub(startedAt).Hours() / 24)
	if isInCoolingOff(daysUsed) {
		return paidPence
	}
	daysLeft := max(lengthDays-daysUsed, 0)
	return paidPence * daysLeft / lengthDays
}

// isInCoolingOff checks cooling off.
func isInCoolingOff(daysUsed int) bool {
	return daysUsed < coolingOffDays
}

// The cooling-off period in days.
const coolingOffDays = 14

// Returns true if c was cancelled.
func (cancellation Cancellation) IsCancelled() bool {
	return !cancellation.CancelledAt.IsZero()
}
