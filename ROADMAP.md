# Playground roadmap

Small, self-paced tasks that sit alongside the group sessions in [`sessions/`](sessions/).
Each task asks you to build or fix something **in a specific way**, and explains **why** it's done
that way, so you learn the habit along with the code.

## Getting set up

Open the repo in VS Code and choose **Reopen in Container** (you need Docker running).
You get the same Go setup as Soteria, plus Node and git-crypt, with nothing to install yourself.

## How a task works

Every task lives in `tasks/NN-short-name/` and has:

| File | What's in it |
| --- | --- |
| `README.md` | The goal, the rules ("write it like this"), and **why** we do it that way |
| Code | A small, made-up service to work on, with a worked example to copy the shape from |
| `CHECKLIST.md` | What "done" looks like — tick it off before you ask for review |
| `REVIEW.md` | Some AI-written code to review **without** AI |

When you're done, open a PR on a branch called `task/NN-short-name/<your-name>`.
Someone else in the squad reviews it.

## Levels

Each task is marked with a level. Start wherever feels right. There's no ranking.

| Level | Means |
| --- | --- |
| 🟢 **Easy** | New to the language or the idea. Step-by-step, with lots of explanation |
| 🟡 **Medium** | You've done the basics. Less hand-holding, more decisions to make yourself |
| 🔴 **Advanced** | Open-ended. You design it, then defend your choices in review |

## Tasks

Grouped by level. Within a level, do them in any order.

### 🟢 Easy

| # | Task | You'll learn to… | Status |
| --- | --- | --- | --- |
| 01 | [Writing tests our way](tasks/01-writing-tests/) | Write readable tests: naming, Arrange/Act/Assert, subtests, tables, setup helpers, errors | Ready |
| 02 | [Writing Go our way](tasks/02-writing-go-our-way/) | Name things clearly, avoid magic strings and numbers, use early returns and named booleans | Ready |
| 03 | [Methods and comments](tasks/03-methods-and-comments/) | Choose public or private, and write a method's doc comment so it says why | Ready |
| 04 | [Pointers and values](tasks/04-pointers-and-values/) | Decide when to pass a pointer and when to copy a value, and why | Ready |
| 05 | [Errors](tasks/05-errors/) | Add context, check errors by what they are, handle each one once, never swallow one | Ready |
| 08 | [Reviewing code](tasks/08-reviewing-code/) | Review a PR in the right order, and spot code split into functions or abstractions it doesn't need | Ready |

### 🟡 Medium

| # | Task | You'll learn to… | Status |
| --- | --- | --- | --- |
| 06 | [Code that reads as a story](tasks/06-code-that-reads-as-a-story/) | Refactor tangled code so the main flow reads top to bottom, with tests as a safety net | Ready |
| 07 | [Dependency injection](tasks/07-dependency-injection/) | Build a type once with what it needs, and swap the outside world for a fake in tests | Ready |

### 🔴 Advanced

Later: build an API from scratch, ship it with a workflow, debug a broken workflow, debug with
breakpoints.

### Running through every task: read before you trust

AI tools are useful, but you're the one who signs off the code. Every task has at least one
**"review this"** part: a piece of AI-written code to read, question and fix **without** asking AI.
The goal is to be able to say *why* something is wrong, not just *that* it is.

Some tasks also have a **"no AI"** rule for the main build. The README says which ones.

## Answers

Reviewer notes and answers live in `answers/NN-task-name/`. Each task's folder is
**encrypted with its own key** ([git-crypt](https://github.com/AGWA/git-crypt)), so it shows as
scrambled until you unlock it, and a key only opens that one task.

Finished a task and been given its key?

Put it in `keys/` (git-ignored) and run:

```bash
git-crypt unlock keys/NN-task-name.key
```

The dev container already has git-crypt. Outside it, install it first with `brew install git-crypt`.

### For whoever manages the keys

| To… | Run |
| --- | --- |
| Make the key for a new task | `scripts/new-task-key.sh NN-task-name` (or VS Code: **Tasks: Run Task → New task key**, which lets you pick several, a range like `2-8`, or `all`) |
| Check nothing in `answers/` is unencrypted, before you push | `scripts/check-answers.sh` |

Keys are exported to `keys/`, which is git-ignored. Share a key through a password manager rather
than Slack or email. git-crypt can't rotate a key: anyone who has had one can still read that task's
history, so only hand a key to someone once it's fine for them to see that task's answers.

## Competencies

Like the sessions, each task maps to the UK Government Digital and Data Profession Capability Framework,
so your PR can go straight into your competency evidence.
