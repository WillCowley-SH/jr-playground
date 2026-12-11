# 05 — Errors

Make failures loud, clear and easy to trace: never ignore an error, add context as it goes up,
check what it **is** rather than what it says, and deal with it in one place.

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
- a **✏️ YOUR TURN** exercise: usually a real problem you show with a test, then fix

| Part | You'll learn |
| --- | --- |
| [1 — Never ignore an error](part-1-never-ignore/) | Why `_` on an error turns into a wrong answer later |
| [2 — Add context](part-2-add-context/) | `fmt.Errorf("renew member %s: %w", id, err)`, and how to write the message |
| [3 — Check what it is](part-3-check-what-it-is/) | Sentinel errors, error types, `errors.Is` and `errors.As` |
| [4 — Handle it once](part-4-handle-once/) | Return **or** log, never both, and where "the top" is |
| [5 — Put it together](part-5-put-it-together/) | Find a bug that loses members' claims, clean it up, review AI-written code |

## Get started

```bash
cd tasks/05-errors
go test ./...
```

Everything should pass. Then open [Part 1](part-1-never-ignore/).

## Done?

Work through [`part-5-put-it-together/CHECKLIST.md`](part-5-put-it-together/CHECKLIST.md), then open
a PR from `task/05-errors/<your-name>`.

## Further reading

- [Go blog — Working with errors in Go 1.13](https://go.dev/blog/go1.13-errors): `%w`, `errors.Is`, `errors.As`
- [Go blog — Errors are values](https://go.dev/blog/errors-are-values)
- [Go Code Review Comments — Error strings](https://go.dev/wiki/CodeReviewComments#error-strings)

> The company, people, services and data in this task are fictional.
