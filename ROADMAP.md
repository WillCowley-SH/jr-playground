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
| 🟢 **Foundation** | New to the language or the idea. Step-by-step, with lots of explanation |
| 🟡 **Core** | You've done the basics. Less hand-holding, more decisions to make yourself |
| 🔴 **Stretch** | Open-ended. You design it, then defend your choices in review |

## Tasks

| # | Task | Level | Status |
| --- | --- | --- | --- |
| 01 | [Writing tests our way](tasks/01-writing-tests/) | 🟢 | Ready |

## Topic ideas

Not an order. These get picked up as they're needed.

- **Idiomatic Go**: good and bad Go side by side, and why one is better
- **Dependency injection**: pass dependencies in, swap a real provider for a fake
- **Build an API from scratch**: handlers, validation, errors and tests
- **Ship it with a workflow**: test, build and deploy with GitHub Actions
- **Debug a broken workflow**: read the logs, find why it's red (or green but wrong)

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
| Make the key for a new task | `scripts/new-task-key.sh NN-task-name` (or VS Code: **Tasks: Run Task → New task key**) |
| Check nothing in `answers/` is unencrypted, before you push | `scripts/check-answers.sh` |

Keys are exported to `keys/`, which is git-ignored. Share a key through a password manager rather
than Slack or email. git-crypt can't rotate a key: anyone who has had one can still read that task's
history, so only hand a key to someone once it's fine for them to see that task's answers.

## Competencies

Like the sessions, each task maps to the UK Government Digital and Data Profession Capability Framework,
so your PR can go straight into your competency evidence.
