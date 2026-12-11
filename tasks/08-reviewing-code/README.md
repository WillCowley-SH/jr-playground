# 08 — Reviewing code

Learn what to look for when you review a PR, in the right order. Above all: spot code that's been
split into functions, or wrapped in abstractions, when it shouldn't have been. Most of the time,
it shouldn't.

|            |                                                       |
| ---------- | ----------------------------------------------------- |
| **Level**  | 🟢 Easy                                               |
| **Time**   | About 3 hours, in as many sittings as you like        |
| **Needs**  | Tasks 01–05 help a lot. The dev container, or Go 1.22+ |
| **AI**     | ❌ **None** for this task. You're the reviewer        |

## How it works

Most parts give you a pull request (`PR.md`) to review. You write the review in your own PR, the way
you'd write it on GitHub. Part 2 also has real code to fix.

| Part | You'll learn |
| --- | --- |
| [1 — How to review](part-1-how-to-review/) | The order to review in, and how to write a comment someone can act on |
| [2 — Should this be its own function?](part-2-should-this-be-a-function/) | **The big one.** When to fold a function back in, and the few times to keep it |
| [3 — Abstractions that don't earn their place](part-3-abstractions-that-dont-earn-their-place/) | Interfaces, factories, options and generics added "for later" |
| [4 — The rest of the checklist](part-4-the-rest-of-the-checklist/) | One checklist for everything from tasks 01–07, and tests that check nothing |
| [5 — Put it together](part-5-put-it-together/) | Review a tidy-looking AI-assisted PR that refunds every member £0 |

Keep [`REVIEW-CHECKLIST.md`](part-4-the-rest-of-the-checklist/REVIEW-CHECKLIST.md) handy after this
task. Use it on real PRs.

## Get started

```bash
cd tasks/08-reviewing-code
go test ./...
```

Then open [Part 1](part-1-how-to-review/).

## Where the rules come from

Our house rules in Soteria, especially
[`soteria-simplicity`](https://github.com/dentistplan/soteria/blob/main/.claude/skills/soteria-simplicity/SKILL.md).
Each rule ends with "What to raise in review": that's this task.

## Done?

Work through [`part-5-put-it-together/CHECKLIST.md`](part-5-put-it-together/CHECKLIST.md), then open
a PR from `task/08-reviewing-code/<your-name>`.

## Further reading

- [Google Engineering Practices — How to do a code review](https://google.github.io/eng-practices/review/reviewer/)
- [Conventional Comments](https://conventionalcomments.org/): the idea behind labelling comments

> The company, people, services and data in this task are fictional.
