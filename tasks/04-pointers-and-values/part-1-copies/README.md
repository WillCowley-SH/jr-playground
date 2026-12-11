# Part 1 — Go copies values

When you pass something to a function in Go, the function gets a **copy**. Change the copy, and the
original doesn't change. This one rule explains most pointer questions.

## The code

`example.go` records a paid claim against a policy:

```go
updated := WithClaimPaid(policy, 5000) // updated.UsedPence went up; policy didn't change
```

## ✅ Good

```go
// WithClaimPaid returns a copy of the policy with a paid claim added to what's
// been used. The policy you pass in is left exactly as it was.
func WithClaimPaid(policy Policy, amountPence int) Policy {
	policy.UsedPence += amountPence

	return policy
}
```

```go
policy = WithClaimPaid(policy, 5000)
```

## ❌ Bad

```go
func RecordClaim(policy Policy, amountPence int) {
	policy.UsedPence += amountPence
}
```

```go
RecordClaim(policy, 5000)
fmt.Println(policy.UsedPence) // still the old value
```

It compiles. It runs. It does **nothing**.

## Why

**The function changed its own copy.** `RecordClaim` got a copy of `policy`, added to the copy, and
threw it away when it returned. The caller's `policy` never changed. No error, no warning: the
claim just isn't recorded. This is one of the most common bugs in Go code written by people new to
it.

**Two ways to fix it**, and both are fine:

| Return a new value | Pass a pointer |
| --- | --- |
| `func WithClaimPaid(policy Policy, amountPence int) Policy` | `func RecordClaim(policy *Policy, amountPence int)` |
| `policy = WithClaimPaid(policy, 5000)` | `RecordClaim(&policy, 5000)` |
| The caller can see something changed, and chooses to keep it | Changes the caller's policy directly |

**For small structs, prefer returning a new value.** It's obvious at the call site that something
changed (`policy = ...`), nothing else can change your copy behind your back, and the function is
easy to test. Part 2 covers when a pointer is the better choice.

### What `&` and `*` mean

- `&policy` means "the address of `policy`": a pointer to it.
- `*Policy` is the type "pointer to a `Policy`".
- Through a pointer, `policy.UsedPence += 5000` changes the original. (Go follows the pointer for you.)

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> `ApplyLoyaltyDiscount` is meant to give long-standing members a 5% discount. It doesn't work.
>
> 1. Write a test in `exercise_test.go` that shows it doesn't work. Run it and watch it fail.
> 2. Fix the function. Pick **one** of the two ways from the table above.
> 3. In your PR, say which way you picked and why.
>
> ```bash
> go test ./part-1-copies/ -v
> ```

---

<br>

**Next:** [Part 2 — When to use a pointer](../part-2-when-to-use-a-pointer/)
