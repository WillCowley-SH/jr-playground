# Part 3 — Check what an error **is**, not what it says

Sometimes the code needs to react differently to different errors: a missing claim is a 404, a bad
amount is a 400, anything else is a 500. Check the error itself, never its message.

## The code

`example.go` turns errors from the claims service into HTTP statuses:

```go
StatusFor(fmt.Errorf("get claim C-1: %w", ErrClaimNotFound)) // 404
StatusFor(Validate(Claim{MemberID: "M-1001"}))               // 400 (amount is missing)
StatusFor(errors.New("database unavailable"))                // 500
```

## ✅ Good

A **sentinel error** for a simple "this happened":

```go
// ErrClaimNotFound means there's no claim with the ID asked for.
var ErrClaimNotFound = errors.New("claim not found")

if errors.Is(err, ErrClaimNotFound) {
	return http.StatusNotFound
}
```

An **error type** when the caller needs details:

```go
type ValidationError struct {
	Field  string
	Reason string
}

var validationError *ValidationError
if errors.As(err, &validationError) {
	// validationError.Field says which box on the form to highlight
	return http.StatusBadRequest
}
```

## ❌ Bad

```go
if err.Error() == "claim not found" {
```

```go
if strings.Contains(err.Error(), "amount") {
```

```go
if err == ErrClaimNotFound {
```

## Why

**Messages change; errors don't.** Someone improves the message to `"no claim with that ID"` and
nothing looks broken, but every check on the old text silently stops matching. Members get "Something
went wrong" instead of "We couldn't find that claim". `errors.Is` doesn't care about the wording.

**Wrapping breaks `==` and string checks.** After Part 2, the error that reaches you is
`get claim C-1: claim not found`. That's not `==` to `ErrClaimNotFound`, and its text doesn't equal
`"claim not found"`. `errors.Is` and `errors.As` look through every layer of `%w` wrapping to find it.

**`strings.Contains` matches by accident.** `"amount"` also appears in `"member has no amount owing"`.

### Which to use

| You need to know… | Use | Check with |
| --- | --- | --- |
| Just **that** something happened | A sentinel: `var ErrClaimNotFound = errors.New(...)` | `errors.Is(err, ErrClaimNotFound)` |
| **Details** about what happened (which field, which limit) | A type: `type ValidationError struct{...}` | `errors.As(err, &validationError)` |
| Nothing: the caller just reports it | A plain `fmt.Errorf` with context | Nothing to check |

Only create sentinels and types for errors a caller actually needs to tell apart. Most errors are
just passed up with context and reported.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> `MessageFor` works out what to show the member by reading the error's text.
>
> 1. Write tests that pass **wrapped** errors (like the ones in Part 2) for each case: not found,
>    bad amount, bad member. Watch them fail.
> 2. Fix `MessageFor` with `errors.Is` and `errors.As`. Use `ValidationError.Field` instead of
>    reading the text.
> 3. Add a test for a `ValidationError` on a field `MessageFor` doesn't know about. What should the
>    member see? Decide and test it.
>
> ```bash
> go test ./part-3-check-what-it-is/ -v
> ```

---

<br>

**Next:** [Part 4 — Handle it once](../part-4-handle-once/)
