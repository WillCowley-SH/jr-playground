# Done checklist

## Copies (Part 1)

- [ ] `ApplyLoyaltyDiscount` fixed, with a test that failed first
- [ ] PR says whether you returned a value or used a pointer, and why

## When to use a pointer (Part 2)

- [ ] `ManualLimitPence` is a `*int`, and the zero-limit test still passes
- [ ] PR explains why `HasBeenMemberSince` takes values

## Pointer receivers (Part 3)

- [ ] `AddLine` fixed, with a test that failed first
- [ ] Every method on `Invoice` uses the same kind of receiver

## Gotchas (Part 4)

- [ ] A failing-then-passing test for each of the three bugs
- [ ] No loop changes a `range` copy
- [ ] Nothing hands out a slice or map it owns without copying it
- [ ] Every optional pointer is checked for `nil` before it's used

## Put it together (Part 5)

- [ ] Double-payment bug: a test that failed before the fix, and passes after
- [ ] Every remaining pointer has a reason from Part 2's table
- [ ] `Run`'s receivers are consistent, and callers can't change its payments or total
- [ ] `REVIEW.md` answered

## Everything

- [ ] `go test ./...` and `go vet ./...` pass
- [ ] PR opened from `task/04-pointers-and-values/<your-name>`
