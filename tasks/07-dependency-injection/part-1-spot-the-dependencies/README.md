# Part 1 — Spot the dependencies, and pass them in

A **dependency** is anything your code needs from outside itself to do its job: a database, an email
server, an API, the current time, a setting. **Dependency injection** sounds grand, but it just means
your code is **given** those things instead of fetching or creating them itself.

## The code

`outside.go` stands in for things outside our code: an email server (`SMTPSender`) and the payments
database (`PaymentsDB`). Don't change it.

`example.go` emails a member a receipt:

```go
SendReceipt(ctx, sender, payment, receivedAt)
// emails: "Thanks. We received £24.00 on 1 March 2026."
```

## ✅ Good

```go
func SendReceipt(ctx context.Context, sender *SMTPSender, payment Payment, receivedAt time.Time) error {
```

Everything from outside comes in through the parameters.

## ❌ Bad

```go
func SendReceipt(ctx context.Context, payment Payment) error {
	sender := &SMTPSender{Host: os.Getenv("SMTP_HOST")}
	receivedAt := time.Now()
	...
```

## Why

**You can't test what you can't control.** The bad version picks its own mail server from a setting,
and its own time from the clock. A test can't stop it emailing a real member, can't check what it
sent, and can't know what date will be in the email (it changes every day).

**Given its dependencies, the function becomes predictable.** Same inputs, same result, every time.
The test passes in a sender it can look at afterwards, and a fixed time, and checks the exact text.

**It's honest about what it needs.** Read the signature and you know `SendReceipt` sends email and
cares about the time. The bad version's signature hides both. You'd only find out by reading the body.
Or in production.

**The usual hidden dependencies** to look out for:

| Hidden inside the function | Pass it in |
| --- | --- |
| `time.Now()` | A `time.Time` parameter (`today`, `receivedAt`) |
| `os.Getenv("...")` | Read settings once at start-up (Part 4); pass in the value or the thing built from it |
| `NewPaymentsDB(...)`, `&SMTPSender{...}`, `http.Get(...)` | Pass in the database, sender or client |
| A package-level variable holding a client | Pass the client in |

### "But how do I check what was sent?"

`SMTPSender` here keeps what it sent in a private `sent` list, which the test reads. That's only
because it's a stand-in. A real mail server just sends: there'd be nothing to check, and every test
run would email someone. Part 2 fixes that.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go` and then `exercise_test.go`.

> `SendOverdueReminders` creates or reaches for everything it needs.
>
> 1. In your PR, list every dependency it gets for itself (there are **five**: count the settings
>    separately).
> 2. Change it to take them as parameters instead. Settings shouldn't be read in here at all: take
>    the database and sender, already built.
> 3. Write a test in `exercise_test.go`: one payment overdue, one not due yet. Check only the
>    overdue member is emailed.
>
> ```bash
> go test ./part-1-spot-the-dependencies/ -v
> ```

---

<br>

**Next:** [Part 2 — Interfaces at the edge](../part-2-interfaces-at-the-edge/)
