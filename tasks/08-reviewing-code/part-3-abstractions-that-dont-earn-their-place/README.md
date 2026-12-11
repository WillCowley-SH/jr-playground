# Part 3 — Abstractions that don't earn their place

Part 2 was about small functions that shouldn't exist. This part is the same problem, bigger:
interfaces, factories, managers, generics and options that someone added "for flexibility".

## ✅ Good

```go
// Concrete type: there's one way to calculate an excess, and tests can call it directly.
type ExcessCalculator struct{ ... }

// Interface: the insurer is outside our code, and tests need a fake.
//
// Implemented by:
//   - SubmitClaim: [covergo.Client.SubmitClaim]
type Insurer interface {
	SubmitClaim(ctx context.Context, claim Claim) error
}
```

## ❌ Bad

```go
type IExcessCalculator interface {
	Calculate(claim Claim, policy Policy) int
}

type ExcessCalculatorFactory struct{}

func (factory ExcessCalculatorFactory) New(options ...ExcessOption) IExcessCalculator { ... }

func WithRoundingMode(mode RoundingMode) ExcessOption { ... } // nothing ever passes this

type Processor[T Claim | Referral] struct { ... } // only ever used with Claim
```

## Why

Every layer is something the reader has to learn, step through and keep in their head. It has to
**pay for itself today**, not "one day". From our simplicity rules:

| Abstraction | Earns its place when… | Otherwise |
| --- | --- | --- |
| **Interface** | There are two real implementations, or a test must fake something **outside** (the insurer, the database, email, Kafka) | Use the concrete type |
| **Factory / builder / manager / wrapper** | It removes duplication that **already exists** | Call the constructor |
| **Generics** | The same code is **already** needed for two or more types | Write it for the one type |
| **Option / flag / setting** | Something uses it **now** | Delete it |

**"We might need it later" is not a reason.** If later comes, adding the interface or option then
is a small change, and by then you'll know what it actually needs to look like. Guess now and you
usually guess wrong, and everyone pays for the guess in the meantime.

**A little repetition beats a shared abstraction that ties unrelated code together.** Two similar
loops that might change for different reasons are better left as two loops.

**AI tools love adding these.** Ask one for "clean, extensible code" and you'll get interfaces,
factories and options for everything. It looks professional. It's harder to read. Spotting this is
one of the most useful review skills you can have right now.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 3 ✏️ ✏️ ✏️

## 👉 This is your task, in [`PR.md`](PR.md).

> `PR.md` adds a way to calculate a member's no-claims discount.
>
> 1. List every abstraction in it: interfaces, factories, options, generics, layers.
> 2. For each one: does it earn its place (the table above)? Write the review comment you'd leave.
> 3. Write what the whole thing should look like instead, as a code block. (It's much shorter.)

---

<br>

**Next:** [Part 4 — The rest of the checklist](../part-4-the-rest-of-the-checklist/)
