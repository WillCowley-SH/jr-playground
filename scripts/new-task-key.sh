#!/usr/bin/env bash
# Creates the git-crypt key for one or more tasks' answers.
#
# Usage: scripts/new-task-key.sh                     (pick from a list)
#        scripts/new-task-key.sh 01-writing-tests 02-writing-go-our-way
#
# For each task it makes a key named after the task, tells git to encrypt
# answers/<task>/ with it, and exports the key to keys/<task>.key
# (git-ignored) so it can be shared with whoever should see the answers.
set -euo pipefail

command -v git-crypt >/dev/null || { echo "git-crypt is not installed. In the dev container: sudo apt-get install -y git-crypt   On a Mac: brew install git-crypt" >&2; exit 1; }
cd "$(git rev-parse --show-toplevel)"

# make_key creates (or re-exports) the key for one task.
make_key() {
  local task=$1

  if [[ ! "$task" =~ ^[0-9]{2}-[a-z0-9-]+$ ]] || [ ! -d "tasks/$task" ]; then
    echo "No task folder called tasks/$task" >&2
    return 1
  fi

  if [ -e ".git/git-crypt/keys/$task" ]; then
    echo "$task: key already exists, exporting it again."
  else
    git-crypt init -k "$task" >/dev/null
    echo "$task: key created."
  fi

  local line="answers/$task/** filter=git-crypt-$task diff=git-crypt-$task"
  grep -qxF "$line" .gitattributes || echo "$line" >> .gitattributes

  mkdir -p "answers/$task" keys
  git-crypt export-key -k "$task" "keys/$task.key"
}

selected=("$@")

if [ ${#selected[@]} -eq 0 ]; then
  tasks=()
  for dir in tasks/*/; do
    tasks+=("$(basename "$dir")")
  done
  [ ${#tasks[@]} -gt 0 ] || { echo "No folders in tasks/ yet." >&2; exit 1; }

  echo "Which tasks? (tasks marked * already have a key)"
  for i in "${!tasks[@]}"; do
    mark=" "
    [ -e ".git/git-crypt/keys/${tasks[$i]}" ] && mark="*"
    printf '  %d) %s %s\n' "$((i + 1))" "${tasks[$i]}" "$mark"
  done
  echo "Type numbers separated by spaces or commas, a range like 2-8, or 'all'."
  read -r -p "Numbers: " answer

  answer=${answer//,/ }
  if [ "$answer" = "all" ]; then
    answer="1-${#tasks[@]}"
  fi

  for part in $answer; do
    if [[ "$part" =~ ^([0-9]+)-([0-9]+)$ ]]; then
      first=${BASH_REMATCH[1]}
      last=${BASH_REMATCH[2]}
    elif [[ "$part" =~ ^[0-9]+$ ]]; then
      first=$part
      last=$part
    else
      echo "Not a number or range: $part" >&2
      exit 1
    fi

    for ((n = first; n <= last; n++)); do
      [ "$n" -ge 1 ] && [ "$n" -le ${#tasks[@]} ] || { echo "Not a number on the list: $n" >&2; exit 1; }
      selected+=("${tasks[$((n - 1))]}")
    done
  done
fi

[ ${#selected[@]} -gt 0 ] || { echo "Nothing picked." >&2; exit 1; }

for task in "${selected[@]}"; do
  make_key "$task"
done

echo
echo "Done. Keys are in keys/ (never commit them)."
echo "Before you commit: git add, then scripts/check-answers.sh"
