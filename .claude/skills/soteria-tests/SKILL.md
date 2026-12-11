---
name: soteria-tests
description: How Soteria Go tests should be written. Use when writing or reviewing any *_test.go file in Soteria.
---

# Writing tests in Soteria

These are Soteria's house rules for tests. They apply to new and changed tests; existing tests are fixed when someone is next working in them.

## Structure

- Prefer the simplest shape that fits: a plain test for one case, written-out `t.Run` subtests for a few related cases, and a table only for many cases that differ just in their input and expected result. Each case runs in its own test or `t.Run`. Above all, a table must be easy to read and follow: no setup functions in rows, and treat an `if` in the loop as a smell to use carefully, not a ban.
- Each case should have a `name` that reads as the behaviour it checks, such as `"returns not found when the claim does not exist"`.
- Prefer naming a test so it reads as a sentence: `Test<Function>_Should<Result>_When<Scenario>`, such as `TestIsCovered_ShouldReturnFalse_WhenPolicyIsEmpty`, or `Test<Type>_<Method>_Should<Result>_When<Scenario>` for a method. A table or a group of subtests can use plain `Test<Function>`, with each case named inside it.
- New tests should use plain `testing` with testify rather than `suite.Suite`.
- A test should live in the `_test.go` file that matches the file it covers (`offsets.go` → `offsets_test.go`). Helpers shared across files stay in the package's main test file.
- Every test, and every `t.Run` body, marks its steps with `// Arrange`, `// Act` and `// Assert` comments, so a reader can see at a glance what is set up, what is being tested and what is checked. A test with nothing to set up leaves out `// Arrange`; when the act and the check are one line, use `// Act and assert`. In a table-driven test, the table is the arrange step, so `// Arrange` goes above it and `// Act` and `// Assert` go inside the `t.Run`:

```go
func TestCheckRange(t *testing.T) {
	// Arrange
	tests := []struct{ ... }{ ... }

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := checkRange(Range{Start: tt.start, End: tt.end}, 1, 9)

			// Assert
			require.Error(t, err)
		})
	}
}
```

## Assertions

- Use `require` for anything the rest of the test depends on (errors from setup, non-nil results). Use `assert` for the checks themselves.
- Compare whole structs with `assert.Equal` rather than field by field, when the struct is the result being tested.
- Check errors with `require.ErrorIs` or `assert.ErrorIs` against a sentinel, rather than matching error strings.

## Keep tests small and readable

- Setup that is repeated in more than two tests should move to a helper or builder named `setup<Thing>` (for example `setupClaim(t, changes...)`), and the helper should call `t.Helper()`.
- A test should check one behaviour. A test that needs several unrelated asserts should be split.
- Tests should avoid `time.Sleep`; use a fake clock, a channel or `require.Eventually`.

## Coverage

What matters in review is whether the work is well tested, not which functions the tests call. Look at the behaviour the change adds or alters, and ask whether a test would fail if it broke: the main path, the failure paths, and the edge cases the code goes out of its way to handle.

Testing unexported functions directly is fine, and is often the clearest way to pin down a rule. The exported functions should have good tests too. Raise it only when the tests cover the internal pieces but nothing checks the behaviour they add up to, or the other way round when an important internal rule is only covered indirectly and a failure would be hard to trace.

## What to raise in review

Always raise a new or changed test that is missing its `// Arrange`, `// Act` and `// Assert` comments (see above). This is mandatory, never skip it as borderline, and put it before other findings so the comment limit never squeezes it out. Raise it once per file, listing the tests, rather than once per test.

Also raise a finding when the change leaves behaviour that matters untested, or when new test code breaks one of the rules above. Keep the comment to one sentence on what to change. Leave existing, unchanged tests alone; tests that were only moved to another file or renamed count as unchanged.
