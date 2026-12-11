package claims

import "strings"

// IsCovered reports whether a treatment is on the policy. It ignores
// letter case and spaces at either end, because treatment names come
// from a free-text field on the claim form.
func IsCovered(p Policy, treatment string) bool {
	want := strings.ToLower(strings.TrimSpace(treatment))
	if want == "" {
		return false
	}
	for _, t := range p.CoveredTreatments {
		if strings.ToLower(t) == want {
			return true
		}
	}
	return false
}
