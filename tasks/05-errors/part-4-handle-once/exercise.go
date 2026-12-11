package membership

import (
	"fmt"
	"log/slog"
)

// ✏️ YOUR TURN: one failure here is logged three times. Write a test that
// shows it, then fix it so each failure is logged exactly once.

// RunCancellations cancels the plan of every member in memberIDs.
func RunCancellations(logger *slog.Logger, store *Store, memberIDs []string) {
	for _, memberID := range memberIDs {
		if err := cancel(logger, store, memberID); err != nil {
			logger.Error("cancellation failed", "member_id", memberID, "error", err)
		}
	}
}

// cancel cancels one member's plan.
func cancel(logger *slog.Logger, store *Store, memberID string) error {
	member, err := lookUp(logger, store, memberID)
	if err != nil {
		logger.Error("cancel failed", "error", err)
		return err
	}

	member.IsCancelled = true

	if err := store.Save(member); err != nil {
		logger.Error("save failed", "member_id", memberID, "error", err)
		return fmt.Errorf("save: %w", err)
	}

	return nil
}

// lookUp finds a member.
func lookUp(logger *slog.Logger, store *Store, memberID string) (Member, error) {
	member, err := store.Member(memberID)
	if err != nil {
		logger.Error("lookup failed", "member_id", memberID, "error", err)
		return Member{}, err
	}

	return member, nil
}
