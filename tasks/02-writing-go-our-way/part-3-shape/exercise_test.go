package renewal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShouldSendReminder(t *testing.T) {
	// Arrange
	active := Member{ID: "M-1001"}
	suspended := Member{ID: "M-1001", IsSuspended: true}

	tests := []struct {
		name        string
		member      Member
		daysLeft    int
		alreadySent []string
		want        bool
	}{
		{name: "sends inside the window", member: active, daysLeft: 10, want: true},
		{name: "sends on the last day", member: active, daysLeft: 0, want: true},
		{name: "sends on the first day of the window", member: active, daysLeft: 30, want: true},
		{name: "does not send before the window", member: active, daysLeft: 31, want: false},
		{name: "does not send after renewal", member: active, daysLeft: -1, want: false},
		{name: "does not send to a suspended member", member: suspended, daysLeft: 10, want: false},
		{name: "does not send twice in a day", member: active, daysLeft: 10, alreadySent: []string{"M-2002", "M-1001"}, want: false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			got := ShouldSendReminder(testCase.member, today.AddDate(0, 0, testCase.daysLeft), today, testCase.alreadySent)

			// Assert
			assert.Equal(t, testCase.want, got)
		})
	}
}
