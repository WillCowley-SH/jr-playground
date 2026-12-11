# Part 3 — Build it once

When the same things (config, queue, a send function) are passed down through every function, build
a type once that holds them, and make those functions its methods.

## ✅ Good

```go
// Job retries claims on the retry queue. NewJob builds it once with everything
// it needs, and its methods use those fields, so nothing is passed down from
// one step to the next.
type Job struct {
	consumerGroup string
	offsets       *Range
	queue         *Queue
	send          SendFunc
}

// NewJob builds a job. offsets is the range to replay, or nil for a normal run.
func NewJob(cfg Config, queue *Queue, send SendFunc) *Job {
	return &Job{consumerGroup: cfg.ConsumerGroup, offsets: cfg.Range, queue: queue, send: send}
}

// Run ...
func (job *Job) Run() error {
	if job.hasOffsetRange() {
		return job.replayOffsetRange()
	}

	return job.processSinceLastRun()
}
```

```go
func (job *Job) requeue(claim Claim) error {
	...
	return job.queue.Append(body)
}
```

## ❌ Bad

```go
func replayAll(cfg Config, queue *Queue, send SendFunc) error
func processMessages(queue *Queue, offsets Range, send SendFunc, publish publishFunc) (int, error)
func getCommitted(queue *Queue, cfg Config) int
func commit(queue *Queue, cfg Config, offset int) error
```

`queue` goes into nearly every function. `cfg` goes into three, each of which uses one field.

## Why

**Passing the same things everywhere is noise.** Every signature repeats `cfg Config, queue *Queue,
send SendFunc`, and every call passes them on. The reader has to check each time: is this the same
queue? Did anything change it on the way?

**A type says "these belong together".** `Job` holds what the job needs. `NewJob` is the one place
it's built. The methods just use `job.queue`, `job.send`. Signatures shrink to what's actually
different about each call.

**The receiver is a full word.** `func (job *Job)`, not `(j *Job)`, same as every other name.

**This is dependency injection, in its simplest form.** `NewJob` is given its queue and send
function rather than creating them. That's why the tests can pass in a fake insurer. Task 07 goes
deeper on this.

### Ordering the file

Put the type and `NewJob` first, then `Run`, then the methods in the order `Run` uses them. A reader
then meets each method just after its caller, and reads the file top to bottom.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `retryjob/retry.go` and `retryjob/retry_test.go`.

> 1. Add a `Job` type and a `NewJob` that takes the config, queue and send function.
> 2. Turn the functions that take `cfg`, `queue` or `send` into methods on `*Job` that use its fields.
> 3. Replace `Run(cfg, queue, send)` with `NewJob(...).Run()`.
> 4. Update `retry_test.go` to build the job with `NewJob`. **Change how the tests build the job, not
>    what they check.**
> 5. Order the file: type, `NewJob`, `Run`, then methods in the order they're used.
>
> ```bash
> go test ./retryjob/ -v
> ```

---

<br>

**Next:** [Part 4 — Say what you mean](../part-4-say-what-you-mean/)
