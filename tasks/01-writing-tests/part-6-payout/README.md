# Part 6 — Put it together

No worked example this time. Use everything from Parts 1–5 to test a real function, find the
bug it's hiding, and review someone else's test.

## The code

`payout.go` works out how much BrightCare pays for a claim. Read its doc comment: it lists
**six rules**. It has no tests, and it has **one bug**.

`covered.go` has `IsCovered`, a simpler version of `CoverFor` from Part 1, which `Payout` uses.

# ✏️ YOUR TURN — A: Test `Payout`

Write tests in `payout_test.go` so that **every one of the six rules has at least one test**.

Things to think about:

- **Which shape?** (Parts 1–3) Some rules need one test, some need a few cases.
- **Setup.** A `Policy` has four fields, and every test needs one. (Part 4)
- **Errors.** Three of the rules return an error. (Part 5)
- **Edges.** For every rule, what happens just below, exactly on, and just above the line?
  `10000 - 2500` is easy to get right. `2500 - 2500` and `2000 - 2500` are where bugs hide.

```bash
go test ./part-6-payout/ -v
```

# ✏️ YOUR TURN — B: Find and fix the bug

One of your tests should fail. That's the bug. Before you change any code:

1. Write down, in one sentence, what `Payout` does wrong and what it should do.
2. **Then** make the smallest fix in `payout.go`.
3. Run the tests again and **keep** the test that failed. It now stops the bug coming back.

**Why this order?** A test that has never failed might not be testing anything. Seeing it go red
and then green proves it catches the bug.

# ✏️ YOUR TURN — C: Review an AI-written test

Do [`REVIEW.md`](REVIEW.md). No AI, just you reading code.

## Stretch (optional)

- `go test -cover ./part-6-payout/`: what's your coverage? Is 100% the same as "well tested"?
  Write two sentences on why or why not.
- Add a test that would fail if someone changed `remaining <= 0` to `remaining < 0`.

## Done?

Go through [`CHECKLIST.md`](CHECKLIST.md), then open a PR.
