# Done checklist

## Read it (Part 1)

- [ ] PR has the original hop count, the story, and the four hidden rules

## Merge the pass-throughs (Part 2)

- [ ] The loop is in the function that owns the run, and the replay has its own loop
- [ ] No function just hands off to another doing the same job
- [ ] Every remaining helper has a name that says something the loop doesn't
- [ ] PR has the new hop count

## Build it once (Part 3)

- [ ] A `Job` type built by `NewJob`; methods use its fields, nothing is passed down
- [ ] Receiver is `job`, not `j`
- [ ] Tests build the job with `NewJob`, and check exactly what they checked before

## Say what you mean (Part 4)

- [ ] No `-1`: committed offset comes back with `found`
- [ ] No `nil` mode switch: `hasOffsetRange()`
- [ ] Names say what happens: no `replayAll`, no `Group`
- [ ] No work inside a `return`
- [ ] Logging through a `*slog.Logger` passed into `NewJob`
- [ ] Split into files by concern

## The bugs (Part 5)

- [ ] Replay bug: a test that failed before the fix, and passes after
- [ ] Bad-JSON message: a test, a decision, and the reason in the PR
- [ ] `REVIEW.md` answered

## Everything

- [ ] `go test ./...` and `go vet ./...` pass
- [ ] You can read `Run` top to bottom, out loud, without opening another file to find the main work
- [ ] PR opened from `task/06-code-that-reads-as-a-story/<your-name>`
