# Part 4 — Gotchas

Three places where copies and pointers catch people out, even when they know the rules from
Parts 1–3.

## The code

`example.go` gets all three right:

```go
MarkAllPaid(claims, paidAt)  // every claim in the slice is now paid
ledger.Claims()              // a copy: changing it can't change the ledger
PracticeNameFor(nil)         // "", false (no crash)
```

<br>

## Gotcha 1 — `range` gives you a copy

### ✅ Good

```go
for index := range claims {
	claims[index].PaidAt = paidAt
}
```

### ❌ Bad

```go
for _, claim := range claims {
	claim.PaidAt = paidAt
}
```

### Why

In `for _, claim := range claims`, `claim` is a **copy** of each item. Changing it changes the copy,
which is thrown away at the end of each loop. Nothing in `claims` changes. To change the items
themselves, use the index: `claims[index].PaidAt = ...`.

Reading through the copy is fine. It's only a problem when you change it.

<br>

## Gotcha 2 — slices and maps are already shared

### ✅ Good

```go
// Claims returns a copy of the paid claims, so callers can't change the
// ledger's own list.
func (ledger *Ledger) Claims() []Claim {
	return slices.Clone(ledger.claims)
}
```

### ❌ Bad

```go
func (ledger *Ledger) Claims() []Claim {
	return ledger.claims
}
```

### Why

A slice or map is a small value that **points at** the real data. Copying the slice copies the
pointer, not the data. So when `Claims()` hands back `ledger.claims`, the caller can write
`claims[0].AmountPence = 0` and change the ledger's own records, even though `ledger.claims` is
private.

The same goes the other way: a function you pass a slice or map to can change **your** data.
(`MarkAllPaid` relies on exactly that, and says so in its name.)

When you hand out something you own, hand out a copy: `slices.Clone`, `maps.Clone`.

<br>

## Gotcha 3 — every pointer can be `nil`

### ✅ Good

```go
func PracticeNameFor(dentist *Dentist) (string, bool) {
	if dentist == nil {
		return "", false
	}

	return dentist.PracticeName, true
}
```

### ❌ Bad

```go
func PracticeNameFor(dentist *Dentist) string {
	return dentist.PracticeName
}
```

### Why

Reading through a `nil` pointer crashes the program with `nil pointer dereference`. If a pointer
**can** be `nil` (and if it's optional, it will be one day), check before you use it, and give the
caller a way to know there was nothing there.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> `exercise.go` has one bug for each gotcha. For each one:
>
> 1. Write a test that shows it. Watch it fail. (The `nil` one will crash: that counts as failing.)
> 2. Fix it.
>
> | Bug | Where |
> | --- | --- |
> | Approving doesn't approve | `ApproveAll` |
> | Callers can change the queue | `ReferralQueue.Waiting` |
> | Crashes when there are no notes | `NotesFor` |
>
> ```bash
> go test ./part-4-gotchas/ -v
> ```

---

<br>

**Next:** [Part 5 — Put it together](../part-5-put-it-together/)
