# Part 1 — Public or private?

In Go, a capital letter makes something **public** (exported): any package can use it. A lower-case
letter makes it **private** (unexported): only code in the same package can.

```go
func MonthlyPremium(...)  // public: other packages can call it
const olderMemberAge = 40 // private: only this package can
```

That one letter is a decision you make for every function, type, constant and variable.

## The code

`example.go` works out a member's monthly premium:

```go
premium.MonthlyPremium(premium.PlanPlus, 40) // 2880, true  (£24 + 20% older-member loading)
```

## ✅ Good

```go
// Public: this is what callers need.
func MonthlyPremium(plan Plan, age int) (int, bool) { ... }

// Private: how it works inside.
var basePencePerMonth = map[Plan]int{ ... }
const (
	olderMemberAge            = 40
	olderMemberLoadingPercent = 20
)
```

Look at `example_test.go`. It's in package `premium_test`, so it sees the package **from outside**,
exactly as any other code would. It can only call `MonthlyPremium`.

## ❌ Bad

```go
var BasePencePerMonth = map[Plan]int{ ... }
const OlderMemberAge = 40
func WithAgeLoading(pence int, age int) int { ... }
func MonthlyPremium(plan Plan, age int) (int, bool) { ... }
```

Everything public, "in case someone needs it".

## Why

**Start private.** Make something public only when another package actually needs it. You can always
make it public later in one small change. Making it private later means finding and fixing every
caller that started using it.

**Private means you're free to change it.** Nobody outside depends on `olderMemberAge`, so you can
rename it, change it or delete it tomorrow. Once it's public, it's a promise.

**Public mutable variables are dangerous.** With `BasePencePerMonth` public, any code anywhere can
write `premium.BasePencePerMonth[premium.PlanPlus] = 0`, and every member's price changes for the
rest of the program. Nobody would find it. If callers need a value, give them a function that
returns it, or a constant.

**A small public surface is easier to learn.** Someone using your package sees two or three things
in the autocomplete list, not twelve. They can't call the wrong helper by accident.

**The checklist for "should this be public?"**

1. Does code in **another package** need it, **today**? If not, private.
2. If it's a variable: could a caller changing it break things? Then it shouldn't be a public
   variable.

### Testing private code

Tests in the same package (`package premium`) can still call private functions. That's fine for
pinning down a tricky rule. But your public functions need good tests too, because that's what
everyone else relies on.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `exercise.go` makes everything public. The tests in `exercise_test.go` use the package from
> outside and show what callers really need.
>
> Make everything private that callers don't need. Use **F2** to rename, so every use changes too.
> If you go too far, the tests won't compile, and the error tells you what callers rely on.
>
> ```bash
> go test ./part-1-public-private/ -v
> ```
>
> Then, in your PR, answer: what could go wrong with `FamilyDiscountPercent` being a public `var`?

---

<br>

**Next:** [Part 2 — Methods](../part-2-methods/)
