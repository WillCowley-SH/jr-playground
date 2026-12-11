// Command reminders sends overdue payment reminders. It's the one place the
// real database, mail server and logger are built, from the job's settings.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	reminders "brightcare/reminders/part-4-build-once-wire-in-main"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("reminders job failed", "error", err)
		os.Exit(1)
	}
}

// run reads the settings, builds the real dependencies once, and runs the job.
func run(logger *slog.Logger) error {
	databaseAddress, err := setting("PAYMENTS_DB")
	if err != nil {
		return err
	}

	mailHost, err := setting("SMTP_HOST")
	if err != nil {
		return err
	}

	payments := reminders.NewPaymentsDB(databaseAddress)
	sender := reminders.NewSMTPSender(mailHost)
	service := reminders.NewService(payments, sender, logger)

	if err := service.SendOverdueReminders(context.Background(), time.Now()); err != nil {
		return fmt.Errorf("run reminders: %w", err)
	}

	return nil
}

// setting returns an environment setting, or an error naming it if it's empty.
func setting(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("setting %s is not set", name)
	}

	return value, nil
}
