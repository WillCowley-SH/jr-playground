# Part 2 — Subtests

A few related cases for the same function, grouped under one test with `t.Run`. Each case still
reads like a Part 1 test.

## The code

`money.go` has one function:

```go
FormatPence(1250) // "£12.50"
FormatPence(-300) // "-£3.00" (a refund)
```

## ✅ Good

From `money_test.go`:

```go
func TestFormatPence(t *testing.T) {
	t.Run("shows pounds and pence", func(t *testing.T) {
		// Act
		got := FormatPence(1250)

		// Assert
		assert.Equal(t, "£12.50", got)
	})

	t.Run("pads pence under ten with a zero", func(t *testing.T) {
		// Act
		got := FormatPence(105)

		// Assert
		assert.Equal(t, "£1.05", got)
	})
	...
}
```

When one fails, the output says exactly which:

```
--- FAIL: TestFormatPence/pads_pence_under_ten_with_a_zero
```

## ❌ Bad

```go
func TestFormatPence(t *testing.T) {
	assert.Equal(t, "£12.50", FormatPence(1250))
	assert.Equal(t, "£1.05", FormatPence(105))
	assert.Equal(t, "£0.00", FormatPence(0))
	assert.Equal(t, "-£3.00", FormatPence(-300))
}
```

Shorter, and it checks the same values.

## Why

The problem isn't having four asserts. It's that they check **four different rules** (pounds and
pence, padding, zero, refunds) under one name.

**A failure doesn't tell you which behaviour broke.** You get `TestFormatPence` failed and
`expected "£1.05", actual "£1.5"`. Was that the padding rule? You have to work it out. With
subtests, the name of the case is the answer.

**You can't run one case on its own.** With subtests you can:

```bash
go test ./part-2-subtests/ -run 'TestFormatPence/pads' -v
```

That matters when you're fixing one case and don't want the noise of the rest.

**It hides what each value is for.** Why `105`? In the good version, the case name says: it's
testing the zero padding. The name is documentation for the next person.

### When to use subtests

| You have… | Use |
| --- | --- |
| One case | A plain test (Part 1) |
| **Two to four related cases** | **Subtests written out (this part)** |
| Lots of cases that only differ in input and output | A table (Part 3) |

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `money_test.go`.

> Add a subtest for a refund to `TestFormatPence`: `-300` should show as `"-£3.00"`. Give it a
> name that says the rule, not the number.
>
> ```bash
> go test ./part-2-subtests/ -v
> ```

---

<br>

**Next:** [Part 3 — Tables](../part-3-tables/)
