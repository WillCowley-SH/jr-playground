package lapse

import "testing"

// There's nothing useful a test can check here yet: the function reads the
// real clock and uses the real database and text provider. That's Task 5A.

func TestWarnLapsingMembers_ShouldNotCrash(t *testing.T) {
	// Act
	WarnLapsingMembers()
}
