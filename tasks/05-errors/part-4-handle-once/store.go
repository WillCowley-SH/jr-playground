// Package membership changes members' plans.
package membership

import (
	"errors"
	"time"
)

// ErrMemberNotFound means there's no member with the ID asked for.
var ErrMemberNotFound = errors.New("member not found")

// Member is a BrightCare member.
type Member struct {
	ID          string
	Plan        string
	RenewalDate time.Time
	IsCancelled bool
}

// Store keeps members in memory. In a real service this would be the
// database. failSavesWith lets tests make Save fail.
type Store struct {
	members       map[string]Member
	failSavesWith error
}

// NewStore returns a store holding the given members.
func NewStore(members ...Member) *Store {
	store := &Store{members: map[string]Member{}}
	for _, member := range members {
		store.members[member.ID] = member
	}
	return store
}

// Member returns the member with the given ID, or ErrMemberNotFound.
func (store *Store) Member(id string) (Member, error) {
	member, found := store.members[id]
	if !found {
		return Member{}, ErrMemberNotFound
	}
	return member, nil
}

// Save stores a member, replacing any with the same ID.
func (store *Store) Save(member Member) error {
	if store.failSavesWith != nil {
		return store.failSavesWith
	}
	store.members[member.ID] = member
	return nil
}
