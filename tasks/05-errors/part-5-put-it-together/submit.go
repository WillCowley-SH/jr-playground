// Package submission takes claims sent in from the app and saves them.
package submission

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// Claim is a claim a member has sent in.
type Claim struct {
	ID          string
	MemberID    string
	AmountPence int
}

// Store keeps claims in memory. In a real service this would be the database.
// failSavesWith lets tests make Save fail.
type Store struct {
	claims        map[string]Claim
	failSavesWith error
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{claims: map[string]Claim{}}
}

// Save stores a claim.
func (store *Store) Save(claim Claim) error {
	if store.failSavesWith != nil {
		return store.failSavesWith
	}
	store.claims[claim.ID] = claim
	return nil
}

// Claim returns a saved claim, and false if there isn't one with that ID.
func (store *Store) Claim(id string) (Claim, bool) {
	claim, found := store.claims[id]
	return claim, found
}

// Submit saves a claim from the app and returns its ID. amountText is the
// amount in pence, as typed.
func Submit(logger *slog.Logger, store *Store, memberID string, amountText string) (string, error) {
	amount, _ := strconv.Atoi(amountText)
	if amount <= 0 {
		logger.Error("bad amount", "amount", amountText)
		return "", errors.New("Invalid amount.")
	}

	claim := Claim{ID: fmt.Sprintf("C-%s-%d", memberID, len(store.claims)+1), MemberID: memberID, AmountPence: amount}

	err := store.Save(claim)
	if err != nil {
		logger.Error("save failed", "error", err)
	}

	return claim.ID, nil
}

// StatusFor returns the HTTP status for an error from Submit.
func StatusFor(err error) int {
	if err == nil {
		return http.StatusCreated
	}
	if err.Error() == "Invalid amount." {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}
