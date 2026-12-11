// Package claims works out what BrightCare pays its members.
package claims

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Errors that ParseClaimAmount can return. Tests check for these with
// errors.Is, so the wording of a message can change without breaking them.
var (
	ErrEmptyAmount     = errors.New("amount is empty")
	ErrNotAnAmount     = errors.New("amount is not a number")
	ErrNegativeAmount  = errors.New("amount cannot be negative")
	ErrTooManyDecimals = errors.New("amount has more than two decimal places")
)

// ParseClaimAmount turns the amount a member typed on the claim form, such
// as "12.50", into pence (1250). Spaces at either end are ignored.
func ParseClaimAmount(typed string) (int, error) {
	amount := strings.TrimSpace(typed)
	if amount == "" {
		return 0, ErrEmptyAmount
	}
	if strings.HasPrefix(amount, "-") {
		return 0, ErrNegativeAmount
	}

	pounds, pence, _ := strings.Cut(amount, ".")
	if !isDigits(pounds) || !isDigits(pence) || pounds+pence == "" {
		return 0, ErrNotAnAmount
	}

	if len(pence) > 2 {
		return 0, ErrTooManyDecimals
	}

	// "12.5" means £12.50, not £12.05, so pad the pence to two digits.
	digits := pounds + (pence + "00")[:2]

	totalPence, err := strconv.Atoi(digits)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrNotAnAmount, err)
	}

	return totalPence, nil
}

// isDigits reports whether text is only the digits 0 to 9. Empty counts, so
// "12" (no pence) and ".50" (no pounds) both work. strconv.Atoi alone would
// also accept "+12", which isn't something a member should type.
func isDigits(text string) bool {
	for _, char := range text {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}
