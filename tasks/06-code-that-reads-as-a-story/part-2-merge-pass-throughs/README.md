# Part 2 — Merge the pass-throughs

Bring the main loop back into the function that owns the job, so the story is in one place.

## ✅ Good

The loop, the send and the failure handling are all visible in the function that does the run:

```go
func replayAll(cfg Config, queue *Queue, send SendFunc) error {
	...
	latest := start - 1

	for offset := start; offset <= newest; offset++ {
		message, err := queue.Read(offset)
		if err != nil {
			...
		}

		claim, err := decodeClaim(message)
		if err != nil {
			...
		}

		if err := send(claim); err != nil {
			if err := requeue(queue, claim); err != nil {
				...
			}
		}

		latest = offset
	}
	...
}
```

What's left as separate functions earns its place: `decodeClaim` and `requeue` each do one clear
job with a name that says what, and the main function only needs their answer.

## ❌ Bad

```go
func processMessage(msg Message, send SendFunc, publish publishFunc) error {
	claim, err := decodeAndSend(msg, send)
	...
}

func decodeAndSend(msg Message, send SendFunc) (Claim, error) {
	...
	return claim, send(claim)
}
```

`decodeAndSend` has "and" in its name: it's two jobs. And it hides the most important line, the
send, inside a `return`.

## Why

**Merge a function that just hands off.** If a function's only job is to call the next one and
pass back what it gets, it's a hop for nothing. Fold it into its caller.

**Keep the loop with its owner.** The function named after the job should **contain** the job.
When the core loop lives in a helper, the function that should tell the story only says "go and
look over there".

**Extract a step when it has a clear job and a name that says something.** `decodeClaim` turns bytes
into a claim, a fiddly detail the loop only needs the answer to. `requeue` builds and appends the
retry. Both are fine as their own functions. `processMessage` and `decodeAndSend` aren't: they're
just pieces of the loop.

**A little duplication can be better than a shared helper.** The normal run and the replay will each
end up with their own short loop. That's fine, because they do **different** things when a claim
fails. One shared helper bending to suit both (remember the `publish == nil` check?) is harder to
read than two loops that each say what they do.

**Refactor in small steps.** Merge one function, run the tests. Merge the next, run the tests. If
they go red, you know exactly which change did it.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `retryjob/retry.go`.

> 1. Merge `processMessages`, `processMessage` and `decodeAndSend` into the functions that run the
>    job, so the loop is visible where the work happens.
> 2. Give the normal run and the replay a loop each. Don't share one with a `nil` switch.
> 3. Keep (or create) a helper only where its name says something the loop doesn't: decoding a
>    claim, and re-queuing one, are good candidates.
> 4. Run the tests after **every** step.
>
> ```bash
> go test ./retryjob/ -v
> ```
>
> In your PR, update your hop count from Part 1. How many are left, and does each one do something?

---

<br>

**Next:** [Part 3 — Build it once](../part-3-build-once/)
