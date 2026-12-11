#!/usr/bin/env bash
# Creates the git-crypt key for one task's answers.
#
# Usage: scripts/new-task-key.sh               (pick from a list)
#        scripts/new-task-key.sh 01-writing-tests
#
# It makes a key named after the task, tells git to encrypt
# answers/<task>/ with it, and exports the key to keys/<task>.key
# (git-ignored) so it can be shared with whoever should see the answers.
set -euo pipefail

command -v git-crypt >/dev/null || { echo "git-crypt is not installed. In the dev container: sudo apt-get install -y git-crypt   On a Mac: brew install git-crypt" >&2; exit 1; }
cd "$(git rev-parse --show-toplevel)"

task="${1:-}"
if [ -z "$task" ]; then
  tasks=()
  for dir in tasks/*/; do
    tasks+=("$(basename "$dir")")
  done
  [ ${#tasks[@]} -gt 0 ] || { echo "No folders in tasks/ yet." >&2; exit 1; }

  echo "Which task? (tasks marked * already have a key)"
  for i in "${!tasks[@]}"; do
    mark=" "
    [ -e ".git/git-crypt/keys/${tasks[$i]}" ] && mark="*"
    printf '  %d) %s %s\n' "$((i + 1))" "${tasks[$i]}" "$mark"
  done
  read -r -p "Number: " n
  [[ "$n" =~ ^[0-9]+$ ]] && [ "$n" -ge 1 ] && [ "$n" -le ${#tasks[@]} ] || { echo "Not a number on the list." >&2; exit 1; }
  task="${tasks[$((n - 1))]}"
fi

if [[ ! "$task" =~ ^[0-9]{2}-[a-z0-9-]+$ ]] || [ ! -d "tasks/$task" ]; then
  echo "No task folder called tasks/$task" >&2
  exit 1
fi

if [ -e ".git/git-crypt/keys/$task" ]; then
  echo "A key for $task already exists. Exporting it again." >&2
else
  git-crypt init -k "$task"
fi

line="answers/$task/** filter=git-crypt-$task diff=git-crypt-$task"
grep -qxF "$line" .gitattributes || echo "$line" >> .gitattributes

mkdir -p "answers/$task" keys
git-crypt export-key -k "$task" "keys/$task.key"

echo "Done."
echo "  Answers go in: answers/$task/"
echo "  Key to share:  keys/$task.key  (never commit it)"
echo "  Before you commit: git add, then scripts/check-answers.sh"
