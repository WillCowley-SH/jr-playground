# Part 4 — Handle it once

Every error should be dealt with **once**: either you **return** it (with context, Part 2) or you
**handle** it (log it, retry, show a message). Never both.

## The code

`example.go` renews a list of members. One failing doesn't stop the rest:

```go
RunRenewals(logger, store, []string{"M-1001", "M-9999"}, today)
// logs once: renewal failed member_id=M-9999 error="renew member M-9999: member not found"
```

## ✅ Good

The function that does the work returns the error, with context, and logs nothing:

```go
func Renew(store *Store, memberID string, renewedOn time.Time) error {
	member, err := store.Member(memberID)
	if err != nil {
		return fmt.Errorf("renew member %s: %w", memberID, err)
	}
	...
```

The top of the job is the one place that logs:

```go
for _, memberID := range memberIDs {
	if err := Renew(store, memberID, today); err != nil {
		logger.Error("renewal failed", "member_id", memberID, "error", err)
	}
}
```

## ❌ Bad

```go
member, err := store.Member(memberID)
if err != nil {
	logger.Error("lookup failed", "error", err)
	return err
}
```

…and the same again in the function that called it, and again in the one above that.

## Why

**Log and return means logging the same failure over and over.** Each layer logs it, then passes it
up to a layer that logs it again. One missing member becomes three error lines. Multiply that by a
real job and the logs are full of repeats: alerts fire three times, and it looks like three things
went wrong.

**The lower lines say less.** `lookup failed: member not found` doesn't say which job, or what it was
trying to do. By the time the error reaches the top, Part 2's context has built up the whole story
in **one** message. That's the line worth logging.

**The top knows what to do; the bottom doesn't.** `store.Member` can't know whether a missing member
should stop the job, be skipped, or be retried. The job can. So the decision (and the log) belongs
there.

### Where's "the top"?

| Kind of code | The top, where errors are handled |
| --- | --- |
| A job | The loop over items (log and carry on), and `main` (log and exit) |
| An HTTP API | The handler, which turns the error into a status code (Part 3) and logs it |
| A Kafka consumer | Where each message is handled: log, then retry or dead-letter it |

Everything below that returns.

### Testing what's logged

`example_test.go` has `setupLogger`, which writes the log into a buffer so a test can count the lines.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> In `RunCancellations`, one missing member is logged **three** times.
>
> 1. Write a test (using `setupLogger` and `logLines`) that cancels one real member and one missing
>    one, and checks there's exactly **one** log line. Watch it fail.
> 2. Fix it: only `RunCancellations` logs. `cancel` and `lookUp` return errors with context
>    (Part 2), so that one line still says which member and what went wrong.
> 3. Ask yourself: does `lookUp` still earn its place, now it's just `store.Member` with context?
>    (Our simplicity rule: a function that only wraps one call, and whose name just restates
>    it, should be inlined.)
>
> ```bash
> go test ./part-4-handle-once/ -v
> ```

---

<br>

**Next:** [Part 5 — Put it together](../part-5-put-it-together/)
