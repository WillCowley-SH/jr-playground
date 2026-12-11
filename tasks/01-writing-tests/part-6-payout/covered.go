package claims

import "strings"

// IsCovered reports whether a treatment is on the policy. It ignores
// letter case and spaces at either end, because treatment names come
// from a free-text field on the claim form.
func IsCovered(policy Policy, treatment string) bool {
	want := strings.ToLower(strings.TrimSpace(treatment))
	if want == "" {
		return false
	}
	for _, covered := range policy.CoveredTreatments {
		if strings.ToLower(covered) == want {
			return true
		}
	}
	return false
}
