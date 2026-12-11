# Part 5 — Put it together

A realistic PR. It's AI-assisted, it looks tidy, its description is confident, and its tests pass.
Review it properly.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5A — REVIEW IT ✏️ ✏️ ✏️

## 👉 This is your task, in [`PR.md`](PR.md).

> Review it the way you would at work, using the five steps from Part 1 and the
> [checklist](../part-4-the-rest-of-the-checklist/REVIEW-CHECKLIST.md).
>
> 1. **Against the ticket:** list its four rules. Which are in the code? Which aren't?
> 2. **The tests:** for each, would it fail if the code it tests broke?
> 3. **Every function:** keep or fold in (Part 2), with the reason.
> 4. **Abstractions:** does each one earn its place (Part 3)?
> 5. **The details:** everything else from the checklist.
>
> Write every comment you'd leave, labelled, blocking ones first.

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5B — THE BUG ✏️ ✏️ ✏️

## 👉 This is your task, in your PR description.

> There's a bug that means **every member who cancels after cooling-off gets £0 back**.
>
> 1. Find it. Follow a cancellation after three months through every function, writing down the value
>    at each step.
> 2. Why didn't the tests catch it?
> 3. Why is it so hard to see in this code? Would it be easier to spot if the code were written out in
>    one function?

---

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5C — REWRITE IT ✏️ ✏️ ✏️

## 👉 This is your task, in your PR description.

> Write what `Refund` should look like, as a code block: one readable function (plus any helper that
> truly earns its place), every rule from the ticket, the bug fixed, errors handled properly. Then the
> tests you'd want to see.

---

<br>

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
