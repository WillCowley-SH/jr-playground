// Package payments pays dentists for approved claims.
package payments

import "time"

// Payment is money owed to a dentist for one claim.
type Payment struct {
	ClaimID     string
	DentistID   *string
	AmountPence *int
	IsSettled   bool
}

// Run is one payments run.
type Run struct {
	payments     []Payment
	SettledPence int
	RunAt        *time.Time
}

// NewRun starts a payments run.
func NewRun(runAt *time.Time) *Run {
	return &Run{RunAt: runAt}
}

// Add adds a payment to the run.
func (run *Run) Add(payment Payment) {
	run.payments = append(run.payments, payment)
}

// SettleAll pays every payment in the run that hasn't been paid yet.
func (run *Run) SettleAll() {
	for _, payment := range run.payments {
		if payment.IsSettled {
			continue
		}
		payment.IsSettled = true
		run.SettledPence += *payment.AmountPence
	}
}

// Unsettled returns the payments still to be paid.
func (run Run) Unsettled() []Payment {
	var unsettled []Payment
	for _, payment := range run.payments {
		if !payment.IsSettled {
			unsettled = append(unsettled, payment)
		}
	}
	return unsettled
}

// Payments returns every payment in the run.
func (run *Run) Payments() []Payment {
	return run.payments
}
