package cover

// ✏️ YOUR TURN: replace the -1 with a pointer, so "no manual limit" can't be
// mistaken for a real number.

// Claimant is someone making a claim.
type Claimant struct {
	MemberID string
	// ManualLimitPence is a limit set by hand by the claims team. -1 means none.
	ManualLimitPence int
}

// LimitFor returns the most we'll pay a claimant: their manual limit if they
// have one, otherwise the plan's limit.
func LimitFor(claimant Claimant, planLimitPence int) int {
	if claimant.ManualLimitPence == -1 {
		return planLimitPence
	}

	return claimant.ManualLimitPence
}
