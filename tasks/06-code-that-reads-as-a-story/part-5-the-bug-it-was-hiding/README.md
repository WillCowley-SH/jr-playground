# Part 5 — The bug it was hiding

Code that's hard to read hides bugs. Now `retryjob` reads as a story, read the doc comment on `Run`
again, then read what the replay actually does.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — FIND THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in `retryjob/`.

> The doc comment says: *"A replay of cfg.Range saves nothing and re-adds nothing."*
>
> 1. Is that true? Write a test that replays a range where the insurer fails one claim, and checks
>    what's on the queue afterwards. (If you already spotted this in Part 2, great: write the test
>    now anyway.)
> 2. In your PR: what would happen in real life if someone replayed a range of 500 claims while the
>    insurer was down?
> 3. Fix it.
> 4. Why was it so easy to miss in the original code? One sentence.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — ONE MORE ✏️ ✏️ ✏️

## 👉 This is your task, in `retryjob/`.

> What happens to a message on the queue that isn't valid JSON (say, the bytes `not json`)?
>
> 1. Write a test that puts one on the queue and runs the job. Follow what happens to it, all the way
>    to the insurer.
> 2. Decide what **should** happen. Can retrying ever fix it? Should the job stop, skip it, or log it
>    loudly and carry on? There's more than one good answer: pick one and say why in your PR.
> 3. Make it do that, and test it.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5C — REVIEW ✏️ ✏️ ✏️

## 👉 This is your task, in [`REVIEW.md`](REVIEW.md).

> An AI tool was asked to "make this code more readable". Review what it did. No AI, just you.

---

<br>

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
