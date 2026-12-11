# Part 1 — A basic test

One test checks one behaviour, and reads top to bottom like a short story.

## The code

`cover.go` has one function:

```go
limit, covered := CoverFor(policy, "filling")
// covered: is "filling" on the policy?
// limit:   if it is, the most we pay for it in a year, in pence
```

It ignores letter case and spaces, and an empty treatment is never covered.

## First: how Go finds your tests

Go only runs a function as a test if **all three** of these are true:

| Rule | ✅ | ❌ |
| --- | --- | --- |
| It's in a file ending `_test.go` | `cover_test.go` | `cover_tests.go`, `cover.test.go` |
| Its name starts with `Test` and then a **capital letter** | `TestCoverFor_…` | `testCoverFor`, `TestcoverFor`, `CheckCoverFor` |
| It takes `t *testing.T` and returns nothing | `func TestCoverFor_…(t *testing.T)` | `func TestCoverFor_…()` |

**Why it matters:** `go test`, and the pipeline that runs on every PR, only pick up functions that
follow these rules. Get one wrong and Go **doesn't complain**. It just skips the test. The pipeline
goes green, and you think your code is tested when it isn't.

The rest of the name is **our convention**, not Go's:

```
Test  CoverFor  _ShouldReturnLimit     _WhenTreatmentIsOnPolicy
      function   what should happen     when this is the case
```

It reads as a sentence: *CoverFor should return the limit when the treatment is on the policy.*
Start with the function being tested, so related tests sit together and you can run just those:

```bash
go test ./part-1-basic-test/ -run CoverFor -v
```

**Try it:** rename `TestCoverFor_ShouldReturnLimit_WhenTreatmentIsTypedDifferently` so it starts with
a lower-case `test`, run the command above, and watch it disappear from the list with no error.
Then change it back.

## ✅ Good

From `cover_test.go`:

```go
func TestCoverFor_ShouldReturnLimit_WhenTreatmentIsOnPolicy(t *testing.T) {
	// Arrange
	policy := Policy{
		Plan: "plus",
		LimitsPence: map[string]int{
			"check-up": 6000,
			"filling":  15000,
			"x-ray":    8000,
		},
	}

	// Act
	limit, covered := CoverFor(policy, "filling")

	// Assert
	assert.True(t, covered)
	assert.Equal(t, 15000, limit)
}
```

## ❌ Bad

```go
func TestCoverFor2(t *testing.T) {
	p := Policy{Plan: "plus", LimitsPence: map[string]int{"check-up": 6000, "filling": 15000}}
	limit, ok := CoverFor(p, "filling")
	assert.True(t, ok)
	assert.Equal(t, 15000, limit)
	p.LimitsPence["crown"] = 40000
	limit, ok = CoverFor(p, " Crown")
	assert.True(t, ok)
	_, ok = CoverFor(p, "")
	assert.False(t, ok)
}
```

It passes. It's still a bad test.

## Why

**There's no Arrange / Act / Assert.** Look at the good test: in five seconds you know the
starting point, the one call being tested, and what should come back. In the bad one you have to
read every line to work out which are setup, which are calls and which are checks, because they're
all mixed together.

| Comment | Answers |
| --- | --- |
| `// Arrange` | What's the starting point? |
| `// Act` | What are we testing? (one line, ideally) |
| `// Assert` | What should have happened? |

They also keep you honest. If you need a second `// Act`, you're testing two behaviours, so split
the test. If `// Arrange` gets very long, that's a hint for Part 4.

**The name says nothing.** When `TestCoverFor2` goes red in CI, nobody knows what broke without
opening the file. A name like `TestCoverFor_ShouldReturnLimit_WhenTreatmentIsOnPolicy` explains the
failure for you. Always name tests `Test<Function>_Should<Result>_When<Scenario>`.

**It tests three behaviours.** Returning the limit, ignoring case and spaces, and rejecting empty
input are three different rules. If the first breaks, the rest of the test stops making sense, and
the name can't say what failed. Split them into three tests, and each one passes or fails on its own.

**It changes its setup halfway through.** By the second check, `p` isn't the policy you read at
the top. You have to replay the whole test in your head to know what's being checked.

**`p`, `ok`: names that make you guess.** It's a policy, so call it `policy`. A one-letter name saves
a few keystrokes once and costs every reader a moment, every time. We never use one-letter names,
in tests or in code. The only exception is `t *testing.T`, which every Go test uses.

**It stops checking half the answer.** The second call checks `ok` but never `limit`. When a
test does too much, it's easy to lose track like this.

### Several asserts are fine

The rule is **one behaviour per test**, not one assert. `CoverFor` gives back two things, so the
good test checks both:

```go
// Assert
assert.True(t, covered)
assert.Equal(t, 15000, limit)
```

That's one behaviour ("returns the limit for a covered treatment") checked properly. Checking only
`covered` would miss a bug where the limit is wrong.

Ask: *if this test fails, would its name still tell me what broke?* If yes, the asserts belong
together.

### Short forms

- Nothing to set up? Leave out `// Arrange`. `TestCoverFor_ShouldReturnNotCovered_WhenPolicyIsEmpty`
  does this.
- Act and check fit on one line? Use a single `// Act and assert` comment.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `cover_test.go`.

> Add `TestCoverFor_ShouldReturnNotCovered_WhenTreatmentIsNotOnPolicy` to the bottom of
> `cover_test.go`. A plus policy covers `check-up` (£60) and `filling` (£150). Check that `crown` is
> **not** covered, and that its limit comes back as zero.
>
> ```bash
> go test ./part-1-basic-test/ -v
> ```
>
> Done when it passes, it has all three comments, it checks **both** things `CoverFor` returns, and
> someone else could tell what it checks from the name alone.

---

<br>

**Next:** [Part 2 — Subtests](../part-2-subtests/)
