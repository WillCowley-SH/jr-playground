package membership

import "errors"

// ✏️ YOUR TURN: every error here comes back with no context. Add it.

// ErrUnknownPlan means the plan asked for doesn't exist.
var ErrUnknownPlan = errors.New("unknown plan")

// plans are the plans a member can move to.
var plans = map[string]bool{"essential": true, "plus": true, "premium": true}

// ChangePlan moves a member onto a new plan.
func ChangePlan(store *Store, memberID string, newPlan string) error {
	if !plans[newPlan] {
		return ErrUnknownPlan
	}

	member, err := store.Member(memberID)
	if err != nil {
		return err
	}

	member.Plan = newPlan

	if err := store.Save(member); err != nil {
		return err
	}

	return nil
}
