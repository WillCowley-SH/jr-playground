# Part 2 — Methods or functions?

A method belongs to a type: `policy.RemainingPence()`. A function stands on its own:
`TotalUsedPence(policies)`. Choosing between them is about who owns the job.

## The code

`example.go` has a `Policy` type with three methods and one plain function:

```go
policy.RemainingPence()  // how much of the limit is left
policy.HasReachedLimit() // is it all used up?
policy.Covers("filling") // is this treatment on it?
TotalUsedPence(policies) // across several policies
```

## ✅ Good

```go
// RemainingPence can be negative: the claims team can pay over the limit by
// hand, for example after a complaint.
func (policy Policy) RemainingPence() int {
	return policy.AnnualLimitPence - policy.UsedPence
}
```

At the call site it reads like English: `if policy.HasReachedLimit()`.

## ❌ Bad

```go
func GetPolicyRemainingPence(p Policy) int {
	return p.AnnualLimitPence - p.UsedPence
}

func (p Policy) Remaining() int { ... }
func (pol Policy) Covers(t string) bool { ... }
```

## Why

**Make it a method when it's about one thing.** Everything `RemainingPence` needs is on the
`Policy`, and the answer is about that policy. As a method, it lives with the type, and shows up in
autocomplete when you type `policy.`. That's where people look.

**Keep it a function when no single thing owns it.** `TotalUsedPence` works across many policies.
Hanging it off one of them would be odd. Functions are fine; not everything needs a type.

**No type name in a method name.** `GetPolicyRemainingPence(policy)` says "policy" twice at the call
site. The receiver already tells you what it's about: `policy.RemainingPence()`.

**No getters for public fields.** If `AmountPence` is a public field, read it:
`claim.AmountPence`. A `GetClaimAmount()` that just returns it is one more thing to read and
maintain for nothing. (And if you ever do need a getter, Go leaves out `Get`: `claim.Amount()`.)

**Receiver names: the full word, the same every time.** Lots of Go code uses one letter
(`func (p Policy)`). We don't, for the same reason we don't use one-letter names anywhere: `policy`
says what it is. And use the **same** name on every method of the type, so readers don't wonder
whether `pol` and `policy` are different things.

**`Policy` vs `*Policy`?** These methods only read the policy, so they take a copy. Methods that
**change** it need a pointer receiver. That's [task 04](../../04-pointers-and-values/).

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> The three functions in `exercise.go` are all about one `Claim`.
>
> 1. Turn the ones that earn their place into methods on `Claim`, with a receiver called `claim`.
> 2. Drop the type name from their names: `claim.IsPaid()`, not `claim.ClaimIsPaid()`.
> 3. One of them shouldn't exist at all. Delete it, and update its test to read the field.
> 4. Update `exercise_test.go` to call the methods. Keep every case.
>
> ```bash
> go test ./part-2-methods/ -v
> ```

---

<br>

**Next:** [Part 3 — Doc comments](../part-3-doc-comments/)
