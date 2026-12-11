# Part 2 — When to use a pointer

Pass a value by default. Reach for a pointer when you have a reason. Here are the reasons.

## The code

`example.go` works out which excess applies to a member, where the claims team can override it:

```go
ExcessFor(member, 2500) // 2500 if there's no override, otherwise the override (which might be 0)
```

## ✅ Good

```go
// ExcessOverridePence replaces the plan's excess for this one member, for
// example after a complaint. nil means there's no override and the plan's
// excess applies. 0 is a real override: no excess at all.
ExcessOverridePence *int
```

```go
if member.ExcessOverridePence == nil {
	return planExcessPence
}

return *member.ExcessOverridePence
```

## ❌ Bad

```go
// ExcessOverridePence: 0 means no override.
ExcessOverridePence int
```

Now there's no way to say "this member pays no excess".

```go
func HasBeenMemberSince(member *Member, date *time.Time) bool
```

Pointers for no reason.

## Why

### Use a pointer when…

| Reason | Example |
| --- | --- |
| **The function must change the caller's value**, and returning a new one doesn't fit | `func (policy *Policy) RecordClaim(...)` (Part 3) |
| **"Not set" is different from zero** | `ExcessOverridePence *int`: `nil` = no override, `0` = no excess |
| **It's one shared thing that must not be copied** | A `*Job` holding connections, anything with a `sync.Mutex`, a `*kafka.Reader` |
| **It's big** (dozens of fields) and passed around a lot | Rare in our code; don't guess, only do this if it's measurably slow |

### Use a value when…

| Reason | Example |
| --- | --- |
| **It's small**: a number, string, `bool`, `time.Time`, a struct with a handful of fields | `date time.Time`, `member Member` |
| **You don't want anyone else changing it** | A copy can't be changed behind your back |
| **You want the reader to see a change** | `policy = WithClaimPaid(policy, 5000)` (Part 1) |

**Pointers for no reason make code harder to trust.** `*time.Time` makes the reader wonder: can it
be `nil`? Will this function change my date? Both questions are noise when the answer is no. With
a value, they can't come up.

**Every pointer can be `nil`**, and reading through a `nil` pointer crashes the program. So every
pointer is one more thing to check. Only take on that risk when the pointer gives you something.

**A pointer for "not set" beats a magic value.** `-1` meaning "none" (task 02) only works until
someone needs `-1` to mean something, or forgets to check. `nil` can't be mistaken for a real number.
(Another option is a separate `bool`, like `HasOverride`. Pick whichever reads better. For fields
that come from JSON, a pointer is the usual choice, because a missing field becomes `nil`.)

### Getting a pointer to a number

You can't write `&20000`. Make a variable first:

```go
limit := 20000
claimant := Claimant{ManualLimitPence: &limit}
```

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `ManualLimitPence` uses `-1` to mean "no manual limit".
>
> 1. Change it to a `*int`, where `nil` means no manual limit.
> 2. Update `LimitFor` and its doc comment.
> 3. Update the tests in `exercise_test.go`. **Keep all three cases**, especially the zero one.
>
> ```bash
> go test ./part-2-when-to-use-a-pointer/ -v
> ```
>
> In your PR: `HasBeenMemberSince` in `example.go` takes a `Member` and a `time.Time` by value. Why
> is that right, and what would be worse about `*Member` and `*time.Time`?

---

<br>

**Next:** [Part 3 — Pointer receivers](../part-3-pointer-receivers/)
