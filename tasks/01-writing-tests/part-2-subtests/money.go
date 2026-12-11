// Package claims works out what BrightCare pays its members.
package claims

import "fmt"

// FormatPence shows an amount of money in pence the way a member sees it on
// a letter, for example 1250 becomes "£12.50". A negative amount is a refund
// and gets a minus sign in front: -300 becomes "-£3.00".
func FormatPence(pence int) string {
	sign := ""
	if pence < 0 {
		sign = "-"
		pence = -pence
	}
	return fmt.Sprintf("%s£%d.%02d", sign, pence/100, pence%100)
}
