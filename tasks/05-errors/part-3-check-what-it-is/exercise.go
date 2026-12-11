package claimapi

import "strings"

// ✏️ YOUR TURN: this breaks as soon as an error is wrapped or reworded.
// Write a test that shows it, then fix it.

// MessageFor returns what to show the member in the app for an error from the
// claims service.
func MessageFor(err error) string {
	if err.Error() == "claim not found" {
		return "We couldn't find that claim."
	}

	if strings.HasPrefix(err.Error(), "amount:") {
		return "Please check the amount."
	}

	if strings.HasPrefix(err.Error(), "member:") {
		return "Please check the member number."
	}

	return "Something went wrong. Please try again."
}
