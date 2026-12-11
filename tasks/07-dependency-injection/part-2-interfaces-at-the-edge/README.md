# Part 2 — Interfaces at the edge

Passing in a real `*SMTPSender` makes the dependency visible, but a test still can't stop it
emailing real people. An **interface** lets the code accept anything that can send an email: the
real sender in production, a fake in tests.

## The code

`outside.go` stands in for the real email server and database. This time the sender behaves like a
real one: it just sends, and there's nothing to look at afterwards.

`example.go` emails a receipt through an `EmailSender` interface. `example_test.go` passes in a fake
that records what it was asked to send.

## ✅ Good

```go
// EmailSender sends email to members. It's an interface so tests can use a
// fake that records emails instead of sending them.
//
// Implemented by:
//   - Send: [SMTPSender.Send]
type EmailSender interface {
	Send(ctx context.Context, email Email) error
}

// SMTPSender must keep matching EmailSender. If it stops, this line won't compile.
var _ EmailSender = (*SMTPSender)(nil)

func SendReceipt(ctx context.Context, sender EmailSender, payment Payment, receivedAt time.Time) error {
```

```go
// Formatting the amount is our own logic, with nothing outside to fake, so
// it's plain code here, not behind an interface.
amount := fmt.Sprintf("£%d.%02d", payment.AmountPence/100, payment.AmountPence%100)
```

## ❌ Bad

```go
// In package mail, next to SMTPSender:
type IMailService interface {
	Send(ctx context.Context, email Email) error
	SendBulk(ctx context.Context, emails []Email) error
	Templates() []Template
	Bounces(ctx context.Context) ([]Bounce, error)
	// ...six more
}
```

```go
type PoundsFormatter interface {
	Format(pence int) string
}
```

## Why

**Put an interface where the outside world starts.** Email, the insurer, the database, Kafka: things
that are slow, cost money, change real data, or need the network. Those are what tests must replace
with a fake. That's the "edge" of your code.

**Don't put one on your own logic.** Formatting the amount just does sums. A test can call the real thing:
it's fast and has no side effects. An interface there adds a type, a second name and a jump for the
reader, and buys nothing. The rule from `soteria-simplicity`: **an interface needs two
implementations, or a test that needs to fake something outside.** One implementation and no fake
means it should be a concrete type.

**Keep it small, and define it where it's used.** `SendReceipt` needs one method, so `EmailSender`
has one. Define it in **this** package, the one that uses it, not next to `SMTPSender`. A ten-method
interface means every fake has to write ten methods, nine of which the test doesn't care about.

**Link to the code that runs.** Jumping to `sender.Send` from the call takes you to the interface,
not to the code that runs. The `Implemented by:` list takes you there. (Task 03, Part 4.)

**Check the real one still fits.** `var _ EmailSender = (*SMTPSender)(nil)` fails to compile if
`SMTPSender` ever stops matching. Otherwise you'd only find out when wiring it up.

**No `I` prefix.** Go names interfaces after what they do: `EmailSender`, `Reader`, `PaymentStore`.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go` and then `exercise_test.go`.

> `SendOverdueReminders` takes a real `*PaymentsDB` and `*SMTPSender`, so a test can't control what
> payments it sees or check what it sends. It also takes an `OverdueChecker` interface.
>
> 1. Use `EmailSender` from `example.go` for the sender.
> 2. Add a small interface for the database: only the one method this function uses. Give it a doc
>    comment with the `Implemented by:` link, and a `var _ … = (*PaymentsDB)(nil)` check.
> 3. `OverdueChecker` doesn't earn its place. Remove it and do the check in the loop (or a plain
>    function).
> 4. Write a test with a fake database and a fake sender: one overdue payment, one not yet due.
>    Check only the overdue member is emailed.
>
> ```bash
> go test ./part-2-interfaces-at-the-edge/ -v
> ```
>
> In your PR, say in a sentence why the database gets an interface and the overdue check doesn't.

---

<br>

**Next:** [Part 3 — Fakes in tests](../part-3-fakes-in-tests/)
