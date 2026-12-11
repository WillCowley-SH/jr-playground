#!/usr/bin/env bash
# Runs a go command in every Go module in the repo (tasks and sessions).
#
# Usage: scripts/go-all.sh tidy | test | vet
# Keeps going if one module fails, then lists the failures at the end.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"

case "${1:-}" in
  tidy) cmd=(go mod tidy) ;;
  test) cmd=(go test ./...) ;;
  vet)  cmd=(go vet ./...) ;;
  *) echo "Usage: $0 tidy | test | vet" >&2; exit 1 ;;
esac

failed=()
while IFS= read -r mod; do
  dir=$(dirname "$mod")
  echo "==> $dir: ${cmd[*]}"
  (cd "$dir" && "${cmd[@]}") || failed+=("$dir")
done < <(find tasks sessions -name go.mod -not -path '*/node_modules/*' | sort)

if [ ${#failed[@]} -gt 0 ]; then
  echo
  echo "Failed in:"; printf '  %s\n' "${failed[@]}"
  exit 1
fi
echo; echo "All done."
