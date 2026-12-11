# Part 4 — Say what you mean

The flow reads well now. The last step is the details that still make the reader stop and think:
hidden values, misleading names, and work tucked away where you don't expect it.

## ✅ Good

```go
committedOffset, hasCommitted := job.queue.Committed(job.consumerGroup)
```

No `-1`, and no wrapper function either: the queue already answers with `found`, so use it directly.

```go
// hasOffsetRange is whether the job was given a fixed range of offsets to
// replay. A replay saves no progress and re-adds no failures.
func (job *Job) hasOffsetRange() bool {
	return job.offsets != nil
}
```

```go
committedOffsetExpired := hasCommitted && committedOffset < oldestOffset
if committedOffsetExpired {
	...
}
```

```go
saveErr := job.saveProgress(latestOffset + 1)

return errors.Join(readErr, saveErr)
```

## ❌ Bad

```go
func getCommitted(queue *Queue, cfg Config) int {
	...
		return -1
}

if publish == nil {

func replayAll(cfg Config, queue *Queue, send SendFunc) error

Group string

return errors.Join(err, commit(queue, cfg, latest+1))
```

## Why

**"Not found" is a `bool`, not `-1`.** Every caller of `getCommitted` has to know that `-1` means
"nothing saved" and remember to check `>= 0`. With `(offset, found)` Go makes them deal with it, and
the name says what it means. (Task 02, Part 2.) And `getCommitted` only wrapped one call to
`queue.Committed` to turn its answer **into** `-1`. Delete it and call the queue directly.

**A mode is a named check, not a `nil` argument.** `if publish == nil` means "we're replaying", but
you'd only know that by reading the caller. `job.hasOffsetRange()` says it out loud.

**Names say what actually happens.** `replayAll` doesn't replay everything: it carries on from where
the last run stopped. Call it `processSinceLastRun`. And name the replay `replayOffsetRange`, so
the two clearly differ.

**Use the domain's words in full.** `Group` is a **consumer group**: `ConsumerGroup`. One name, the
one everyone uses, everywhere.

**Name a condition that joins several checks.** `committedOffsetExpired` reads in a glance;
`committed >= 0 && committed < oldest` needs working out.

**Do the work, then return.** `return errors.Join(err, commit(...))` saves progress inside a `return`.
Readers skim `return` lines. Put the save on its own line. (Task 02, Part 3.)

**Split a long file by concern.** Once it reads well, `retry.go` may still be long. Split it into
files in the same package: `job.go` (the type, `NewJob`, `Run`, the loops), `offsets.go` (working out
where to start, saving progress, checking ranges), `claim.go` (decoding and re-queuing).

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `retryjob/`.

> 1. Replace the `-1` with `(offset, found)`, and delete any function that only wraps one call.
> 2. Replace the `nil` mode switch with `job.hasOffsetRange()`. (If Part 2 already removed it, check
>    nothing else decides the mode by a `nil`.)
> 3. Rename `replayAll`, `replayRange` and `Group` (and anything else) to say what they really mean.
> 4. Name the expired-offset condition.
> 5. Take the work out of every `return` line.
> 6. Swap `log.Printf` for a `*slog.Logger` passed into `NewJob`, so it's structured and tests can
>    check it. (Task 05, Part 4 shows how.)
> 7. Split the file by concern.
>
> ```bash
> go test ./retryjob/ -v
> ```
>
> Then read `Run` and follow it down, out loud, top to bottom. Compare it with your story from Part 1.

---

<br>

**Next:** [Part 5 — The bug it was hiding](../part-5-the-bug-it-was-hiding/)
