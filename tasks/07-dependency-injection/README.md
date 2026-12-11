# 07 — Dependency injection

Write code that's **given** what it needs (the database, the email server, the time) instead of
reaching for it. Then you can test it with fakes, see at a glance what it depends on, and swap the
real things in one place.

|            |                                                        |
| ---------- | ------------------------------------------------------ |
| **Level**  | 🟡 Medium                                              |
| **Time**   | About 4 hours, in as many sittings as you like         |
| **Needs**  | The dev container, or Go 1.22+. Tasks 01–05 done first |
| **AI**     | ❌ **None** for this task. Docs and Google are fine    |

## How it works

Work through the parts **in order**. Each one has:

- a ✅ **good** example that runs
- a ❌ **bad** one in the README, and **why** the good one is better
- a **✏️ YOUR TURN** exercise

| Part | You'll learn |
| --- | --- |
| [1 — Spot the dependencies](part-1-spot-the-dependencies/) | What counts as a dependency, and passing it in instead of fetching it |
| [2 — Interfaces at the edge](part-2-interfaces-at-the-edge/) | Small interfaces for the outside world only, defined where they're used |
| [3 — Fakes in tests](part-3-fakes-in-tests/) | Hand-written fakes that record, return data, and fail on purpose |
| [4 — Build once, wire up in `main`](part-4-build-once-wire-in-main/) | A type built by `NewX`, real things built only in `main`, no globals |
| [5 — Put it together](part-5-put-it-together/) | Make untestable code testable, find the bug, review AI "best practice" |

## Get started

```bash
cd tasks/07-dependency-injection
go test ./...
```

Everything should pass. Then open [Part 1](part-1-spot-the-dependencies/).

## The idea in one sentence

**Code below `main` never creates or fetches its own outside things; it's handed them.**

## Where the rules come from

[`soteria-simplicity`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-simplicity/SKILL.md)
("Passing dependencies" and "Over-engineering") and
[`soteria-comments`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-comments/SKILL.md)
(interfaces list what they're implemented by).

## Done?

Work through [`part-5-put-it-together/CHECKLIST.md`](part-5-put-it-together/CHECKLIST.md), then open a
PR from `task/07-dependency-injection/<your-name>`.

## Further reading

- [Go Code Review Comments — Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces): define
  interfaces where they're used
- [Go Proverbs](https://go-proverbs.github.io/): "The bigger the interface, the weaker the abstraction"
- [Dave Cheney — Practical Go: Design](https://dave.cheney.net/practical-go/presentations/qcon-china.html#_design)

> The company, people, services and data in this task are fictional.
