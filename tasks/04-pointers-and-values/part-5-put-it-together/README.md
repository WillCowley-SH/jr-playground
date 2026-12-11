# Part 5 — Put it together

No worked example this time. `payments.go` runs the payments that pay dentists for approved
claims. It has pointers where they're not needed, and it's missing one where it is. The result is
a bug that would pay dentists **twice**.

## The code

```go
run := NewRun(&runAt)
run.Add(payment)
run.SettleAll()   // pays everything not yet paid
run.Unsettled()   // what's still to pay
```

The test in `payments_test.go` passes.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `payments_test.go`.

> After `SettleAll`, everything should be paid. Picture the job running again an hour later.
>
> 1. Write a test that shows what goes wrong. It should fail.
> 2. In your PR, say in one sentence what would happen to real dentists if this shipped.
>
> Then fix it in `payments.go`.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — CLEAN IT UP ✏️ ✏️ ✏️

## 👉 This is your task, in `payments.go`.

> Go through every pointer and every receiver, and decide using Parts 1–4:
>
> - Which pointers have a real reason (Part 2's table)? Remove the ones that don't. Is a missing
>   dentist ID or amount ever valid?
> - Are the receivers on `Run` consistent (Part 3)?
> - Can a caller change the run's payments, or `SettledPence`, from outside (Part 4, and task 03)?
>
> Update the tests to match. Keep the bug test.
>
> ```bash
> go test ./part-5-put-it-together/ -v
> ```
>
> In your PR, list each pointer you removed or kept, with a few words on why.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5C — REVIEW ✏️ ✏️ ✏️

## 👉 This is your task, in [`REVIEW.md`](REVIEW.md).

> Review some AI-written code against everything in this task. No AI, just you.

---

<br>

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
