# Done checklist

## How to review (Part 1)

- [ ] PR #318 reviewed: every comment labelled, says what and why, and a decision (approve / changes / comment)

## Should this be its own function? (Part 2)

- [ ] Table of all seven functions: keep or fold in, and which question decided it
- [ ] Folded in, tests still green, `ApproveReferral` reads top to bottom
- [ ] The other non-function thing spotted

## Abstractions (Part 3)

- [ ] Every abstraction in PR #331 listed with a verdict and a review comment
- [ ] The short version written out

## The rest (Part 4)

- [ ] PR #342 reviewed with the checklist, in order, blocking first
- [ ] For each test: would it fail if the code broke?

## Put it together (Part 5)

- [ ] PR #356: ticket rules checked one by one
- [ ] The £0 refund bug found, traced step by step, with why the tests and the shape hid it
- [ ] A rewrite, with the tests you'd want

## Everything

- [ ] `go test ./...` passes
- [ ] PR opened from `task/08-reviewing-code/<your-name>`
