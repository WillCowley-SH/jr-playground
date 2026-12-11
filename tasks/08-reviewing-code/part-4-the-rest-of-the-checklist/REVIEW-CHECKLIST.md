# Review checklist

Keep this open when you review. Work top to bottom: the big things first.

## 1. Does it do the right thing?

- [ ] I've read the ticket. The code does what it asks, **all** of it, and nothing it doesn't
- [ ] Every rule in the ticket shows up in the code (and every number matches)
- [ ] Nothing that can fail is ignored: no `_` on an error, no error logged and then swallowed

## 2. Is it tested properly?

- [ ] There's a test for the main case, the failure cases, and the edges (just below, on, just above)
- [ ] Each test would **fail** if the thing it tests broke. (A test with no real assert checks nothing)
- [ ] Test names say what they check: `Test<Function>_Should<Result>_When<Scenario>`
- [ ] Arrange / Act / Assert

## 3. Does it read as a story?

- [ ] I can read the main function top to bottom without opening five others
- [ ] Every new function earns its place (task 08, Part 2): no one-line wrappers, no pass-throughs
- [ ] No interface, factory, option or generic that isn't needed **today** (Part 3)
- [ ] Nothing nested more than two deep; early returns

## 4. The details

- [ ] Names: no one-letter names or abbreviations, booleans read as questions, no `Get`
- [ ] No magic strings or numbers; no `-1` for "not found"
- [ ] Errors have context (`%w`), are checked with `errors.Is`/`As`, and are handled once
- [ ] Only what's needed is exported; no public `var`s
- [ ] Pointers only where there's a reason
- [ ] Comments say **why**, not what. `TODO`s have a Jira key. No commented-out code

## 5. Before you press the button

- [ ] Every comment is labelled: **blocking**, **suggestion**, **question** or **nit**
- [ ] The blocking ones are at the top
- [ ] I've run the tests, or said that I haven't
