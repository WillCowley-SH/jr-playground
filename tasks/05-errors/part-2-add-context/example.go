package membership

import (
	"fmt"
	"time"
)

// Renew moves the renewal date on by a calendar year (not 365 days), so leap
// years come out right.
func Renew(store *Store, memberID string, renewedOn time.Time) error {
	member, err := store.Member(memberID)
	if err != nil {
		return fmt.Errorf("renew member %s: %w", memberID, err)
	}

	member.RenewalDate = renewedOn.AddDate(1, 0, 0)

	if err := store.Save(member); err != nil {
		return fmt.Errorf("renew member %s: save: %w", memberID, err)
	}

	return nil
}
