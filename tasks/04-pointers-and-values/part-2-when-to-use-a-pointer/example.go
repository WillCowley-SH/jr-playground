// Package cover tracks how much of a member's cover they've used.
package cover

import "time"

// Member holds what's needed to work out a member's excess.
type Member struct {
	ID       string
	JoinedAt time.Time
	// ExcessOverridePence replaces the plan's excess for this one member, for
	// example after a complaint. nil means there's no override and the plan's
	// excess applies. 0 is a real override: no excess at all.
	ExcessOverridePence *int
}

// ExcessFor returns the excess in pence that applies to a member on a plan
// with the given excess.
func ExcessFor(member Member, planExcessPence int) int {
	if member.ExcessOverridePence == nil {
		return planExcessPence
	}

	return *member.ExcessOverridePence
}

// HasBeenMemberSince counts joining on date itself as having been a member
// since then.
func HasBeenMemberSince(member Member, date time.Time) bool {
	return !member.JoinedAt.After(date)
}
