// Package renewal works out when BrightCare members' plans renew.
package renewal

import "time"

// PlanStatus is a plan's status exactly as the members service sends it, so the
// values below must match theirs.
type PlanStatus string

// The plan statuses the members service sends us.
const (
	PlanStatusActive    PlanStatus = "active"
	PlanStatusCancelled PlanStatus = "cancelled"
)

// ReminderTemplate is the name of an email template in the email service.
type ReminderTemplate string

// The renewal reminder templates. The names must match the email service
// exactly, so they live here once and nowhere else.
const (
	TemplateFirstReminder ReminderTemplate = "renewal-first-v1"
	TemplateFinalReminder ReminderTemplate = "renewal-final-v1"
)

// When reminders go out, in days before renewal. Source: the 2026 renewals
// process on Confluence.
const (
	FirstReminderDays = 30
	FinalReminderDays = 7
)

// Member is a BrightCare member as the renewals service sees them.
type Member struct {
	ID          string
	Status      PlanStatus
	RenewalDate time.Time
}

// ReminderFor returns the reminder to send a member today, and false if
// there's nothing to send.
func ReminderFor(member Member, today time.Time) (ReminderTemplate, bool) {
	if member.Status != PlanStatusActive {
		return "", false
	}

	daysLeft := int(member.RenewalDate.Sub(today).Hours() / 24)

	switch daysLeft {
	case FinalReminderDays:
		return TemplateFinalReminder, true
	case FirstReminderDays:
		return TemplateFirstReminder, true
	}

	return "", false
}

// FindMember returns false when there's no member with that ID, rather than an
// empty Member, so callers can't mistake "not found" for a real member.
func FindMember(members []Member, id string) (Member, bool) {
	for _, member := range members {
		if member.ID == id {
			return member, true
		}
	}

	return Member{}, false
}
