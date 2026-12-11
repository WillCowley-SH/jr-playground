# Part 1 — Names

Code is read far more often than it's written. A good name means the reader never has to stop and
work out what something is.

## The code

`example.go` decides whether a member should get a renewal reminder today:

```go
IsDueForReminder(member, today) // true if renewal is within 30 days and they haven't opted out
```

## ✅ Good

```go
// IsDueForReminder reports whether the member should get a renewal reminder
// today. Reminders start ReminderWindowDays before renewal so members have time
// to update their card before we take the renewal payment.
func IsDueForReminder(member Member, today time.Time) bool {
	daysLeft := int(member.RenewalDate.Sub(today).Hours() / 24)
	isInReminderWindow := daysLeft >= 0 && daysLeft <= ReminderWindowDays

	return isInReminderWindow && !member.HasOptedOutOfReminders
}
```

## ❌ Bad

```go
func chk(m Member, d time.Time) (bool, int) {
	n := int(m.RD.Sub(d).Hours() / 24)
	f := n >= 0 && n <= 30 && !m.Opt
	return f, n
}
```

Same logic. Try to say out loud what it does.

## Why

**No one-letter names.** `m`, `d`, `n`, `f`: you have to scroll back up to find out what each one
is, every time you meet it. `member`, `today`, `daysLeft` tell you straight away. The few
keystrokes you save writing it cost every reader, every time. The only exception is
`t *testing.T`.

**No abbreviations.** `RD`, `Opt`, `chk`. Is `Opt` "option", "optional" or "opted out"? You can't
tell. Spell it out: `RenewalDate`, `HasOptedOutOfReminders`.

**Name it after what it does.** `chk` checks… something. `IsDueForReminder` says exactly what you
get back. If you can't name a function without "and", it's doing two jobs (here, `chk` returns a
yes/no **and** a day count) and should be two functions.

**A good variable name beats a tiny function.** `daysLeft` names the calculation right where it's
used. Pulling that one line out into a `DaysUntilRenewal` function would make the reader jump away
and back for nothing. Only split a function out when it has a real job of its own (task 06 covers
this properly).

**Booleans read as a question.** `isInReminderWindow`, `HasOptedOutOfReminders`, `IsDueForReminder`.
Then `if member.HasOptedOutOfReminders` reads like a sentence. `if m.Opt` doesn't.

**Use the words the business uses.** If the team says "renewal date", call it `RenewalDate`, not
`ExpiryDate` or `EndDt`. One thing, one name, everywhere.

**No `Get` in front.** Go leaves it out: `member.Name()`, not `member.GetName()`. It adds nothing.

**Don't put the type in the name.** `memberList`, `claimMap`, `nameStr`: the type is already in the
code. Say what it holds: `members`, `claimsByID`, `name`.

### Renaming safely

In VS Code, put the cursor on a name and press **F2**. It renames it everywhere it's used,
including the tests, and won't rename things that just happen to have the same name.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `GetTot` adds up a member's paid claims for one year. Every name in that file is bad.
>
> Rename **everything** (the type, its fields, the function, its parameters, its return values
> and the variables inside) so someone new could read it without asking you a question. Use F2.
> Fix the doc comments so they say something useful too.
>
> ```bash
> go test ./part-1-names/ -v
> ```
>
> Done when the tests still pass, there isn't a single one-letter or abbreviated name left, and
> the function name says what you get back.

---

<br>

**Next:** [Part 2 — Magic values](../part-2-magic-values/)
