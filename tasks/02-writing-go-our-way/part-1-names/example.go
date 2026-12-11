// Package renewal works out when BrightCare members' plans renew.
package renewal

import "time"

// ReminderWindowDays is 30 because we must give 30 days' notice before taking a
// renewal payment. Source: the 2026 renewals process on Confluence.
const ReminderWindowDays = 30

// Member is a BrightCare member as the renewals service sees them.
type Member struct {
	ID                     string
	Name                   string
	RenewalDate            time.Time
	HasOptedOutOfReminders bool
}

// IsDueForReminder reports whether the member should get a renewal reminder
// today. Reminders start ReminderWindowDays before renewal so members have time
// to update their card before we take the renewal payment.
func IsDueForReminder(member Member, today time.Time) bool {
	daysLeft := int(member.RenewalDate.Sub(today).Hours() / 24)
	isInReminderWindow := daysLeft >= 0 && daysLeft <= ReminderWindowDays

	return isInReminderWindow && !member.HasOptedOutOfReminders
}
