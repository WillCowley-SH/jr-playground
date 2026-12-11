# Part 4 — Put it together

No worked example this time. `renewals.go` breaks almost every rule from Parts 1–3, and it's
hiding a bug that the bad names make hard to see.

## The code

`renewals.go` has two exported functions:

- `MarkRenewed` finds a member by ID and moves their renewal date on a year.
- `GetDue` lists the members who should get a renewal reminder today.

The tests in `renewals_test.go` pass.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4A — CLEAN IT UP ✏️ ✏️ ✏️

## 👉 This is your task, in `renewals.go`.

> Use everything from Parts 1–3:
>
> - **Names:** no one-letter names or abbreviations, booleans that read as questions, no `Get`.
> - **Magic values:** a type and constants for the status, names for `30` and `365`, and no `-1`.
> - **Shape:** early returns, `continue`, at most two levels deep, named conditions.
>
> Keep the tests passing as you go (update the names in them too). Do it in small steps and run the
> tests after each one.
>
> ```bash
> go test ./part-4-put-it-together/ -v
> ```

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4B — FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `renewals_test.go` and then `renewals.go`.

> There's a bug in `MarkRenewed`. Once the code is clean, it should be much easier to spot.
>
> 1. Write a test that shows it. It should fail.
> 2. Write one sentence in your PR: what's wrong, and why the old code made it easy to miss.
> 3. Fix it. The test goes green, and stays in to stop it coming back.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4C — REVIEW ✏️ ✏️ ✏️

## 👉 This is your task, in [`REVIEW.md`](REVIEW.md).

> Review some AI-written code against everything in this task. No AI, just you.

---

<br>

## Stretch (optional)

Is 365 days always a year? Look at what `AddDate(0, 0, 365)` does for a member whose renewal falls
in 2028. What should it be? Write it in your PR. (Don't change the behaviour without a test that
shows why.)

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
