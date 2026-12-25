#!/usr/bin/env bash
# Usage: scripts/agent_pair.sh <branch> "<task>"
# A pi implementer and a read-only pi reviewer, in herdr panes, loop on one PR until the review is clean.
set -euo pipefail

branch=$1 task=$2 rounds=${ROUNDS:-3}
[ "${HERDR_ENV:-}" = 1 ] || { echo "Run this inside herdr." >&2; exit 1; }

repo=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
name=$(echo "${branch##*/}" | tr -c 'a-z0-9\n' '-' | cut -c1-24)
wt=$repo/.worktrees/$name
review=$(mktemp -d)/review.md

git -C "$repo" fetch -q origin master
git -C "$repo" worktree add -q -b "$branch" "$wt" origin/master

split() { herdr pane split --current --direction "$1" --cwd "$wt" --no-focus | jq -r .result.pane.pane_id; }
herdr agent start "impl-$name" --kind pi --pane "$(split right)" -- --approve >/dev/null
herdr agent start "rev-$name" --kind pi --pane "$(split down)" -- --approve --exclude-tools edit,write >/dev/null

herdr agent prompt "impl-$name" "$task

Work only in this worktree, on branch $branch. Verify the change, commit, push and open a PR with gh. Do not merge." --wait >/dev/null

for i in $(seq "$rounds"); do
  echo "Review round $i"
  rm -f "$review"
  herdr agent prompt "rev-$name" "Review the PR of branch $branch against this task: $task
Use gh pr view, gh pr diff and gh pr checks. Do not change the repository.
Write the actionable findings to $review with bash (you have no edit tools). If there are none, its first line must be: No findings." --wait >/dev/null
  first=$(head -1 "$review" 2>/dev/null || true)
  if [[ $first == "No findings"* ]]; then echo "Clean after round $i: $(gh pr view "$branch" --json url -q .url)"; exit 0; fi
  herdr agent prompt "impl-$name" "Fix the review findings in $review. Commit and push." --wait >/dev/null
done
echo "Findings remain after $rounds rounds: $review" >&2
exit 1
