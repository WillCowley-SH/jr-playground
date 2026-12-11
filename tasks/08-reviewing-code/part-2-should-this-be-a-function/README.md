# Part 2 — Should this be its own function?

This is the question to ask most often in a review. Someone has pulled code out into a new function,
or several. Most of the time, it shouldn't have been.

## The code

`example.go` approves claims:

```go
Approve(claim, policy) // approved with the amount to pay, or held for pre-authorisation
FormHint(claim)        // the warning the claim form shows
```

## ✅ Good

`Approve` reads top to bottom as the story of the decision:

```go
func Approve(claim Claim, policy Policy) (Decision, error) {
	if claim.AmountPence <= 0 {
		return Decision{}, ErrInvalidAmount
	}

	isPreAuthTreatment := slices.Contains(preAuthTreatments, claim.Treatment)
	isOverPreAuthAmount := claim.AmountPence > preAuthOverPence
	if isPreAuthTreatment || isOverPreAuthAmount {
		return Decision{ClaimID: claim.ID, NeedsPreAuth: true}, nil
	}

	payablePence := payableFor(claim, policy)

	return Decision{ClaimID: claim.ID, IsApproved: true, PayablePence: payablePence}, nil
}
```

The **one** step pulled out is the one with lots of detail the reader doesn't need every time:

```go
// payableFor works out how much of a claim we pay. It's out of Approve because
// the rules stack up (excess, co-payment, the treatment's own cap, then what's
// left of the year's limit), and someone reading Approve only needs the answer.
func payableFor(claim Claim, policy Policy) int {
	afterExcessPence := max(claim.AmountPence-policy.ExcessPence, 0)

	coPaymentPence := afterExcessPence * policy.CoPaymentPercent / 100
	payablePence := afterExcessPence - coPaymentPence

	treatmentCapPence, hasTreatmentCap := policy.TreatmentLimitsPence[claim.Treatment]
	if hasTreatmentCap {
		payablePence = min(payablePence, treatmentCapPence)
	}
	...
```

And the pre-auth check is written out **twice**, in `Approve` and in `FormHint`, on purpose.

## ❌ Bad

```go
func Approve(claim Claim, policy Policy) (Decision, error) {
	if err := validateClaim(claim); err != nil {
		return Decision{}, err
	}
	...
	payable := calculatePayable(claim, policy)

	return buildDecision(claim, payable), nil
}

func validateClaim(claim Claim) error       { return checkAmount(claim.AmountPence) }
func checkAmount(amount int) error          { ... }
func calculatePayable(claim Claim, policy Policy) int { return applyExcess(getRemaining(policy), ...) }
func getRemaining(policy Policy) int        { return policy.AnnualLimitPence - policy.UsedPence }
func applyExcess(amount, excess int) int    { return max(amount-excess, 0) }
func buildDecision(claim Claim, payable int) Decision { return Decision{...} }
```

Every function is short. Every name sounds sensible. And to find out what `Approve` actually does,
you have to open seven functions.

## Why

**Readable first, always.** Every rule below comes back to one question: is the code easier to read
with this function, or without it?

**The good reason to pull code out: to keep the main flow readable.** `payableFor` is several steps,
each with its own rule. Written inside `Approve`, they'd bury the decision (check, pre-auth, pay) under
the arithmetic. Pulled out, `Approve` tells the story in a few lines, and anyone who needs the
arithmetic knows exactly where it is. The detail is moved somewhere you don't have to read **every
time**.

**Not good reasons on their own:**

- **"It's short now."** Six one-line functions aren't simpler than six lines. They're the same six
  lines, scattered.
- **"It's used twice."** Reuse can be a reason, but it isn't enough by itself. The pre-auth check is
  two lines, and it reads perfectly well written out in both places. A helper would add a jump to save
  two lines.
- **"Clean code says so."** Rules like "functions should do one thing" or "don't repeat yourself" are
  good guides, taken too far.

**A little duplication is fine when it reads better.** If the pre-auth rule grew to ten lines, or
changed every month, a shared helper would start to earn its place, so the two copies can't drift
apart. At two lines, the duplication is cheaper than the jump. Our own DLQ job has two loops that look
alike, one for a normal run and one for a replay, on purpose: they do different things when an event
fails, and one shared loop with a flag would be harder to follow.

**It shapes your tests too.** Because the maths is in `payableFor`, that's where the detailed tests
go: a table covering every rule and the edges between them. `Approve`'s tests then only check the
decision it makes (approved, held for pre-auth, rejected), not every sum. Look at `example_test.go`.
When something goes wrong with an amount, you know exactly which tests and which function to look at.

**Every function is a jump.** The reader leaves the code they're reading, finds the function, reads
it, and comes back, holding everything in their head. When the function is one line, they've paid
that cost to read one line they could have read in place.

**The name can hide what it does.** `validateClaim` sounds like it checks lots of things. It checks
one. `buildDecision` sounds like it decides something. It fills in a struct.

### The questions to ask, for every new function in a PR

| Ask | If yes… |
| --- | --- |
| Does it **only call one other function**, or wrap one line? | Fold it in. It's a hop for nothing. |
| Does it just **fill in a struct** or **return a field**? | Fold it in. Write the struct literal where it's used. |
| Would a **well-named variable** do the same job? | `remainingPence := …` beats `getRemaining(policy)`. |
| Does its name have **"and"** in it? | It's two jobs. Probably fold both back in. |
| Is it a chunk of **detail the main flow doesn't need** every time it's read? | **Keep it.** This is the main good reason. (`payableFor`, `partMonthPence` in task 03) |
| Is it used in two places? | Only a reason if the shared part is big, or a rule that must never drift. Otherwise, duplicate. |
| Is it used in two places, but has to **bend** to suit both? | Fold it back into each. Two clear copies beat one confusing function. |

**Folding code in doesn't mean cramming it onto one line.** `min(max(amount-excess, 0), remaining)` is
two rules squeezed together. Give each step its own line and a name (`afterExcessPence`,
`payablePence`), and a short comment where the why isn't obvious.

### How to say it in a review

Point at the function, say what feels off, suggest the simpler shape. One or two sentences:

> `getRemaining` only wraps one subtraction and is used once. Could this be
> `remainingPence := policy.AnnualLimitPence - policy.UsedPence` inside `Approve`?

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `exercise.go` is someone's PR. There are **seven** functions below `ApproveReferral`.
>
> 1. **Review first.** In your PR description, make a table: each function, **keep** or **fold in**,
>    and why. The question that matters most: is `ApproveReferral` easier to read with it, or without it?
> 2. **Then do it.** Fold in the ones that should go. The tests must stay green.
> 3. Find the other thing in the file that you'd comment on (it's not a function).
>
> ```bash
> go test ./part-2-should-this-be-a-function/ -v
> ```
>
> Done when `ApproveReferral` reads top to bottom without opening anything else, and every function
> left has a reason you could say out loud.

---

<br>

**Next:** [Part 3 — Abstractions that don't earn their place](../part-3-abstractions-that-dont-earn-their-place/)
