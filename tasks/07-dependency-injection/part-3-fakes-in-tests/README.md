# Part 3 — Fakes in tests

With interfaces at the edge, a test can pass in a **fake**: a small, hand-written stand-in that
behaves however the test needs. A fake can record what happened, return set data, or fail on
purpose, so you can test the paths that are hard to make happen for real.

## The code

`reminders.go` emails members whose payment is overdue. If one email fails, it carries on with the
rest and returns every failure at the end.

`reminders_test.go` tests it with two fakes:

- `fakePaymentStore` returns whatever payments (or error) the test gives it.
- `recordingSender` keeps who it emailed, and fails for addresses in `failFor`.

## ✅ Good

```go
// recordingSender keeps every email it's asked to send, and fails the ones to
// addresses in failFor.
type recordingSender struct {
	sentTo  []string
	failFor map[string]bool
}

func (sender *recordingSender) Send(ctx context.Context, email Email) error {
	if sender.failFor[email.To] {
		return errors.New("mail server unavailable")
	}
	sender.sentTo = append(sender.sentTo, email.To)
	return nil
}
```

```go
// Assert
assert.ErrorContains(t, err, "bounces@example.com")
assert.Equal(t, []string{"late@example.com"}, sender.sentTo)
```

## ❌ Bad

```go
sender := mocks.NewEmailSender(t)
sender.On("Send", mock.Anything, Email{To: "late@example.com", Subject: "Your payment is overdue"}).
	Return(nil).Once()
sender.On("Send", mock.Anything, mock.Anything).Return(errors.New("x")).Times(0)
...
sender.AssertExpectations(t)
```

```go
func TestSendOverdueReminders(t *testing.T) {
	sender := &SMTPSender{Host: "smtp.brightcare.internal"}
	...
```

## Why

**A fake is just a few lines of Go.** No library, nothing to learn. You can read exactly what it
does, and it lives next to the test that uses it.

**Fakes let you test the bad days.** "What if the mail server fails for one member?" is hard to make
happen with a real server, and it's exactly where bugs hide. With `failFor`, it's one line of setup.

**Check the outcome, not every call.** The good test asks: who got emailed, and what error came
back? The mock version pins down the exact arguments of every call, in order. Change the subject line
and the mock test breaks, even though nothing's wrong. Tests that break when nothing's wrong teach
people to ignore red tests.

**Never use the real thing in a unit test.** A test with a real `SMTPSender` emails real people every
time anyone runs it, and fails whenever the mail server is down.

**Keep fakes dumb.** A fake that starts reimplementing the real logic (filtering, sorting, working
out dates) can have bugs of its own. Give it data in, record what comes out. That's all.

**Pass in time as a value.** `today` is a parameter, so tests use a fixed date. No clock interface
needed for something this simple.

### Mocking libraries

Libraries like `testify/mock` and `gomock` exist, and you'll see them in some of our services. They
have their place in big interfaces. For the small interfaces Part 2 asks for, a hand-written fake is
shorter and easier to read. Start there.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` (and then `exercise.go`).

> `SendRenewalNotices` has no tests. Its doc comment says what it should do.
>
> 1. Write a fake `MemberStore` in `exercise_test.go`. (Reuse `recordingSender`.)
> 2. Write tests for every promise in the doc comment:
>    - members renewing in 30 days are emailed
>    - members who've opted out aren't
>    - if one email fails, it **carries on** with the rest and returns the failure
>    - if the members can't be read, nobody is emailed
> 3. One of those tests should fail. Fix `SendRenewalNotices` so it keeps its promise.
>
> ```bash
> go test ./part-3-fakes-in-tests/ -v
> ```
>
> In your PR: would this bug have been found without a fake that can fail? How?

---

<br>

**Next:** [Part 4 — Build once, wire up in main](../part-4-build-once-wire-in-main/)
