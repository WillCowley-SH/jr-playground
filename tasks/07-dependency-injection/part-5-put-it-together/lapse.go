package lapse

import (
	"context"
	"log"
	"os"
	"time"
)

// GraceDays is how long after a missed payment a plan stays active.
const GraceDays = 14

var db *PaymentsDB
var sms *SMSSender

func init() {
	db = NewPaymentsDB(os.Getenv("PAYMENTS_DB"))
	sms = NewSMSSender(os.Getenv("SMS_API_KEY"))
}

// WarnLapsingMembers texts every member with an unpaid premium that's more than
// a week overdue, to say when their plan will lapse.
func WarnLapsingMembers() {
	ctx := context.Background()
	weekAgo := time.Now().AddDate(0, 0, -7)

	payments, err := db.DueBefore(ctx, weekAgo)
	if err != nil {
		log.Printf("could not load payments: %v", err)
		return
	}

	for _, payment := range payments {
		lapsesOn := payment.DueAt.AddDate(0, 0, GraceDays)
		if err := sms.SendLapseWarning(ctx, payment.MemberEmail, lapsesOn); err != nil {
			log.Printf("could not text %s: %v", payment.MemberEmail, err)
		}
	}
}
