# Part 3 — Doc comments

A doc comment is the comment straight above a function, type or constant. It's what people see when
they hover over a name in VS Code, so for most readers it **is** the documentation.

## The code

`example.go` prices a quote for someone thinking of joining:

```go
QuoteFor("plus", 2400, startDate, today) // Quote{MonthlyPence: 2400, FirstPaymentPence: ..., ValidUntil: ...}
```

## ✅ Good

```go
// QuoteFor prices a plan for someone joining on startDate. The first payment
// covers the rest of the starting month as well as the first full month,
// because premiums are always collected on the 1st.
//
// Parameters:
//   - plan: the plan they're asking about.
//   - monthlyPence: the plan's full monthly price for them, in pence.
//   - startDate: the day their cover would start.
//   - today: the day the quote is made; it's valid for 30 days from here.
//
// Returns the quote. FirstPaymentPence is MonthlyPence when they start on the
// 1st, and more on any other day.
func QuoteFor(plan string, monthlyPence int, startDate, today time.Time) Quote {
```

```go
// partMonthPence is the price of the days left in startDate's month, or 0 if
// they start on the 1st.
func partMonthPence(monthlyPence int, startDate time.Time) int {
```

## ❌ Bad

```go
/* Quote function */
func QuoteFor(plan string, monthlyPence int, startDate, today time.Time) Quote {

// Gets the part month.
func partMonthPence(monthlyPence int, startDate time.Time) int {

// Returns true if c was cancelled.
func (cancellation Cancellation) IsCancelled() bool {
```

## Why

**Start with the name, then say what it does.** `QuoteFor prices a plan…`. This first sentence is
what shows in hover pop-ups and in the package's list of functions, so it has to make sense on its
own. Go's tools expect it, and the linter checks it.

**Then say why, if it isn't obvious.** "because premiums are always collected on the 1st" is the bit
the code can't tell you. Without it, the next person wonders whether charging extra is a bug.

**List the parameters when there are three or more**, or when one isn't obvious. `startDate` and
`today` are both dates: which is which? `Parameters:` answers it, one line each.

**Say what comes back**, with a line starting `Returns`, especially the odd cases (here: "more on
any other day").

**Private helpers just get the summary sentence.** `partMonthPence is the price of…`. Short, but
still starting with the name and saying what it gives you.

**Every exported thing gets one.** Types, constants and variables too. The linter fails the build
without them.

**Use `//`, not `/* */`.** That's how Go writes doc comments. Block comments don't format properly
in hover pop-ups.

**Don't describe the code line by line.** "Returns true if c was cancelled" adds nothing to a method
called `IsCancelled` that returns a `bool`. Say what "cancelled" **means** if that's not obvious, or
keep it to the one sentence.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> Every comment in `exercise.go` is missing or wrong. Write proper doc comments for all of them:
> `Cancellation`, `RefundFor`, `isInCoolingOff`, `coolingOffDays` and `IsCancelled`.
>
> Read the code (and the tests) first, so your comments say what it **really** does, including
> the cooling-off rule.
>
> There's a checker for the basic rules:
>
> ```bash
> CHECK_DOCS=1 go test ./part-3-doc-comments/ -run TestDocComments -v
> ```
>
> Done when the checker passes **and** someone who's never seen `RefundFor` could call it correctly
> from the hover pop-up alone. The checker can't judge that part; your reviewer will.

---

<br>

**Next:** [Part 4 — Comments in code](../part-4-comments-in-code/)
