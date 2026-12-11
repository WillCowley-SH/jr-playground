# Part 2 — Magic values

A magic value is a string or number dropped into the code with no name: `"cancelled"`, `30`,
`-1`. The reader has to guess what it means, and nothing stops someone typing it wrong.

## The code

`example.go` picks which renewal reminder to send:

```go
ReminderFor(member, today) // TemplateFinalReminder, true  (7 days left)
                           // "", false                   (nothing to send)
FindMember(members, "M-1001") // member, true  or  Member{}, false
```

## ✅ Good

```go
type PlanStatus string

const (
	PlanStatusActive    PlanStatus = "active"
	PlanStatusCancelled PlanStatus = "cancelled"
)

// When reminders go out, in days before renewal. Source: the 2026 renewals
// process on Confluence.
const (
	FirstReminderDays = 30
	FinalReminderDays = 7
)

func ReminderFor(member Member, today time.Time) (ReminderTemplate, bool) {
	if member.Status != PlanStatusActive {
		return "", false
	}
	...
	case FinalReminderDays:
		return TemplateFinalReminder, true
```

## ❌ Bad

```go
func ReminderFor(member Member, today time.Time) string {
	if member.Status != "active" {
		return ""
	}
	...
	case 7:
		return "renewal-final-v1"
```

```go
// FindMember returns the index of the member, or -1 if not found.
func FindMember(members []Member, id string) int
```

## Why

**A name says what the value means.** `7` could be days, a count, an ID. `FinalReminderDays` can only
be one thing. And when the business changes it to 10, there's one place to change, not a hunt
through the code for every `7` that happens to mean this.

**Typos become compile errors.** Type `"cancelld"` and the code compiles, runs, and quietly treats
cancelled members as active. Type `PlanStatusCancelld` and Go refuses to build. A typed string
(`type PlanStatus string`) goes further: a function that takes a `PlanStatus` won't accept any old
string by mistake.

**Strings that must match another system live in one place.** `"renewal-final-v1"` has to match the
email service exactly. Written once as a constant, you can find every use with one click. Scattered
through the code, someone eventually updates three of the four.

**Say where a business number comes from.** `// Source: the 2026 renewals process on Confluence.`
Then the next person can check it instead of guessing.

**`-1` (or `""`, or `0`) is not "not found".** A magic return value is a rule every caller has to
know and remember. Forget it once and `members[-1]` panics, or worse, `0` gets treated as a real
answer. Return a second value instead: `(Member, bool)` or `(int, bool)`. Then Go makes every
caller deal with the "not found" case, and the name `found` says what it is.

### When a plain number is fine

`0`, `1`, `100` (pence in a pound), `24` (hours in a day): values that can only ever mean one thing
and will never change. If in doubt, name it.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 2 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise.go`.

> `ExcessFor` is full of magic values: the plan names, the excess amounts, the age `18`, and `-1`
> for "no such plan".
>
> 1. Add a `Plan` type with a constant for each plan.
> 2. Name the age and the excess amounts.
> 3. Change it to return `(int, bool)` instead of `-1`.
> 4. Update `exercise_test.go` to match. **Keep every case**, including the unknown plan.
>
> ```bash
> go test ./part-2-magic-values/ -v
> ```
>
> Done when the tests pass and there isn't a single unnamed string or number left in
> `ExcessFor` (apart from `0`, if you can explain why it's fine).

---

<br>

**Next:** [Part 3 — Shape](../part-3-shape/)
