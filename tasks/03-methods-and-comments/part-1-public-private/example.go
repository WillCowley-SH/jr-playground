// Package premium works out what members pay each month for their plan.
package premium

// Plan is a plan name exactly as it appears on the price list, which is where
// the prices below come from.
type Plan string

// The plans members can be on.
const (
	PlanEssential Plan = "essential"
	PlanPlus      Plan = "plus"
)

// basePencePerMonth is what an adult under 40 pays each month on each plan.
// Source: the 2026 price list.
var basePencePerMonth = map[Plan]int{
	PlanEssential: 1500,
	PlanPlus:      2400,
}

// Members pay an older-member loading from olderMemberAge, because claims rise
// sharply from this age. Source: the 2026 price list.
const (
	olderMemberAge            = 40
	olderMemberLoadingPercent = 20
)

// MonthlyPremium returns what a member of the given age pays each month on a
// plan, in pence, and false if the plan doesn't exist.
func MonthlyPremium(plan Plan, age int) (int, bool) {
	basePence, found := basePencePerMonth[plan]
	if !found {
		return 0, false
	}

	if age < olderMemberAge {
		return basePence, true
	}

	loadingPence := basePence * olderMemberLoadingPercent / 100

	return basePence + loadingPence, true
}
