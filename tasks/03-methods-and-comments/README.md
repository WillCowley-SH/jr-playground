# 03 — Methods and comments

Decide what's public and what's private, when something should be a method, and how to write the
comments that other people will actually read.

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
- a **✏️ YOUR TURN** exercise in `exercise.go`, with tests that must keep passing

| Part | You'll learn |
| --- | --- |
| [1 — Public or private?](part-1-public-private/) | What a capital letter means, and why you start private |
| [2 — Methods or functions?](part-2-methods/) | When something belongs on a type, receiver names, no getters |
| [3 — Doc comments](part-3-doc-comments/) | The comment above a function: name first, why, parameters, returns |
| [4 — Comments in code](part-4-comments-in-code/) | Why not what, where rules come from, `TODO`s with a ticket |
| [5 — Put it together](part-5-put-it-together/) | Clean up a messy package, find the bug it hides, review AI-written code |

## Get started

```bash
cd tasks/03-methods-and-comments
go test ./...
```

Everything should pass. Then open [Part 1](part-1-public-private/).

## Where the rules come from

Our house rules in Soteria: [`soteria-comments`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-comments/SKILL.md)
and [`soteria-simplicity`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-simplicity/SKILL.md).

## Done?

Work through [`part-5-put-it-together/CHECKLIST.md`](part-5-put-it-together/CHECKLIST.md), then open
a PR from `task/03-methods-and-comments/<your-name>`.

## Further reading

- [Go Doc Comments](https://go.dev/doc/comment): the official guide, including doc links
- [Effective Go — Methods](https://go.dev/doc/effective_go#methods)
- [Go Code Review Comments — Receiver Names](https://go.dev/wiki/CodeReviewComments#receiver-names)
  (note: we use full words, not the one or two letters it suggests)

> The company, people, services and data in this task are fictional.
