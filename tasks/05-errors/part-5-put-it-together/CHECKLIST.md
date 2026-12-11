# Done checklist

## Never ignore (Part 1)

- [ ] `ParseSchedule` returns an error for each bad setting, saying which one and what it was
- [ ] No `_` swallowing an error anywhere in your code

## Add context (Part 2)

- [ ] Every returned error says what was being done, and for which member or claim
- [ ] `%w` everywhere you wrap, so `errors.Is` still works
- [ ] Messages are lower case, no full stop, no "failed to"

## Check what it is (Part 3)

- [ ] `MessageFor` and `StatusFor` use `errors.Is` / `errors.As`, never the message text
- [ ] Tests pass **wrapped** errors to prove it

## Handle once (Part 4)

- [ ] Each failure is logged exactly once, at the top
- [ ] A test counts the log lines

## Put it together (Part 5)

- [ ] Swallowed-save bug: a test that failed before the fix, and passes after
- [ ] A test for each other thing you fixed (e.g. `"12.50"`, `"abc"`)
- [ ] `REVIEW.md` answered, including the two "paid twice / can't find it" problems

## Everything

- [ ] `go test ./...` and `go vet ./...` pass
- [ ] PR opened from `task/05-errors/<your-name>`
