package renewal

import "time"

// ✏️ YOUR TURN: rename everything in this file so it reads clearly.
// The tests in exercise_test.go must still pass (rename them there too).

// Clm is a claim.
type Clm struct {
	Amt int // pence
	Pd  bool
	Dt  time.Time
}

// GetTot gets the tot.
func GetTot(c []Clm, y int) (int, int) {
	t := 0
	n := 0
	for _, x := range c {
		if x.Dt.Year() != y {
			continue
		}
		if !x.Pd {
			continue
		}
		t += x.Amt
		n++
	}
	return t, n
}
