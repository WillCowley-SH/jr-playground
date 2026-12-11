# Part 2 — Add context as it goes up

An error starts deep in the code ("member not found") and travels up through several functions
before anyone sees it. Each function it passes through knows something the one below didn't:
what it was **trying to do**, and **for whom**. Add that.

## The code

`store.go` is a small in-memory store (a stand-in for the database). `example.go` renews a member:

```go
Renew(store, "M-9999", today)
// error: renew member M-9999: member not found
```

## ✅ Good

```go
member, err := store.Member(memberID)
if err != nil {
	return fmt.Errorf("renew member %s: %w", memberID, err)
}
```

```go
if err := store.Save(member); err != nil {
	return fmt.Errorf("renew member %s: save: %w", memberID, err)
}
```

## ❌ Bad

```go
member, err := store.Member(memberID)
if err != nil {
	return err
}
```

```go
return fmt.Errorf("failed to renew member: %v", err)
```

```go
return errors.New("Error: Could not renew member.")
```

## Why

**A bare `return err` loses where it happened.** In the logs you'd see `member not found`. Which
member? Doing what? There might be twenty places that look members up. With context you see
`renew member M-9999: member not found` and you know exactly where to look.

**Say what you were doing, and the ID.** `renew member M-9999:`. Read the final message left to
right and it tells the story, outermost first:
`process renewals: renew member M-9999: save: database unavailable`.

**Use `%w`, not `%v`.** `%w` **wraps** the original error, so callers can still ask "is this a
`ErrMemberNotFound`?" (Part 3). `%v` just copies its text, and that information is gone.

**Lower case, no full stop, no "failed to" or "error".** Messages get joined together with `: `, so
`Failed to renew member.: Error: Member not found.` reads badly. Every error is a failure; you don't
need to say so.

**Don't add context that's already there.** If `store.Member` already says `member M-9999 not found`,
adding the ID again makes it say it twice. Add what **this** function knows that the one below
didn't.

### Testing it

`assert.ErrorIs` checks the original error is still in there. `assert.EqualError` checks the full
message, so you can see the context reads well.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go` and `exercise_test.go`.

> `ChangePlan` returns every error bare.
>
> 1. Add context to all three, so each says what was being done and for which member (and, where
>    it helps, which plan).
> 2. Make sure all three tests still pass: that proves you used `%w`.
> 3. Add an `assert.EqualError` to each test so the full message is checked too.
>
> ```bash
> go test ./part-2-add-context/ -v
> ```

---

<br>

**Next:** [Part 3 — Check what it is](../part-3-check-what-it-is/)
