package renewal

// ✏️ YOUR TURN: get rid of every magic string and number in this file.
// The cases in exercise_test.go must keep passing (you'll need to update how
// they call the function if you change what it returns).

// ExcessFor returns the excess in pence for a plan and the member's age,
// or -1 if the plan doesn't exist.
func ExcessFor(plan string, age int) int {
	if plan == "kids" || age < 18 {
		return 0
	}

	switch plan {
	case "essential":
		return 5000
	case "plus":
		return 2500
	case "premium":
		return 0
	}

	return -1
}
