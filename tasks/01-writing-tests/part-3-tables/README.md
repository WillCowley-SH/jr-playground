# Part 3 — Tables

Lots of cases that run the **same code** and differ only in their input and expected result.
Each row of the table is one case.

## The code

`excess.go` has one function:

```go
ExcessFor("plus")    // 2500, true  (£25 excess)
ExcessFor("premium") // 0, true     (no excess)
ExcessFor("gold")    // 0, false    (no such plan)
```

## ✅ Good

From `excess_test.go`:

```go
func TestExcessFor(t *testing.T) {
	// Arrange
	tests := []struct {
		name       string
		plan       string
		wantExcess int
		wantFound  bool
	}{
		{name: "essential has a £50 excess", plan: "essential", wantExcess: 5000, wantFound: true},
		{name: "plus has a £25 excess", plan: "plus", wantExcess: 2500, wantFound: true},
		{name: "premium has no excess", plan: "premium", wantExcess: 0, wantFound: true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Act
			excess, found := ExcessFor(testCase.plan)

			// Assert
			assert.Equal(t, testCase.wantExcess, excess)
			assert.Equal(t, testCase.wantFound, found)
		})
	}
}
```

Every plan is one line, so you can read down the list and spot what's missing.

## ❌ Bad

```go
func TestExcessFor(t *testing.T) {
	tests := []struct {
		name    string
		plan    string
		want    int
		setup   func()
		missing bool
	}{
		{"t1", "essential", 5000, nil, false},
		{"t2", "gold", 0, func() { excessByPlan["gold"] = 1000 }, false},
		{"t3", "nope", 0, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			got, found := ExcessFor(tt.plan)
			if tt.missing {
				assert.False(t, found)
			} else {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
```

## Why

The one rule for a table: **anyone can read it and follow it straight away.** Every problem below
breaks that.

**A `setup` field hides what each row is doing.** This is the worst one. You can't read the table
any more: you have to find the function and work out what it changes. Worse, `t2` changes a
package-level map and never puts it back, so other tests can pass or fail depending on what order
they run in. Never do this.

**Positional rows are unreadable.** What's the `0` in `{"t2", "gold", 0, ...}`? The excess? A count?
Name the fields: `{name: ..., plan: ..., wantExcess: ...}`.

**`t1`, `t2`, `t3` say nothing.** Same as Part 1: the name is what you read when it fails.

**The `if` hides a gap.** An `if` in the loop isn't wrong on its own. Here, though, it means
"missing" rows never check the excess and "found" rows never check `found`, and you'd only spot that
by reading the loop carefully. Treat an `if` as a smell: fine if the table is still easy to follow,
but if you need more than one or two, the cases probably want to be separate tests.

### The test for a good table

Read it as if you've never seen the code. Can you tell what every row checks, and what happens to
it, without scrolling or jumping to another function? If yes, it's a good table.

And don't reach for a table with two rows. Two written-out subtests are easier to read.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `excess_test.go`.

> Add two rows to the table in `excess_test.go`:
>
> 1. The kids plan has no excess.
> 2. A plan that doesn't exist (pick a name) returns `0` and `found` is `false`.
>
> ```bash
> go test ./part-3-tables/ -v
> ```

---

<br>

**Next:** [Part 4 — Setup helpers](../part-4-setup-helpers/)
