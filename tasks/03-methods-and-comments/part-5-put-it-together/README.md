# Part 5 — Put it together

No worked example this time. `pricing.go` gets almost everything from Parts 1–4 wrong, and it's
hiding a bug that comes straight from one of them.

## The code

`pricing.go` prices a plan for a number of people, and lets a promo code take a percentage off:

```go
ApplyPromoCode("SPRING10")   // true
quote, _ := GetQuote("plus", 2)
quote.Total()                // what they pay each month
```

The tests in `pricing_test.go` pass.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `pricing_test.go`.

> Picture this running in a real service, handling quotes for lots of people one after another.
> One person uses a promo code. What happens to the next person's quote?
>
> 1. Write a test that shows the problem. It should fail.
> 2. In your PR, say which rule from Part 1 would have stopped this happening.
>
> Don't fix it yet: you'll fix it as part of 5B.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — CLEAN IT UP ✏️ ✏️ ✏️

## 👉 This is your task, in `pricing.go`.

> Use everything from Parts 1–4:
>
> - **Public or private:** only what callers need is exported, and no public `var`s.
> - **Methods:** the right things are methods, receivers are full words, no `Get`.
> - **Doc comments:** every one starts with the name and says something useful.
> - **Comments in code:** delete the noise, `TODO`s have a Jira key.
> - **Fix the bug** so one person's promo can never affect anyone else's quote. Hint: the promo
>   belongs to **one quote**, not to the whole package. Pass it in.
>
> You'll need to change how the tests call the code. Keep every case, including your new one.
>
> ```bash
> go test ./part-5-put-it-together/ -v
> ```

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
