// Package claims works out what BrightCare covers for its members.
package claims

import "strings"

// Policy is the cover a member has this year.
type Policy struct {
	Plan string
	// LimitsPence is the most we pay in a policy year for each covered
	// treatment, in pence, keyed by treatment name in lower case.
	LimitsPence map[string]int
}

// CoverFor reports whether a treatment is on the policy and, if it is, the
// most we pay for it in a year. It ignores letter case and spaces at either
// end, because treatment names come from a free-text field on the claim form.
//
// Returns the yearly limit in pence and true when the treatment is covered,
// or 0 and false when it isn't.
func CoverFor(policy Policy, treatment string) (limitPence int, covered bool) {
	name := strings.ToLower(strings.TrimSpace(treatment))
	if name == "" {
		return 0, false
	}
	limitPence, covered = policy.LimitsPence[name]
	return limitPence, covered
}
