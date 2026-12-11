# Part 5 — Put it together

No worked example this time. `submit.go` takes claims from the app and saves them. It breaks every
rule from Parts 1–4, and one of those breaks means members are told their claim was sent in when
it wasn't.

## The code

```go
id, err := Submit(logger, store, "M-1001", "9500") // saves the claim, returns its ID
StatusFor(err)                                       // the HTTP status to send back
```

The tests in `submit_test.go` pass.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `submit_test.go`.

> The database goes down for a minute (in the tests: set `store.failSavesWith`). A member sends in a
> claim during that minute.
>
> 1. Write a test that shows what the member is told, and whether the claim was saved. It should fail.
> 2. In your PR, say in one sentence what would happen to that member's claim in real life.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — CLEAN IT UP ✏️ ✏️ ✏️

## 👉 This is your task, in `submit.go`.

> Fix the bug, then go through `Submit` and `StatusFor` using Parts 1–4:
>
> - **Never ignore an error (Part 1):** what happens when someone types `"12.50"` or `"abc"`?
> - **Add context (Part 2):** say what was being done and for which member.
> - **Check what it is (Part 3):** `StatusFor` mustn't depend on the message text. Add the sentinel or
>   error type it needs.
> - **Handle once (Part 4):** `Submit` shouldn't log what it returns. Does `Submit` need a logger at all?
>
> Update the tests to match, and add one for each thing you fixed.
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
