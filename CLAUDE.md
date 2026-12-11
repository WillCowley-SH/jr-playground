# Claude instructions

This repo holds learning material for the squad: Megan's group sessions in `sessions/`
and self-paced tasks in `tasks/` (see `ROADMAP.md`). Everything in it is read by juniors.

## Git: never commit locally

Never stage, commit, push or open pull requests. Leave all changes unstaged for the user to
review. A PreToolUse hook (`.claude/hooks/block-git-commit.py`) enforces this, except in
Claude Code on the web (`CLAUDE_CODE_REMOTE=true`).

## Nothing personal in the repo

The user may talk about the people they manage while planning tasks. None of that goes in the
repo: no names, no opinions about anyone's ability, no "this task is for X". Tasks are tagged by
level (Easy, Medium, Advanced), never by person.

## Making a new task

1. Folder: `tasks/NN-short-name/`, next free number.
2. Split the task into parts, one folder each (`part-1-short-name/` …), done in order. One Go
   module for the whole task (Go 1.22, testify). Each part has:
   - a small piece of made-up BrightCare code
   - a ✅ good example that runs
   - `README.md`: the code in a line or two, the good example, a ❌ bad example as a code block
     (never as a file that compiles), **why** the good one is better, and a short "Your turn"
     exercise
   The last part puts it together with no worked example, usually with one planted bug, plus a
   `REVIEW.md` (AI-written code to review without AI) and a `CHECKLIST.md`.
   The task's own `README.md` has level, time, whether AI is allowed, and a table of the parts.
   Keep it small; don't over-engineer.
3. Add a row to the Tasks table in `ROADMAP.md`.
4. Answers (see below).
5. Run `scripts/go-all.sh vet` and `scripts/go-all.sh test`. The only test failure should be the
   planted bug, and only once tests for it exist.

`tasks/01-writing-tests/` is the reference for shape and tone. Answers to every part's
exercise go in that task's encrypted `answers/` folder.

## Answers are encrypted, one key per task

Answers and reviewer notes go in `answers/NN-short-name/`, never in `tasks/`.

- Before writing anything there, check `.gitattributes` has a line for that task. If not, ask the
  user to run the VS Code task **New task key** (`scripts/new-task-key.sh NN-short-name`) first.
  Without it the answers would be pushed as plain text.
- After writing, run `scripts/check-answers.sh` once the files are staged by the user.
- Never read, print or move anything in `keys/`.

## Go code

All Go here follows Soteria's house rules, copied into this repo's skills: `soteria-tests`,
`soteria-comments` and `soteria-simplicity`. Load the relevant ones before writing or reviewing
Go. Tasks teach these rules, so the code in a task must follow them exactly (except code that is
deliberately bad for a review exercise).

One-letter names are not allowed anywhere, in code or tests: `policy`, not `p`; `testCase`, not
`tt`. The only exception is `t *testing.T`.

Comments say **why**, not what: the business reason something is there. Only explain what the
code does when it's genuinely complicated. Doc comments still start with the name (the linter
needs it), but keep that part short and spend the words on why.

No functions that only wrap one call or one line. A well-named variable at the point of use beats a
tiny helper the reader has to jump to. Extract a function only when it has a real job of its own.

## Writing style

Plain UK English, short sentences, written for someone new to the job. Explain why, not just what.
