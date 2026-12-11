# Part 1 — How to review

Reviewing isn't proofreading. Your job is to answer: **will this work, and will the next person be
able to understand and change it?** Here's an order that gets you there.

## ✅ Good: a review in five steps

1. **Read the ticket and the PR description.** What is this meant to do? You can't judge code
   against a goal you don't know.
2. **Read the tests first.** They tell you what the author thinks the code does. Is the main case
   there? The failure cases? The edges? Would a test fail if the change broke?
3. **Read the main function top to bottom.** Does it read as a story (task 06)? Every time you have
   to jump to another function, ask whether that jump earned its place (Part 2).
4. **Then the details:** names, magic values, errors, comments (tasks 02–05). The checklist in Part 4
   covers these.
5. **Run it** if you can. Check out the branch and run the tests.

## ✅ Good: a review comment

> **suggestion:** `getRemaining` only wraps one subtraction and is used once. Could this be
> `remainingPence := policy.AnnualLimitPence - policy.UsedPence` inside `Approve`?

> **blocking:** If `Save` fails, this logs it and returns `nil`, so the member is told their claim
> was sent when it wasn't. This needs to return the error.

> **question:** Why is the window 30 days here and 28 in `renewals.go`? Should they be the same constant?

## ❌ Bad

> This is wrong.

> I'd have done it differently.

> nit nit nit nit nit (forty comments about spacing, none about the bug)

> LGTM 👍 (after two minutes on a 400-line PR)

## Why

**Start with what it's for.** Code can be beautiful and still do the wrong thing. The ticket is
what you're checking against.

**Tests first, because they're the cheapest way in.** They show what the author meant, and gaps in
them are often where the bugs are.

**Big things before small things.** A wrong design or a real bug matters far more than a name. If
you lead with twenty small comments, the one that matters gets lost.

**Label every comment** so the author knows what to do with it:

| Label | Means |
| --- | --- |
| **blocking** | Must change before merging: a bug, data loss, a security issue, a broken rule |
| **suggestion** | Would make it better; the author can push back |
| **question** | You don't understand something. Maybe it's fine, maybe it's not |
| **nit** | Tiny and optional. Use sparingly |

**Say what to change, and why, in a sentence or two.** "This is wrong" makes the author guess. Point
at the line, say what feels off, and suggest the simpler shape.

**Review the code, not the person.** "This function does two jobs", not "you always do this".

**Ask when you're not sure.** A question is a perfectly good review comment. Half the time you'll
learn something; the other half, you'll have found a problem.

**Reviewing AI-written code is the same job.** It often looks tidy and confident. That's exactly why
you need to read it properly: tidy-looking code with a bug in it is the easiest kind to approve by
mistake.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in [`PR.md`](PR.md).

> `PR.md` is a small pull request: a ticket, a description, a test and the code.
>
> Review it using the five steps. Write your comments in your own PR, each one:
>
> - pointing at a line or function
> - labelled **blocking**, **suggestion**, **question** or **nit**
> - saying what to change and why, in one or two sentences
>
> Then answer: would you approve it, request changes, or just comment? Why?

---

<br>

**Next:** [Part 2 — Should this be its own function?](../part-2-should-this-be-a-function/)
