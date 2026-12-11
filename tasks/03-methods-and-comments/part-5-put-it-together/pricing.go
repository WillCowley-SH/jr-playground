// Package pricing prices BrightCare plans, including promotions.
package pricing

// Rates are the rates.
var Rates = map[string]int{
	"essential": 1500,
	"plus":      2400,
}

// PromoPercent is the promo percent.
var PromoPercent = 0

// ApplyPromoCode applies a promo code.
func ApplyPromoCode(code string) bool {
	// check the code
	if code == "SPRING10" {
		PromoPercent = 10
		return true
	}
	// TODO: more codes
	return false
}

// Quote is a quote.
type Quote struct {
	Plan   string
	People int
	Pence  int // per person
}

// GetQuote gets a quote.
func GetQuote(plan string, people int) (Quote, bool) {
	rate, ok := Rates[plan]
	if !ok {
		return Quote{}, false
	}
	// take off the promo
	pence := rate - rate*PromoPercent/100
	return Quote{Plan: plan, People: people, Pence: pence}, true
}

// Total returns the total.
func (q Quote) Total() int {
	// multiply
	return q.Pence * q.People
}
