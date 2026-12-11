---
name: soteria-simplicity
description: Keeping Soteria Go code simple - code that reads as a story, naming, passing dependencies, and avoiding over-engineering. Use when writing or reviewing Go code in Soteria.
---

# Keep it simple in Soteria

Soteria favours plain, direct code that a new joiner can follow. Prefer the simplest thing that works today over a design for a future that may not come.

## The main question: does it read as a story?

Open the function that does the main work and read it top to bottom. A reader should be able to follow what happens without jumping into other functions to find the important part. When they have to hop through several small methods that hand off to each other, the code has been split up too far, even if every piece looks tidy on its own.

Signs of this:

- A function that just hands off to another one doing the same job under a different name (`processEvent` calling `reprocessDeadLetter`, `Process` calling `reprocessEvent` and only logging what comes back). Merge them.
- Count the hops from the entry point to the code that does the real work. In the DLQ job it was nine (`Run`, `processSinceLastRun`, `processEvents`, `processEvent`, `decodeAndProcess`, an injected func, `Process`, `reprocessEvent`, then the CoverGo call); after merging the pass-through layers it is five, and each one does something. When most hops only pass the call along, say so.
- The core loop or decision lives in a helper, and the function named after the job only calls it and handles what comes back. Bring the loop back into the function that owns the job.
- A helper shared by two callers that has to bend for both, such as returning a value one of them throws away. A short loop written out in both places reads better than that.
- A return line that also does real work (`return errors.Join(readErr, job.commitOffset(ctx, latestOffset))`). Do the work on its own line, then return.

Extract a step when it has a clear job and a name that says something the code doesn't: a business rule (`hasPreAuth`), or a fiddly calculation the main function only needs the answer to (`offsetsSinceLastRun`).

Worked example: in the insurance DLQ job, `processSinceLastRun` used to work out offsets inline and then hand reading to `processEvents`, which the replay mode shared. It now works out offsets with one named step, reads and reprocesses each event in its own loop, and saves progress, all visible in one function. The replay mode has its own short copy of the loop. That duplication is fine, because the two loops do different things when an event fails.

## Shape

These are guides, not limits. Use them to spot code that is hard to follow, not to count lines.

- A function that no longer fits on one screen (about 40 lines) is worth a second look; past about 60, it usually wants a named step pulled out.
- Deep nesting is hard to follow. Use early returns, and in a loop looking for one item skip the others with `continue`.
- A function that takes lots of parameters probably wants a struct, or to be a method on a type that already holds them (see below).
- A condition that joins several checks reads better as a named boolean (`committedOffsetExpired := hasCommitted && committedOffset < oldestOffset`).
- "Not found" or "none" should come back as a separate boolean (`offset, found, err`), not a magic value such as `-1` that every caller has to know about.

## Passing dependencies

- When the same clients, config or callbacks are passed down through several functions, build a type once with a constructor (`NewJob`) that holds them as fields, and make those functions methods on it.
- A mode should be a named check on the type (`job.hasOffsetRange()`), not a `nil` argument the callee has to interpret.

## Naming

- No one-letter names, for variables, parameters or receivers: `policy`, not `p`; `claim`, not `c`; `testCase`, not `tt`. A short name saves the writer a few keystrokes once and costs every reader a moment every time. The only exception is `t *testing.T`.
- A name should say what the code actually does. A normal run that carries on from the saved offset is `processSinceLastRun`, not `replayAll`.
- The same word shouldn't mean several things. If "process" names the read loop, the per-message handler and the injected callback, rename until each has its own word (`reprocess` for the callback).
- Spell out domain terms as the domain uses them: `ConsumerGroup`, not `Group`; `deadLetter`, not `eventBody`.
- Don't prefix getters with `Get`. Booleans should read as a question (`hasOffsetRange`), not a command (`useRange`).

## Files

- A file reads top to bottom: types first, then exported functions, then unexported helpers in the order they're first used.
- A long file doing several jobs should be split by concern into files in the same package (`dlq.go`, `event.go`, `offsets.go`).

## Over-engineering

- An interface should only be added where there are two implementations, or a test needs to fake an external dependency (CoverGo, Orpheus, Kafka, the database, email).
- A new layer (factory, builder, manager, wrapper) should remove duplication that exists now, not duplication that might appear later. The same goes for generics, options and config.
- Prefer a little repeated code over an abstraction that ties unrelated callers together.

## What to raise in review

Raise what genuinely makes the code harder to follow, most important first: a flow that doesn't read as a story, a misleading name, a hidden magic value, needless layers. Point at the place, say what feels off, and suggest one simpler shape. Skip anything borderline or a matter of taste; a function a few lines over a guide, or a log line next to the main work, isn't worth a comment.

Leave existing, unchanged code alone; code that was only moved to another file or renamed counts as unchanged.
