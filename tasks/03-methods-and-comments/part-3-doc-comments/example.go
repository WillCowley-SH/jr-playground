// Package quote works out prices for people thinking of joining BrightCare.
package quote

import "time"

// Quote is a price offered to someone before they join.
type Quote struct {
	Plan              string
	MonthlyPence      int
	FirstPaymentPence int
	ValidUntil        time.Time
}

// quoteValidDays is 30 because prices can change at the start of each month.
const quoteValidDays = 30

// QuoteFor prices a plan for someone joining on startDate. The first payment
// covers the rest of the starting month as well as the first full month,
// because premiums are always collected on the 1st.
//
// Parameters:
//   - plan: the plan they're asking about.
//   - monthlyPence: the plan's full monthly price for them, in pence.
//   - startDate: the day their cover would start.
//   - today: the day the quote is made; it's valid for 30 days from here.
//
// Returns the quote. FirstPaymentPence is MonthlyPence when they start on the
// 1st, and more on any other day.
func QuoteFor(plan string, monthlyPence int, startDate, today time.Time) Quote {
	firstPaymentPence := monthlyPence + partMonthPence(monthlyPence, startDate)

	return Quote{
		Plan:              plan,
		MonthlyPence:      monthlyPence,
		FirstPaymentPence: firstPaymentPence,
		ValidUntil:        today.AddDate(0, 0, quoteValidDays),
	}
}

// partMonthPence is the price of the days left in startDate's month, or 0 if
// they start on the 1st.
func partMonthPence(monthlyPence int, startDate time.Time) int {
	if startDate.Day() == 1 {
		return 0
	}

	// Day 0 of next month is Go's way of saying the last day of this month.
	lastDayOfMonth := time.Date(startDate.Year(), startDate.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	daysInMonth := lastDayOfMonth.Day()
	daysLeft := daysInMonth - startDate.Day() + 1

	return monthlyPence * daysLeft / daysInMonth
}
