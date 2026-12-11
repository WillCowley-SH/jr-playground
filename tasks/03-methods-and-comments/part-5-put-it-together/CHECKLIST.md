# Done checklist

## Public or private (Part 1)

- [ ] Only what another package needs is exported
- [ ] No public `var`s that callers could change

## Methods (Part 2)

- [ ] Things about one type are methods on it; things across many stay functions
- [ ] Receivers are full words, the same on every method of a type
- [ ] No `Get` prefixes, and no getters for public fields
- [ ] No type name repeated in a method name

## Doc comments (Part 3)

- [ ] Everything exported has a `//` doc comment starting with its name
- [ ] Functions with three or more parameters have `Parameters:` and `Returns`
- [ ] Each comment says something the signature doesn't

## Comments in code (Part 4)

- [ ] No comments that repeat the code
- [ ] No commented-out code
- [ ] Business rules say where they come from
- [ ] Every `TODO` has a Jira key

## The bug

- [ ] A test that failed before the fix, and passes after
- [ ] One person's promo can't affect anyone else's quote
- [ ] PR says which rule would have stopped it

## Everything

- [ ] All exercises from Parts 1–4 done, and `CHECK_DOCS=1` passes for Part 3
- [ ] `go test ./...` and `go vet ./...` pass
- [ ] `REVIEW.md` answered
- [ ] PR opened from `task/03-methods-and-comments/<your-name>`
