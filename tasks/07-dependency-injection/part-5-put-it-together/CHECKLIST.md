# Done checklist

## Spot the dependencies (Part 1)

- [ ] `SendOverdueReminders` takes its dependencies; PR lists all five

## Interfaces at the edge (Part 2)

- [ ] Interfaces only for things outside our code, each small, with an `Implemented by:` link and a `var _` check
- [ ] `OverdueChecker` gone; PR says why

## Fakes (Part 3)

- [ ] A test for every promise in `SendRenewalNotices`' doc comment, using hand-written fakes
- [ ] The "carry on" bug: a test that failed first, then the fix

## Build once (Part 4)

- [ ] `SendWelcome` and `SendCardExpiring` are methods on `Service`
- [ ] No globals, no `init()`, no settings read outside `main`
- [ ] A test for `SendWelcome`

## Put it together (Part 5)

- [ ] `WarnLapsingMembers` takes nothing from globals or the clock; built once with `NewX`
- [ ] `cmd/lapse/main.go` reads settings, fails fast, builds the real things
- [ ] Tests for every promise, with fakes; the wrong-people bug found with a failing test, then fixed
- [ ] `REVIEW.md` answered

## Everything

- [ ] `go test ./...` and `go vet ./...` pass
- [ ] PR opened from `task/07-dependency-injection/<your-name>`
