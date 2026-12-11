# 02 — Writing Go our way

Write Go that someone new can read without asking you a question: clear names, no magic values,
and functions that read top to bottom. Then use it to find a bug that bad code was hiding.

|            |                                                     |
| ---------- | --------------------------------------------------- |
| **Level**  | 🟢 Easy                                             |
| **Time**   | About 3 hours, in as many sittings as you like      |
| **Needs**  | The dev container, or Go 1.22+                      |
| **AI**     | ❌ **None** for this task. Docs and Google are fine |

## How it works

Work through the parts **in order**. Each one has:

- a ✅ **good** example that runs (`example.go`)
- a ❌ **bad** one in the README, and **why** the good one is better
- a **✏️ YOUR TURN** exercise in `exercise.go`, with tests that must keep passing while you change it

| Part | You'll learn |
| --- | --- |
| [1 — Names](part-1-names/) | Names that say what things are, and renaming safely with F2 |
| [2 — Magic values](part-2-magic-values/) | Constants and types instead of bare strings and numbers, and `found` instead of `-1` |
| [3 — Shape](part-3-shape/) | Early returns, no `else` after `return`, shallow nesting, named conditions |
| [4 — Put it together](part-4-put-it-together/) | Clean up a messy file, find the bug it was hiding, review AI-written code |

### Why the tests matter here

In this task you change how code **looks**, not what it **does**. The tests are your safety net:
if they still pass after every small change, you haven't broken anything. That's how you'll
refactor real code too.

## Get started

```bash
cd tasks/02-writing-go-our-way
go test ./...
```

Everything should pass. Then open [Part 1](part-1-names/).

## Where the rules come from

Our house rules in Soteria: [`soteria-simplicity`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-simplicity/SKILL.md)
and [`soteria-comments`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-comments/SKILL.md).
This task explains the why behind them.

## Done?

Work through [`part-4-put-it-together/CHECKLIST.md`](part-4-put-it-together/CHECKLIST.md), then open
a PR from `task/02-writing-go-our-way/<your-name>`.

## Further reading

- [Effective Go — Names](https://go.dev/doc/effective_go#names)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Google Go Style Guide — Naming](https://google.github.io/styleguide/go/decisions#naming)

> The company, people, services and data in this task are fictional.
