// Package claims works out what BrightCare pays its members.
package claims

// excessByPlan is the excess, in pence, taken off each claim on each plan.
// Source: the 2026 plan summary.
var excessByPlan = map[string]int{
	"essential": 5000,
	"plus":      2500,
	"premium":   0,
	"kids":      0,
}

// ExcessFor returns the excess in pence for a plan, and whether the plan
// exists. Premium and kids plans have no excess, so 0 with found set to true
// is a real answer, not a missing one.
func ExcessFor(plan string) (excess int, found bool) {
	excess, found = excessByPlan[plan]
	return excess, found
}
