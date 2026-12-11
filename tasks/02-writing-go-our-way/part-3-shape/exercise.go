package renewal

import "time"

// ✏️ YOUR TURN: flatten this function. Same behaviour, much easier to read.
// The tests in exercise_test.go must keep passing.

// ShouldSendReminder reports whether a member should get a renewal reminder
// today. alreadySent holds the IDs of members who've had one today.
func ShouldSendReminder(member Member, renewalDate, today time.Time, alreadySent []string) bool {
	if !member.IsSuspended {
		daysLeft := int(renewalDate.Sub(today).Hours() / 24)
		if daysLeft >= 0 && daysLeft <= 30 {
			sent := false
			for _, id := range alreadySent {
				if id == member.ID {
					sent = true
				}
			}
			if sent {
				return false
			} else {
				return true
			}
		} else {
			return false
		}
	} else {
		return false
	}
}
