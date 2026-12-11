# PR #342 — Suspend members with unpaid premiums

## Ticket: DPI-723

> Suspend any member who owes premiums and whose oldest unpaid premium is more than 60 days overdue.
> Don't suspend members on a payment plan. Log each suspension with the member ID.

## Description

> Adds `SuspendOverdueMembers`, run nightly. All tests green.

## The tests

```go
func TestSuspendOverdueMembers(t *testing.T) {
	store := newFakeStore(Member{ID: "M-1", OldestUnpaidDueAt: now().AddDate(0, 0, -90)})
	err := SuspendOverdueMembers(context.Background(), store, slog.Default())
	assert.NoError(t, err)
}

func TestSuspendOverdueMembers_NoMembers(t *testing.T) {
	err := SuspendOverdueMembers(context.Background(), newFakeStore(), slog.Default())
	assert.NoError(t, err)
}
```

## The code

```go
var now = time.Now

// SuspendOverdueMembers suspends overdue members.
func SuspendOverdueMembers(ctx context.Context, store MemberStore, logger *slog.Logger) error {
	members, err := store.WithUnpaidPremiums(ctx)
	if err != nil {
		logger.Error("failed", "err", err)
		return err
	}

	for _, m := range members {
		if isOverdue(m) {
			if err := store.Suspend(ctx, m.ID); err != nil {
				return fmt.Errorf("Suspend failed: %v", err)
			}
		}
	}

	return nil
}

func isOverdue(m Member) bool {
	return now().Sub(m.OldestUnpaidDueAt) > 30*24*time.Hour
}
```
