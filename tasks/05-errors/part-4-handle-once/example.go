package membership

import (
	"fmt"
	"log/slog"
	"time"
)

// Renew moves the renewal date on by a calendar year. It doesn't log anything:
// it returns what went wrong and leaves the caller to decide.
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

// RunRenewals renews every member in memberIDs. It's the top of the renewals
// job, so it's the one place that logs failures. One member failing doesn't
// stop the others.
func RunRenewals(logger *slog.Logger, store *Store, memberIDs []string, today time.Time) {
	for _, memberID := range memberIDs {
		if err := Renew(store, memberID, today); err != nil {
			logger.Error("renewal failed", "member_id", memberID, "error", err)
		}
	}
}
