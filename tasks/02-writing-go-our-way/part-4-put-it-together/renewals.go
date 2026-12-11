// Package renewal works out when BrightCare members' plans renew.
package renewal

import "time"

// Mbr is a member.
type Mbr struct {
	ID  string
	Sts string
	RD  time.Time
	Opt bool
}

// fmi finds the member index.
func fmi(ms []Mbr, id string) int {
	for i, m := range ms {
		if m.ID == id {
			return i
		}
	}
	return -1
}

// MarkRenewed renews.
func MarkRenewed(ms []Mbr, id string, d time.Time) bool {
	i := fmi(ms, id)
	if i > 0 {
		ms[i].RD = d.AddDate(0, 0, 365)
		ms[i].Sts = "active"
		return true
	}
	return false
}

// GetDue gets due.
func GetDue(ms []Mbr, d time.Time) []string {
	var r []string
	for _, m := range ms {
		if m.Sts == "active" {
			if !m.Opt {
				n := int(m.RD.Sub(d).Hours() / 24)
				if n >= 0 && n <= 30 {
					r = append(r, m.ID)
				}
			}
		}
	}
	return r
}
