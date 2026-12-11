# Part 4 — Comments in code

Good comments explain **why**. The code already says **what**.

## The code

`example.go` decides when a member's plan lapses after a missed payment, and warns them:

```go
LapsesOn(member)                          // due date + 14 days, true
WarnIfLapsing(ctx, notifier, member)      // sends a warning if their plan will lapse
```

## ✅ Good

```go
// GraceDays is how long after a missed payment a plan stays active.
// Source: DPI-412, agreed with the compliance team.
const GraceDays = 14
```

```go
// MissedPaymentAt is when the first unpaid premium was due. It's the zero
// time when every premium has been paid.
MissedPaymentAt time.Time
```

```go
// The grace period counts from the due date, not from when we noticed the
// payment was missed, so a slow payments run doesn't give extra days.
return member.MissedPaymentAt.AddDate(0, 0, GraceDays), true
```

```go
// TODO(DPI-430): stop warning twice when the job runs twice in a day.
```

```go
// Notifier tells a member about their plan. It's an interface so tests can use
// a fake that records messages instead of sending them.
//
// Implemented by:
//   - SendLapseWarning: [EmailNotifier.SendLapseWarning]
type Notifier interface {
```

## ❌ Bad

```go
// The member ID.
MemberID string

// check if they've paid
if reinstatement.PaidAt.IsZero() {
	// return false
	return false
}

// if reinstatement.OwedPence > 0 {
// 	return false
// }

// TODO: what about part payments?

// 30 days
deadline := lapsedOn.AddDate(0, 0, 30)
```

## Why

**Explain decisions the code can't show.** "Counts from the due date, not from when we noticed" is a
choice someone made for a reason. Without the comment, the next person "fixes" it. That's what
comments are for: business rules, quirks of another system, workarounds, and why a simpler way
wasn't used.

**Say where a business rule comes from.** `Source: DPI-412, agreed with the compliance team.` Then
anyone can check it's still right, and knows who to ask.

**Don't repeat the code.** `// check if they've paid` above `if reinstatement.PaidAt.IsZero()`, and
`// return false` above `return false`, are just noise. Worse, when the code changes and the comment
doesn't, they lie. If the code isn't clear without a comment, improve the names first (task 02).

**Field comments only when the name leaves something out**, like units, format, or what an empty
value means. `MissedPaymentAt` needs one (what does the zero time mean?). `MemberID` doesn't.

**Every `TODO` has a Jira key**: `TODO(DPI-430): …`. A `TODO` with no ticket is a wish nobody will
ever pick up. If it's worth doing, raise a ticket. If it isn't, delete the comment.

**Delete commented-out code.** Git remembers it. Left in, nobody knows if it's meant to come back,
and it rots as the code around it changes.

**`// 30 days` is a magic number with a comment stuck on.** Name it instead (task 02).

**Interfaces link to the real code.** Clicking a method on an interface doesn't take you to the code
that runs. The `Implemented by:` list does, using Go doc links in square
brackets.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> Go through every comment in `exercise.go`. For each one, decide: **delete**, **fix**, or **keep**.
>
> - Delete the ones that repeat the code, and the commented-out code.
> - Replace `// 30 days` with a named constant that has a proper comment. Make up a sensible source
>   (a Jira key or Confluence page).
> - Give the `TODO` a Jira key (make one up, e.g. `DPI-999`).
> - Write a real doc comment for `Reinstatement` and `CanReinstate` (Part 3).
> - Keep only the field comments that tell you something the name doesn't.
>
> ```bash
> go test ./part-4-comments-in-code/ -v
> ```
>
> In your PR, list each comment you deleted and say in a few words why.

---

<br>

**Next:** [Part 5 — Put it together](../part-5-put-it-together/)
