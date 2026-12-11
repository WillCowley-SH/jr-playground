# Part 3 — Shape

Good code reads top to bottom: get the odd cases out of the way first, then do the main thing.
You shouldn't have to hold five open `if`s in your head to know where you are.

## The code

`example.go` decides whether a claim needs a person to check it:

```go
NeedsManualReview(claim, member, isCheckUp) // true if suspended, large, or a new member's non-check-up
ClaimsForMember(claims, "M-1001")           // just that member's claims
```

## ✅ Good

```go
func NeedsManualReview(claim Claim, member Member, isCheckUp bool) bool {
	if member.IsSuspended {
		return true
	}

	if claim.AmountPence > ManualReviewOverPence {
		return true
	}

	newMemberUntil := member.JoinedAt.AddDate(0, 0, NewMemberDays)
	isNewMember := claim.SubmittedAt.Before(newMemberUntil)

	return isNewMember && !isCheckUp
}
```

```go
for _, claim := range claims {
	if claim.MemberID != memberID {
		continue
	}

	memberClaims = append(memberClaims, claim)
}
```

## ❌ Bad

```go
func NeedsManualReview(claim Claim, member Member, isCheckUp bool) bool {
	if !member.IsSuspended {
		if claim.AmountPence <= ManualReviewOverPence {
			if claim.SubmittedAt.Before(member.JoinedAt.AddDate(0, 0, NewMemberDays)) && !isCheckUp {
				return true
			} else {
				return false
			}
		} else {
			return true
		}
	} else {
		return true
	}
}
```

## Why

**Return early.** Each `if` at the top deals with one case and gets out. By the time you reach the
bottom, you know every odd case is handled, and the main logic sits at the left edge. In the bad
version, to know when it returns `true` you have to track three levels of `if` **and** their
`else`s.

**No `else` after a `return`.** If the `if` returns, the code after it only runs when the condition
was false anyway. The `else` adds a level of nesting for nothing.

**Two levels of nesting at most.** If you're deeper than that, pull the inside out with an early
return or a `continue`, or give that piece its own well-named function.

**`continue` in a loop.** Skip the items you don't want at the top of the loop body, the same way
you return early from a function. Then the real work isn't buried in an `if`.

**Name a condition.** `claim.SubmittedAt.Before(member.JoinedAt.AddDate(0, 0, NewMemberDays))` makes
you work out what it means. `isNewMember` tells you. When a condition joins several checks, or isn't
obvious, give it a name.

**Do the work, then return.** `return errors.Join(readErr, saveProgress(ctx))` hides a call that
changes things inside a `return`. Readers skim `return` lines. Put the work on its own line:

```go
saveErr := saveProgress(ctx)

return errors.Join(readErr, saveErr)
```

**Blank lines between steps.** A blank line between each step of a function (the guards, the
calculation, the return) works like a paragraph break.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `ShouldSendReminder` works, but it's three levels deep with `else`s everywhere.
>
> Rewrite it so that:
>
> - the odd cases return early, at the top
> - there's no `else` after a `return`
> - nothing is nested more than two levels deep
> - the "already sent today" check has a name that reads as a question
> - the magic `30` is gone (Part 2)
>
> ```bash
> go test ./part-3-shape/ -v
> ```
>
> Done when every test still passes and you can read the function top to bottom without going back.

---

<br>

**Next:** [Part 4 — Put it together](../part-4-put-it-together/)
