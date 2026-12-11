# Part 3 — Pointer receivers

A method's receiver follows the same rule as any other parameter: `(policy Policy)` gets a copy,
`(policy *Policy)` gets the original.

## The code

`example.go` has a `Policy` that records claims against its annual limit:

```go
policy.RecordClaim(30000)
policy.RemainingPence() // 70000 less than before
```

## ✅ Good

```go
// RecordClaim doesn't check the limit: that's decided before a claim is paid,
// and by then it has to be recorded whatever the total.
func (policy *Policy) RecordClaim(amountPence int) {
	policy.usedPence += amountPence
}

// RemainingPence can be negative if RecordClaim took the policy over its limit.
func (policy *Policy) RemainingPence() int {
	return policy.AnnualLimitPence - policy.usedPence
}
```

## ❌ Bad

```go
func (policy Policy) RecordClaim(amountPence int) {
	policy.usedPence += amountPence
}

func (policy *Policy) RemainingPence() int { ... }
```

## Why

**A method that changes its receiver needs a pointer.** With `(policy Policy)`, `RecordClaim`
changes a copy and throws it away, exactly like Part 1. The call `policy.RecordClaim(30000)`
**looks** like it changes `policy`, which makes this bug even easier to miss.

**If one method needs a pointer, give them all one.** Mixing `Policy` and `*Policy` receivers on
the same type makes every reader stop and check which is which, and it causes confusing errors with
interfaces later. Pick one per type:

| The type… | Receivers |
| --- | --- |
| Has any method that changes it | `*T` on **every** method |
| Holds something that mustn't be copied (a mutex, a connection, a client) | `*T` on every method |
| Is small and never changed by its methods | `T` on every method (like `Claim` in task 03) |

**You don't need `&` to call it.** Go does it for you: `policy.RecordClaim(30000)` works on a
`Policy` variable even though the method wants a `*Policy`.

**Private fields protect the rule.** `usedPence` is private, so the only way to change it is through
`RecordClaim`. Nobody can set it to something odd by accident.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> `Invoice.AddLine` is broken, and the receivers on `Invoice` are a mix of `Invoice` and `*Invoice`.
>
> 1. Write a test that adds two lines and checks the total and the line count. Watch it fail.
> 2. Fix `AddLine`.
> 3. Make the receivers consistent, following the table above.
>
> ```bash
> go test ./part-3-pointer-receivers/ -v
> ```

---

<br>

**Next:** [Part 4 — Gotchas](../part-4-gotchas/)
