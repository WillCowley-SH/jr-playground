# Done checklist — Part 6

Tick every box before you ask for review.

## Your tests

- [ ] `go test ./...` passes (once you've fixed the bug you found)
- [ ] `go vet ./...` is clean
- [ ] Tests are in `payout_test.go`, next to `payout.go`
- [ ] Test functions are named `TestPayout_Should<Result>_When<Scenario>` (or just `TestPayout` for a table or group of subtests)
- [ ] Each test uses the simplest shape that fits (single test, written-out subtests or a table), and every case has its own `t.Run` or test function
- [ ] Every case name reads as a sentence about behaviour ("pays nothing when…", not "test2")
- [ ] Every test and every `t.Run` has `// Arrange`, `// Act`, `// Assert` comments
- [ ] Errors are checked with `ErrorIs` against `ErrInvalidAmount`, `ErrNotCovered` or `ErrLimitReached`, never by matching the message
- [ ] `require` for things the rest of the test needs, `assert` for the actual checks
- [ ] Every rule in the `Payout` doc comment has at least one case
- [ ] There are cases **on the boundary**: exactly the excess, exactly the limit

## The bug

- [ ] You found it with a failing test **before** you changed `payout.go`
- [ ] The fix is the smallest change that makes that test pass
- [ ] The failing test is still there after the fix, so the bug can't come back

## Review

- [ ] `REVIEW.md` answered: at least six problems, each with why it matters
- [ ] Exercises from Parts 1–5 done
- [ ] PR opened from `task/01-writing-tests/<your-name>`
