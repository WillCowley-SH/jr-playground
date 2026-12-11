# 01 — Writing tests our way

Write Go tests the way we write them in our services. You'll learn the shape we use and
**why** we use it, and you'll find a real bug along the way.

|            |                                                     |
| ---------- | --------------------------------------------------- |
| **Level**  | 🟢 Foundation                                       |
| **Time**   | About 2 hours                                       |
| **Needs**  | Go 1.22+                                            |
| **AI**     | ❌ **None** for this task. Docs and Google are fine |

## Get started

```bash
cd tasks/01-writing-tests
go mod tidy        # downloads testify, first time only
go test ./...      # the worked example should pass
```

## The code

`claims/` is a small, made-up service that works out how much BrightCare pays a member for
a dental claim.

| File | What |
| --- | --- |
| `claims/covered.go` | `IsCovered`: is this treatment on the policy? |
| `claims/covered_test.go` | ✅ **The worked example.** Tests for `IsCovered`, written our way |
| `claims/payout.go` | `Payout`: how much do we pay? **Has no tests, and has a bug** |
| `claims/payout_test.go` | Empty. This is where you write your tests |

## How we write tests, and why

These come from our house rules in Soteria
([`soteria-tests`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-tests/SKILL.md)).
Read `covered_test.go` alongside this section: every rule is used there.

### 1. One table, many cases

```go
tests := []struct {
	name      string
	treatment string
	want      bool
}{ ... }

for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) { ... })
}
```

**Why:** adding a case is one more row, not one more function. You can see every input
side by side, so gaps jump out. `t.Run` gives each case its own pass or fail, so one bad
case doesn't hide the rest.

### 2. Case names say the behaviour

✅ `"does not cover a treatment that is not on the policy"`
❌ `"test2"`, `"crown"`, `"false case"`

**Why:** when a test fails in CI, its name is the first (often only) thing anyone reads.
A good name tells you **what broke** without opening the file. Bonus: the list of names
reads as a spec of what the function does.

### 3. `// Arrange`, `// Act`, `// Assert`

```go
// Arrange
policy := Policy{...}

// Act
got := IsCovered(policy, tt.treatment)

// Assert
assert.Equal(t, tt.want, got)
```

**Why:** anyone can see at a glance what's set up, what's being tested and what's checked.
It also keeps you honest: if you've got two `// Act` steps, you're testing two things.

- In a table test, the table is the arrange step, so `// Arrange` goes above it.
- Nothing to set up? Leave out `// Arrange`.
- Act and check on one line? Use `// Act and assert`.

### 4. Check errors by **what** they are, not what they say

✅ `assert.ErrorIs(t, err, ErrNotCovered)`
❌ `assert.Equal(t, "treatment is not covered by this policy", err.Error())`

**Why:** someone will reword that message one day. With `ErrorIs`, your test still passes
because the error is still the same error. Matching the text means tests break for no reason.

### 5. `require` vs `assert`

- `require` **stops the test** if it fails. Use it when the rest of the test can't go on
  without it, e.g. `require.NoError(t, err)` before you use the result.
- `assert` **records the failure and carries on**. Use it for the checks themselves.

**Why:** if setup fails and you used `assert`, the test carries on with bad data and you get
a pile of confusing failures (or a nil-pointer panic). `require` gives you one clear failure.

### 6. One behaviour per test

If you need several unrelated asserts, split it into separate tests or cases.

**Why:** when it fails, you know exactly what broke.

### 7. Test the edges, not just the middle

Bugs live on boundaries. For every rule, ask: what happens **just below, exactly on, and
just above** the line?

**Why:** `10000 - 2500` is easy to get right. `2500 - 2500` and `2000 - 2500` are where
`<` vs `<=` mistakes hide.

## Your task

### Part 1 — Test `Payout`

Read the doc comment on `Payout` in `claims/payout.go`. It lists six rules. Write
`TestPayout` in `claims/payout_test.go` so that **every rule has at least one case**,
plus the boundaries.

Some cases to get you going (you'll need more):

- pays the claim minus the excess
- returns `ErrNotCovered` when the treatment isn't on the policy
- pays nothing when the claim is exactly the excess

Hints:

- Errors and payouts in one table can get messy. Two tables (`TestPayout` for amounts,
  `TestPayout_Errors` for errors) is fine.
- Repeating the same `Policy{...}` in every row? Make one `policy` in the arrange step and
  change only what each case needs.

### Part 2 — Find and fix the bug

One of your tests should fail. That's the bug. Before you change any code:

1. Write down, in one sentence, what `Payout` does wrong and what it should do.
2. **Then** make the smallest fix in `payout.go`.
3. Run the tests again and keep the failing case. It now protects against the bug coming back.

**Why this order?** A test that has never failed might not be testing anything. Seeing it go
red then green proves it catches the bug.

### Part 3 — Review an AI-written test

Do [`REVIEW.md`](REVIEW.md). No AI, just you reading code.

### Stretch (optional)

- `go test -cover ./...`: what's your coverage? Is 100% the same as "well tested"? Write two
  sentences on why or why not.
- Add a case that would catch someone changing `<=` to `<` in the limit check.

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR from `task/01-writing-tests/<your-name>`.

## Further reading

- [Go wiki — Table-driven tests](https://go.dev/wiki/TableDrivenTests)
- [testify — `assert` and `require`](https://pkg.go.dev/github.com/stretchr/testify)
- [Go blog — Working with errors (`errors.Is`)](https://go.dev/blog/go1.13-errors)

> The company, services and data in this task are fictional.
