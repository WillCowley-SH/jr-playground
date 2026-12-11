# Part 5 — Errors, and `require` vs `assert`

Two rules for functions that can fail: check **which** error came back, not what its message
says; and stop the test straight away when there's no point carrying on.

## The code

`amount.go` turns what a member typed on the claim form into pence:

```go
ParseClaimAmount("12.50") // 1250, nil
ParseClaimAmount("ten")   // 0, ErrNotAnAmount
ParseClaimAmount("-5")    // 0, ErrNegativeAmount
```

The errors it can return are listed at the top of the file: `ErrEmptyAmount`, `ErrNotAnAmount`,
`ErrNegativeAmount`, `ErrTooManyDecimals`.

## ✅ Good

From `amount_test.go`:

```go
t.Run("reads pounds and pence", func(t *testing.T) {
	// Act
	got, err := ParseClaimAmount("12.50")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 1250, got)
})
```

```go
// Act
_, err := ParseClaimAmount(testCase.input)

// Assert
assert.ErrorIs(t, err, testCase.wantErr)
```

## ❌ Bad

```go
func TestParseClaimAmount(t *testing.T) {
	got, err := ParseClaimAmount("12.50")
	assert.NoError(t, err)
	assert.Equal(t, 1250, got)

	_, err = ParseClaimAmount("ten")
	assert.Equal(t, "amount is not a number", err.Error())
}
```

## Why

**Matching the message breaks for no reason.** One day someone rewords it to
`"please enter a number"`. Nothing is broken, but this test fails. `ErrorIs` checks that it's the
**same error**, whatever it says. It also still works when the error has been wrapped with extra
context (`fmt.Errorf("claim 42: %w", err)`), which happens a lot in real services.

**`err.Error()` can crash the test.** If a bug means `ParseClaimAmount("ten")` returns no error,
`err` is `nil`, and `err.Error()` panics. You get a stack trace instead of a clear "expected an
error". `assert.ErrorIs(t, err, ErrNotAnAmount)` just fails, with a message saying what it got.

**`assert` keeps going when it shouldn't.** If the first `assert.NoError` fails, the test carries on
and checks `got`, which is now meaningless. You see two failures and have to work out which one
is real.

### `require` vs `assert`

| | When it fails | Use it for |
| --- | --- | --- |
| `require` | **Stops the test** | Things the rest of the test depends on, e.g. `require.NoError` before you use the result |
| `assert` | Records the failure and **carries on** | The actual checks |

Rule of thumb: if a failure here would make the next lines pointless, use `require`.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 5 ✏️ ✏️ ✏️

## 👉 This is your task, in `amount_test.go`.

> `"12.505"` has three decimal places. Add a row to the table in `TestParseClaimAmount_Errors` that
> checks it returns `ErrTooManyDecimals`.
>
> Then, without running it: what would happen if you swapped `require.NoError` for `assert.NoError` in
> "reads pounds and pence" and the function returned an error? Write your answer in your PR.
>
> ```bash
> go test ./part-5-errors/ -v
> ```

---

<br>

**Next:** [Part 6 — Put it together](../part-6-payout/)
