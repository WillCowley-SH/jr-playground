# 01 — Writing tests our way

Learn to write Go tests the way we write them in our services: what good looks like, what bad
looks like, and **why**. Then use it to find a real bug.

|            |                                                     |
| ---------- | --------------------------------------------------- |
| **Level**  | 🟢 Easy                                             |
| **Time**   | About 3 hours, in as many sittings as you like      |
| **Needs**  | The dev container, or Go 1.22+                      |
| **AI**     | ❌ **None** for this task. Docs and Google are fine |

## How it works

Work through the parts **in order**. Each one is a folder with:

- a small piece of code to test
- a ✅ **good** test that runs, and a ❌ **bad** one in the README
- **why** the good one is better
- a **✏️ YOUR TURN** exercise for you to do

| Part | You'll learn |
| --- | --- |
| [1 — A basic test](part-1-basic-test/) | Arrange / Act / Assert, and naming a test |
| [2 — Subtests](part-2-subtests/) | Grouping a few related cases with `t.Run` |
| [3 — Tables](part-3-tables/) | Lots of cases in one table, and when **not** to use one |
| [4 — Setup helpers](part-4-setup-helpers/) | Sharing long setup without hiding what a test is about |
| [5 — Errors](part-5-errors/) | `ErrorIs`, and `require` vs `assert` |
| [6 — Put it together](part-6-payout/) | Test a real function, find its bug, review an AI-written test |

## Get started

```bash
cd tasks/01-writing-tests
go test ./...
```

Everything should pass. Then open [Part 1](part-1-basic-test/).

Run one part at a time with, for example, `go test ./part-1-basic-test/ -v`.

## Where the rules come from

These are our house rules from Soteria
([`soteria-tests`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-tests/SKILL.md)).
This task explains the why behind them.

## Done?

Work through [`part-6-payout/CHECKLIST.md`](part-6-payout/CHECKLIST.md), then open a PR from
`task/01-writing-tests/<your-name>` with all six parts in it.

## Further reading

- [Go wiki — Table-driven tests](https://go.dev/wiki/TableDrivenTests)
- [testify — `assert` and `require`](https://pkg.go.dev/github.com/stretchr/testify)
- [Go blog — Working with errors (`errors.Is`)](https://go.dev/blog/go1.13-errors)

> The company, people, services and data in this task are fictional.
