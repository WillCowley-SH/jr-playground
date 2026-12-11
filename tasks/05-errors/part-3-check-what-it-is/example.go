// Package claimapi is the part of the claims API that turns errors into
// responses.
package claimapi

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrClaimNotFound means there's no claim with the ID asked for.
var ErrClaimNotFound = errors.New("claim not found")

// ValidationError says which part of a claim is wrong, so the app can show the
// message next to the right box on the form.
type ValidationError struct {
	Field  string
	Reason string
}

// Error returns the field and what's wrong with it, for example
// "amount: must be more than zero".
func (validationError *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", validationError.Field, validationError.Reason)
}

// Claim is a claim as the app sends it.
type Claim struct {
	MemberID    string
	AmountPence int
}

// Validate returns a *ValidationError for the first thing wrong with the
// claim, or nil if it's fine.
func Validate(claim Claim) error {
	if claim.MemberID == "" {
		return &ValidationError{Field: "member", Reason: "is required"}
	}

	if claim.AmountPence <= 0 {
		return &ValidationError{Field: "amount", Reason: "must be more than zero"}
	}

	return nil
}

// StatusFor returns the HTTP status to send back for an error from the claims
// service.
func StatusFor(err error) int {
	if errors.Is(err, ErrClaimNotFound) {
		return http.StatusNotFound
	}

	var validationError *ValidationError
	if errors.As(err, &validationError) {
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}
