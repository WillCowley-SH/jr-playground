package premium

// ✏️ YOUR TURN: this file exports far too much. Make everything private that
// callers don't need. The tests in exercise_test.go show what callers use.

// FamilyDiscountPercent is taken off when three or more people are on one plan.
var FamilyDiscountPercent = 10

// FamilySize is how many people make a family.
const FamilySize = 3

// FamilyMonthlyPremium returns what a family pays each month, in pence: the sum
// of each person's premium, less the family discount for three or more people.
// It returns false if the plan doesn't exist.
func FamilyMonthlyPremium(plan Plan, ages []int) (int, bool) {
	total := 0
	for _, age := range ages {
		pence, found := MonthlyPremium(plan, age)
		if !found {
			return 0, false
		}
		total += pence
	}

	if IsFamily(ages) {
		total = ApplyDiscount(total, FamilyDiscountPercent)
	}

	return total, true
}

// IsFamily reports whether there are enough people for the family discount.
func IsFamily(ages []int) bool {
	return len(ages) >= FamilySize
}

// ApplyDiscount takes a percentage off an amount in pence.
func ApplyDiscount(pence int, percent int) int {
	return pence - pence*percent/100
}
