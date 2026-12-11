# Part 4 — Setup helpers

When lots of tests need the same long setup, build it once in a helper. Each test then changes
only the one thing it's about, so that thing is the first thing you read.

## The code

`member.go` has one function:

```go
CanClaim(member, day) // false if suspended, owing premiums, or joined under 90 days ago
```

A `Member` has six fields. Every test needs a whole one.

## ✅ Good

From `member_test.go`. The helper builds a member who **can** claim:

```go
func setupMember(t *testing.T, changes ...func(*Member)) Member {
	t.Helper()

	member := Member{
		ID:           "M-1001",
		Name:         "Sam Patel",
		Plan:         "plus",
		PlanStart:    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		IsSuspended:    false,
		ArrearsPence: 0,
	}
	for _, change := range changes {
		change(&member)
	}
	return member
}
```

Then each test changes only what it's testing:

```go
func TestCanClaim_ShouldReturnFalse_WhenMemberIsSuspended(t *testing.T) {
	// Arrange
	member := setupMember(t, func(member *Member) {
		member.IsSuspended = true
	})

	// Act
	got := CanClaim(member, claimDay)

	// Assert
	assert.False(t, got)
}
```

You can see in one glance: a normal member, but suspended, can't claim.

## ❌ Bad

### Copy and paste

```go
func TestCanClaim_ShouldReturnFalse_WhenMemberIsSuspended(t *testing.T) {
	member := Member{
		ID:           "M-1001",
		Name:         "Sam Patel",
		Plan:         "plus",
		PlanStart:    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		IsSuspended:    true,
		ArrearsPence: 0,
	}
	assert.False(t, CanClaim(member, time.Now()))
}
```

…and the same nine lines again in every other test.

### A helper that hides too much

```go
func suspendedMember() Member { ... }
func memberInArrears() Member { ... }
func newMemberInWaitingPeriod() Member { ... }

func TestCanClaim_ShouldReturnFalse_WhenMemberIsSuspended(t *testing.T) {
	assert.False(t, CanClaim(suspendedMember(), time.Now()))
}
```

## Why

**Copy and paste buries the point.** Which of those nine lines is the test about? You have to
compare it with the other tests to spot that `IsSuspended` is `true` here. With the helper, the one
line that matters is the only line there.

**Copy and paste is a pain to change.** Add a field to `Member` and you edit every test.

**Hiding the change in the helper's name is just as bad.** `suspendedMember()` reads nicely, but
to know what's actually set up you have to go and read it. And you end up with a new helper for
every test. One helper that builds a **typical** value, plus a visible change in each test, gives
you the short test **and** shows what it's about.

**Start the name with `setup`.** `setupMember`, `setupPolicy`, `setupClaim`. When you see
`setup…` in a test, you know straight away it's building test data and not the code being tested.

**`t.Helper()`** tells Go that this function is a helper. If something in it ever fails, Go
reports the line in the test that called it, which is the line you need to look at.

**Never `time.Now()` in a test.** `claimDay` is a fixed date, so the tests give the same answer
every day. With `time.Now()`, a test that checks the 90-day waiting period could pass today and
fail in three months.

### When to add a helper

When the same setup appears in **more than two** tests. Before that, a little repetition is easier
to read than a jump to another function.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `member_test.go`.

> Rules live on boundaries. Add two tests using `setupMember`:
>
> 1. A member whose plan started **exactly 90 days** before `claimDay` **can** claim.
> 2. A member whose plan started **89 days** before `claimDay` **can't**.
>
> Hint: `claimDay.AddDate(0, 0, -90)`.
>
> ```bash
> go test ./part-4-setup-helpers/ -v
> ```

---

<br>

**Next:** [Part 5 — Errors](../part-5-errors/)
