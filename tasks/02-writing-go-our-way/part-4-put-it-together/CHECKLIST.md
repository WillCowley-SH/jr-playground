# Done checklist

## Names (Part 1)

- [ ] No one-letter names anywhere (except `t *testing.T`)
- [ ] No abbreviations: `RenewalDate`, not `RD`
- [ ] Booleans read as a question: `HasOptedOut…`, `isInWindow`
- [ ] No `Get` prefixes
- [ ] Every function name says what it does or what you get back

## Magic values (Part 2)

- [ ] Plan status is a type with constants, and no status string appears anywhere else
- [ ] Every business number has a name (and, ideally, a comment saying where it comes from)
- [ ] Nothing returns `-1` for "not found": it returns a `bool` instead

## Shape (Part 3)

- [ ] Odd cases return early, at the top
- [ ] No `else` after a `return`
- [ ] Nothing nested more than two levels deep
- [ ] Conditions that aren't obvious have a name

## The bug

- [ ] A test that failed before the fix, and passes after
- [ ] One sentence in the PR on what was wrong and why it was hard to see

## Everything

- [ ] All exercises from Parts 1–3 done
- [ ] `go test ./...` and `go vet ./...` pass
- [ ] `REVIEW.md` answered
- [ ] PR opened from `task/02-writing-go-our-way/<your-name>`
