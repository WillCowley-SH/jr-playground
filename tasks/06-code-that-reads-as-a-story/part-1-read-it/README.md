# Part 1 — Read it first

Before changing anything, find out how hard the code is to follow. Then you'll know what you're
fixing, and you'll be able to tell when it's better.

## The code

Everything in this task happens in [`retryjob/`](../retryjob/):

- `queue.go`: a stand-in for a real message queue. **Don't change it.**
- `retry.go`: the job. It works, it has tests, and it's hard to follow. You'll fix that over
  Parts 2–4.
- `retry_test.go`: tests that check what the job **does**. They're your safety net.

What the job is for: claims sometimes fail to reach the insurer. Each one that fails is put on a
retry queue. This job reads that queue and sends each claim again. If it fails again, it goes back
on the end of the queue. The job saves how far it got, so the next run carries on from there. There's
also a "replay" mode for sending a fixed range of offsets again by hand.

## ✅ Good: code that reads as a story

Open the function that does the main work and read it top to bottom. You should be able to follow
what happens without jumping into other functions to find the important part:

```go
func (job *Job) processSinceLastRun() error {
	offsets, hasNew := job.offsetsSinceLastRun()
	if !hasNew {
		return nil
	}

	for offset := offsets.Start; offset <= offsets.End; offset++ {
		message, err := job.queue.Read(offset)
		if err != nil {
			...
		}

		claim, err := decodeClaim(message)
		...
		if err := job.send(claim); err != nil {
			job.requeue(claim)
		}
	}

	return job.saveProgress(...)
}
```

Work out where to start, loop, send, deal with failures, save. One screen, one story.

## ❌ Bad: a chain of hand-offs

```
Run
 └─ replayAll
     └─ processMessages
         └─ processMessage
             └─ decodeAndSend
                 └─ send          ← the actual work
```

Each function looks tidy on its own. But to answer "what happens to a claim?" you have to open five
of them, and keep all five in your head at once.

## Why

**Hops cost attention.** Every jump to another function is a place a reader can lose the thread.
When most hops only **pass the call along**, they're costing attention and giving nothing back.

**The important part ends up at the bottom.** In `retry.go`, the loop is in `processMessages`, the
failure handling is in `processMessage`, and the send is in `decodeAndSend`. The function named after
the job, `replayAll`, mostly just calls the next one.

**Small isn't the same as simple.** It's tempting to think lots of short functions is good. It is,
when each one does a clear job with a name that says something. It isn't when they're slices of one
job, cut up so that none of them makes sense alone.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in your PR description. Don't change any code yet.

> Read `retry.go` and answer these in your PR:
>
> 1. **Count the hops.** Starting at `Run`, list every function call down to `send` for a normal run.
>    Next to each, write **does work** or **passes it on**.
> 2. **Tell the story.** In five or six plain sentences, describe what a normal run does, in order.
>    How many times did you have to jump between functions to write it?
> 3. **Spot the hidden rules.** Find:
>    - a magic number that means "nothing saved yet"
>    - a `nil` that switches the job into a different mode
>    - a name that doesn't match what its function does
>    - a `return` line that also does work
> 4. Run the tests, so you know they pass before you start:
>
> ```bash
> go test ./retryjob/ -v
> ```

---

<br>

**Next:** [Part 2 — Merge the pass-throughs](../part-2-merge-pass-throughs/)
