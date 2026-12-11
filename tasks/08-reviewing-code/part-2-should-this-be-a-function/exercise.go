package approval

// ✏️ YOUR TURN: someone has opened a PR with this. For every function below
// ApproveReferral, decide: keep it, or fold it back in? Then do it.

// Referral is a dentist sending a member to a specialist.
type Referral struct {
	ID            string
	SpecialistFee int
	IsUrgent      bool
	DaysWaiting   int
}

// Referral decisions.
type ReferralDecision struct {
	ReferralID   string
	IsApproved   bool
	PayablePence int
}

// referralCapPence is the most we pay towards a specialist fee. Source: DPI-655.
const referralCapPence = 25000

// ApproveReferral decides whether to pay towards a referral, and how much.
func ApproveReferral(referral Referral) (ReferralDecision, error) {
	if err := validateReferral(referral); err != nil {
		return ReferralDecision{}, err
	}

	payable := calculatePayable(referral)

	return buildReferralDecision(referral, payable), nil
}

func validateReferral(referral Referral) error {
	return checkFee(referral.SpecialistFee)
}

func checkFee(fee int) error {
	if fee <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

func calculatePayable(referral Referral) int {
	return applyCap(getFee(referral))
}

func getFee(referral Referral) int {
	return referral.SpecialistFee
}

func applyCap(fee int) int {
	return min(fee, referralCapPence)
}

func buildReferralDecision(referral Referral, payable int) ReferralDecision {
	return ReferralDecision{ReferralID: referral.ID, IsApproved: true, PayablePence: payable}
}

// isFastTracked reports whether a referral skips the queue: it's urgent, or
// the member has already waited longer than the NHS target, so we don't add to
// a wait that's already too long. Source: DPI-660.
func isFastTracked(referral Referral) bool {
	return referral.IsUrgent || referral.DaysWaiting > nhsTargetDays
}

// nhsTargetDays is the NHS's target wait for a specialist appointment.
const nhsTargetDays = 126

// QueueOrder sorts referrals so fast-tracked ones come first.
func QueueOrder(referrals []Referral) []Referral {
	var fastTracked, others []Referral
	for _, referral := range referrals {
		if isFastTracked(referral) {
			fastTracked = append(fastTracked, referral)
			continue
		}
		others = append(others, referral)
	}
	return append(fastTracked, others...)
}

// ReferralNotice is the line shown to the member about their referral.
func ReferralNotice(referral Referral) string {
	if isFastTracked(referral) {
		return "Your referral has been fast-tracked."
	}
	return "Your referral is in the queue."
}
