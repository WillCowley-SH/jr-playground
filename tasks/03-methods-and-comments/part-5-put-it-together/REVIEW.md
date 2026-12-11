# Review this: AI-written code

Someone asked an AI tool to "add a way to look up a member's dentist". The tests pass. Review it as
if it were a real PR, **without using AI**.

```go
// Package dentist
package dentist

/*
DentistStore stores dentists.
*/
type DentistStore struct {
	// Dentists is a map of dentists
	Dentists map[string]Dentist
}

// Dentist is a dentist.
type Dentist struct {
	ID       string // the id
	Name     string // the name
	Postcode string // the postcode
}

// NewDentistStore creates a new DentistStore.
func NewDentistStore() *DentistStore {
	return &DentistStore{Dentists: map[string]Dentist{}}
}

// GetDentistByID gets a dentist by ID. Returns the dentist and an error.
func (ds *DentistStore) GetDentistByID(id string) (Dentist, error) {
	// look up the dentist
	d, ok := ds.Dentists[id]
	if !ok {
		// not found
		return Dentist{}, errors.New("not found")
	}
	// return it
	return d, nil
}

// FormatPostcode formats the postcode.
func FormatPostcode(p string) string {
	// TODO fix this
	return strings.ToUpper(strings.TrimSpace(p))
}
```

## What to do

1. List **every** problem, and for each one say **why** it matters, using the rules from Parts 1–4.
2. Which would you **block the PR** for, and which are nice-to-haves?
3. Rewrite it the way you'd want to see it, as a code block in this file.

Aim for at least **eight** problems.
