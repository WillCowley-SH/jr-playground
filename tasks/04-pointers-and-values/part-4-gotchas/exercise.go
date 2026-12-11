package cover

// ✏️ YOUR TURN: there are three bugs in this file, one for each gotcha in the
// README. Write a test for each, then fix them.

// Referral is a dentist referring a member to a specialist.
type Referral struct {
	ID         string
	IsApproved bool
	Notes      *string
}

// ApproveAll approves every referral in the list.
func ApproveAll(referrals []Referral) {
	for _, referral := range referrals {
		referral.IsApproved = true
	}
}

// ReferralQueue holds referrals waiting to be checked.
type ReferralQueue struct {
	waiting []Referral
}

// Add puts a referral in the queue.
func (queue *ReferralQueue) Add(referral Referral) {
	queue.waiting = append(queue.waiting, referral)
}

// Waiting returns the referrals in the queue.
func (queue *ReferralQueue) Waiting() []Referral {
	return queue.waiting
}

// NotesFor returns the notes on a referral. Notes are optional.
func NotesFor(referral Referral) string {
	return *referral.Notes
}
