# Part 5 — Put it together

No worked example this time. `lapse.go` texts members whose plan is about to lapse for missed
payments. It gets every dependency for itself, so it can't be tested, and it has a bug that would text
the wrong people.

## The code

- `outside.go` stands in for the real payments database and text message provider. Don't change it.
- `lapse.go` has `WarnLapsingMembers`, which reads the clock, a database and a text provider it set up
  in `init()`.
- `lapse_test.go` has the only test it's possible to write right now. It checks nothing.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — MAKE IT TESTABLE ✏️ ✏️ ✏️

## 👉 This is your task, in `lapse.go`.

> Use Parts 1–4:
>
> - **Spot the dependencies (Part 1):** list them all in your PR.
> - **Interfaces at the edge (Part 2):** small interfaces for the database and the text sender, each
>   with an `Implemented by:` link and a `var _` check. Nothing else gets one.
> - **Build once (Part 4):** a type built with `NewX(...)`, no globals, no `init()`. `today` is a parameter.
> - **Errors (task 05):** return the error if the payments can't be read; log each failed text, once,
>   with the member, and carry on.
> - **Wire it up:** add a `cmd/lapse/main.go` that reads `PAYMENTS_DB` and `SMS_API_KEY`, fails fast if
>   either is missing, builds the real things, and runs it.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — TEST IT, FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `lapse_test.go`.

> Replace the test that checks nothing with real tests, using fakes (Part 3). Read the doc comment on
> `WarnLapsingMembers` and test every promise in it. Read `outside.go` carefully too.
>
> One of your tests should fail. In your PR: who would have got a text they shouldn't have, and how
> would they feel? Then fix it.
>
> Also test: one text failing doesn't stop the others; and nobody is texted if the payments can't be read.
>
> ```bash
> go test ./part-5-put-it-together/... -v
> ```

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5C — REVIEW ✏️ ✏️ ✏️

## 👉 This is your task, in [`REVIEW.md`](REVIEW.md).

> An AI tool was asked to "add dependency injection" to some code. Review what it did. No AI, just you.

---

<br>

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
