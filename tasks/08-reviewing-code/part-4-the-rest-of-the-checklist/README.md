# Part 4 — The rest of the checklist

Parts 2 and 3 covered the thing reviewers miss most: code split up or abstracted for no reason. The
rest of what to look for, you've already learned in tasks 01–07. This part puts it in one list you
can keep open while you review.

## The checklist

[`REVIEW-CHECKLIST.md`](REVIEW-CHECKLIST.md). It goes in order of what matters most:

1. **Does it do the right thing?** Against the ticket.
2. **Is it tested properly?** Would the tests fail if it broke?
3. **Does it read as a story?** Parts 2 and 3.
4. **The details.** Names, magic values, errors, comments.
5. **Before you press the button.** Labels, order, did you run it.

## ✅ Good: a test that would catch a break

```go
// Assert
require.Len(t, sender.sent, 1)
assert.Equal(t, "sam@example.com", sender.sent[0].To)
```

## ❌ Bad: a test that would pass even if the code did nothing

```go
// Assert
assert.Nil(t, err)
```

## Why

**Check the code against the ticket, line by line.** The easiest bug to miss in review is a rule that
isn't there at all. Nothing on the page looks wrong, because the missing part isn't on the page.
Read the ticket, list its rules, and find each one in the code.

**Check numbers against the ticket too.** If the ticket says 14 days and the code says 10, one of
them is wrong. Usually it's the code.

**Ask of every test: would this fail if the code broke?** A test that only checks there was no error
passes when the function does nothing at all. It gives a green tick and false confidence. Try it in
your head: delete the main line of the function. Does the test go red?

**Big things first.** Order your review the way the checklist does. A missing business rule matters
far more than a variable name.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in [`PR.md`](PR.md).

> Review `PR.md` with [`REVIEW-CHECKLIST.md`](REVIEW-CHECKLIST.md) open. Go through it **in order**.
>
> 1. Write every comment you'd leave, labelled, blocking ones first.
> 2. For each test in the PR: would it fail if the code it tests broke? Say how you checked.
> 3. Approve, request changes, or comment?

---

<br>

**Next:** [Part 5 — Put it together](../part-5-put-it-together/)
