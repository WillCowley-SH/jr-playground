# 06 — Code that reads as a story

Take a job that works but is hard to follow, and refactor it step by step until the main flow reads
top to bottom. Use the tests as your safety net. Then find the bugs the old shape was hiding.

|            |                                                       |
| ---------- | ----------------------------------------------------- |
| **Level**  | 🟡 Medium                                             |
| **Time**   | About 4 hours, in as many sittings as you like        |
| **Needs**  | The dev container, or Go 1.22+. Tasks 01–05 done first |
| **AI**     | ❌ **None** for this task. Docs and Google are fine   |

## How it works

This task is different from tasks 01–05. There's **one** piece of code,
[`retryjob/`](retryjob/), and each part is a step in refactoring it. The part folders just hold the
README for that step.

| Part | You'll learn |
| --- | --- |
| [1 — Read it first](part-1-read-it/) | Count the hops, tell the story, and spot the hidden rules before changing anything |
| [2 — Merge the pass-throughs](part-2-merge-pass-throughs/) | Bring the loop back to the function that owns the job |
| [3 — Build it once](part-3-build-once/) | A type built once, with methods, instead of passing everything down |
| [4 — Say what you mean](part-4-say-what-you-mean/) | `found` instead of `-1`, named modes, honest names, files split by concern |
| [5 — The bug it was hiding](part-5-the-bug-it-was-hiding/) | Find the bugs, and review an AI "refactor" that goes the wrong way |

### The rules for refactoring

- **Small steps.** One change, run the tests, next change.
- **Behaviour doesn't change** in Parts 2–4. Only the shape does. (Part 5 is where you fix bugs.)
- **Tests check what, not how.** If you change how the job is built, update how the tests build it,
  never what they check.
- **Commit after each part**, so your PR shows the journey.

## Get started

```bash
cd tasks/06-code-that-reads-as-a-story
go test ./...
```

Everything should pass. Then open [Part 1](part-1-read-it/).

## Where the rules come from

[`soteria-simplicity`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-simplicity/SKILL.md),
especially "Does it read as a story?". This task is modelled on a real refactor of one of our jobs.

## Done?

Work through [`part-5-the-bug-it-was-hiding/CHECKLIST.md`](part-5-the-bug-it-was-hiding/CHECKLIST.md),
then open a PR from `task/06-code-that-reads-as-a-story/<your-name>`.

## Further reading

- [Martin Fowler — Refactoring](https://refactoring.com/catalog/): especially *Inline Function* and
  *Extract Function*, which are the two moves you'll use most
- [Go Proverbs](https://go-proverbs.github.io/): "A little copying is better than a little dependency"

> The company, people, services and data in this task are fictional.
