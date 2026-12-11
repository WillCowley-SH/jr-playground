# Part 4 — Build once, wire up in `main`

So far, dependencies have been passed into each function. When several functions need the same
ones, build a type **once** that holds them. And build the **real** dependencies in exactly one
place: `main`.

## The code

`example.go` has a `Service` that holds the payment store, the email sender and the logger.
`cmd/reminders/main.go` reads the settings, builds the real database and mail server, and runs it:

```bash
PAYMENTS_DB=... SMTP_HOST=... go run ./part-4-build-once-wire-in-main/cmd/reminders
```

## ✅ Good

```go
// Service sends payment reminders. NewService builds it once with everything
// it needs, and its methods use those fields.
type Service struct {
	payments PaymentStore
	sender   EmailSender
	logger   *slog.Logger
}

func NewService(payments PaymentStore, sender EmailSender, logger *slog.Logger) *Service {
```

In `main`, and only in `main`:

```go
databaseAddress, err := setting("PAYMENTS_DB")
...
payments := reminders.NewPaymentsDB(databaseAddress)
sender := reminders.NewSMTPSender(mailHost)
service := reminders.NewService(payments, sender, logger)

if err := service.SendOverdueReminders(context.Background(), time.Now()); err != nil {
	return fmt.Errorf("run reminders: %w", err)
}
```

## ❌ Bad

```go
var welcomeSender EmailSender

func init() {
	welcomeSender = NewSMTPSender(os.Getenv("SMTP_HOST"))
}
```

```go
func SendCardExpiring(ctx context.Context, sender EmailSender, logger *slog.Logger, memberEmail string)
func SendReceipt(ctx context.Context, sender EmailSender, logger *slog.Logger, payment Payment)
func SendOverdue(ctx context.Context, payments PaymentStore, sender EmailSender, logger *slog.Logger, today time.Time)
```

## Why

**Build once, use everywhere.** When every function takes `sender, logger, …`, the same things are
passed around again and again (task 06, Part 3). A `Service` built by `NewService` holds them, and
its methods just use `service.sender`.

**Real things are built in `main`.** `main` is the only code that knows we're using SMTP and a real
database, and the only code that reads the settings. Everything below it just takes what it's given.
So the whole program can be tested with fakes, and swapping the mail provider means changing one line.

**No globals set up in `init()`.** `welcomeSender` is built before `main` even starts, from a setting
read at that moment. A test can't swap it for a fake without changing a global (and every other test
sees the change, like the promo bug in task 03). If `SMTP_HOST` is missing you don't get an error,
you get a sender that fails later, somewhere else.

**Fail fast on missing settings.** `setting()` in `main` stops the program straight away with
`setting PAYMENTS_DB is not set`. Much better than starting up and failing on the first email.

**Time stays a parameter.** `main` passes `time.Now()` in. That's the one place the real clock is read.

**No framework needed.** Libraries like `wire`, `fx` and `dig` build things for you. For our services,
a constructor and a few lines in `main` are easier to read and debug. You'll see `main` do exactly
this in our real jobs.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 4 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`, `exercise_test.go` and `cmd/reminders/main.go`.

> 1. Turn `SendWelcome` and `SendCardExpiring` into methods on `Service`, using its sender and logger.
> 2. Delete `welcomeSender` and the `init()`. Nothing should read a setting except `main`.
> 3. Update the tests to build the service with `setupService` (from `example_test.go`), and add a
>    test for `SendWelcome`: it can be tested now.
> 4. Should `SendWelcome` log or return its error? Look at how `SendCardExpiring` and
>    `SendOverdueReminders` do it, and at task 05 Part 4. Pick one, and say why in your PR.
>
> ```bash
> go test ./part-4-build-once-wire-in-main/... -v
> ```

---

<br>

**Next:** [Part 5 — Put it together](../part-5-put-it-together/)
