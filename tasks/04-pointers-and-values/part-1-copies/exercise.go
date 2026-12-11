package cover

// ✏️ YOUR TURN: this function has a bug. Write a test that shows it, then fix it.

// Member is a BrightCare member.
type Member struct {
	ID              string
	YearsAsMember   int
	DiscountPercent int
}

// LoyaltyYears is how long someone must be a member to get the loyalty discount.
const LoyaltyYears = 5

// LoyaltyDiscountPercent is the loyalty discount.
const LoyaltyDiscountPercent = 5

// ApplyLoyaltyDiscount gives the member the loyalty discount if they've been
// with us long enough.
func ApplyLoyaltyDiscount(member Member) {
	if member.YearsAsMember < LoyaltyYears {
		return
	}

	member.DiscountPercent = LoyaltyDiscountPercent
}
