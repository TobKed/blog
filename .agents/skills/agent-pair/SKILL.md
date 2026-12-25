---
name: agent-pair
description: Use when the user asks to run an implementer and a reviewer agent on one task or PR in herdr panes, with Claude Code or pi, and to supervise them until the PR is clean.
---

# Agent Pair

You are the supervisor. An implementer agent does the task and opens a PR. A reviewer agent reviews it. You start them in herdr panes, pass the review findings to the implementer, and check the result yourself. One task = one PR = one implementer + one reviewer.

Run this only inside herdr (`test "$HERDR_ENV" = 1`). Use the `herdr` skill if it is available. Run `herdr agent` for the installed syntax.

## 1. Prepare

- Agree on the task, the branch name (for example `feat/x`) and the kind of each agent with the user, for example `/agent-pair implementer=pi reviewer=claude <task>`. Each kind is `claude` or `pi`. Default for each role: the kind that you are.
- For an important change, recommend a different kind for the reviewer. A different model finds different problems.
- Create a worktree from an up-to-date `master`. Copy the local Claude settings, because `git worktree add` does not copy untracked files:

  ```bash
  root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
  git fetch -q origin master
  git worktree add -b feat/x "$root/.worktrees/x" origin/master
  [ -f "$root/.claude/settings.local.json" ] && cp "$root/.claude/settings.local.json" "$root/.worktrees/x/.claude/"
  ```

## 2. Start the agents

Split from your own pane, keep your focus, and start each agent in the worktree. Shell variables do not persist between tool calls, so run the split and the start commands in one call:

```bash
root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
impl=$(herdr pane split --current --direction right --cwd "$root/.worktrees/x" --no-focus | jq -r .result.pane.pane_id)
rev=$(herdr pane split --current --direction down --cwd "$root/.worktrees/x" --no-focus | jq -r .result.pane.pane_id)
echo "impl=$impl rev=$rev"
```

| Kind | Implementer | Reviewer (no edit tools) |
|---|---|---|
| pi | `herdr agent start impl-x --kind pi --pane $impl -- --approve` | `herdr agent start rev-x --kind pi --pane $rev -- --approve --exclude-tools edit,write` |
| claude | `herdr agent start impl-x --kind claude --pane $impl -- --permission-mode auto` | `herdr agent start rev-x --kind claude --pane $rev -- --permission-mode auto --disallowedTools Edit,Write,NotebookEdit` |

Use the row of the kind that you chose for each role.

- pi asks no permission. A role that runs pi can run any command with the user's credentials.
- The reviewer keeps `bash`. Only its prompt stops changes to the repository.
- Claude stops at the `ask` rules in `.claude/settings.local.json` for `git commit`, `git merge` and `git push`. Only the user can answer these prompts. Tell the user when a pane is `blocked` on one.

## 3. Implement

```bash
herdr agent prompt impl-x "<task>

Work only in this worktree, on branch feat/x. Follow AGENTS.md. Verify the change, commit, push and open a PR with gh. Do not merge. Reply with the PR URL and what you verified." --wait
```

## 4. Review loop (at most 3 rounds)

1. Run `rm -f /tmp/review-x.md`. Then send the review:

   ```bash
   herdr agent prompt rev-x "Review the PR of branch feat/x against this task: <task>
   Use gh pr view, gh pr diff and gh pr checks. Do not change the repository.
   Write the actionable findings with bash to /tmp/review-x.md, each marked 'must fix' or 'minor'. If there are none, the first line must be: No findings." --wait
   ```

2. Make sure that `/tmp/review-x.md` exists, then read it. Use a file because a pane keeps only a short history.
3. If there are findings, send the real ones to the implementer: "Fix these findings: … Commit and push." `--wait`. Then repeat from step 1.

After 3 rounds, stop and report the open findings to the user.

An agent turn can take more than 10 minutes, longer than the limit of your shell tool. Set the timeout of your shell tool to its maximum (600000 ms in Claude Code). Add `--timeout 540000` to each `--wait` command. If it times out, run `herdr agent wait <name> --timeout 540000` again until it returns a state.

After each `--wait`, check the state with `herdr agent get <name>`. If it is `blocked`, read the pane (`herdr agent read <name> --source visible`) before you send more input. Do not answer an approval prompt for the user.

## 5. Check the result yourself

Do not accept "No findings." without a check. Read `gh pr diff`, confirm the claims in the PR description, and read `gh pr checks` and the CI log. Send real problems back (step 4).

Then report to the user: the PR URL, the number of rounds, what you checked, and the cost if the panes show it.

## 6. Merge and clean up (only when the user asks)

1. Wait for the PR checks. Merge with `gh pr merge <n> --squash`.
2. Wait for the `master` CI: `gh run list --branch master --commit "$(gh pr view <n> --json mergeCommit -q .mergeCommit.oid)"`, then run `gh run watch <id> --exit-status` for each run.
3. Close the agents and the panes that you created: `herdr pane close <pane>` with the pane IDs from step 2.
4. Remove the worktree and the branch, and update `master`:

   ```bash
   root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
   git worktree remove "$root/.worktrees/x"
   git branch -D feat/x    # a squash merge needs -D; first check that master has the content
   git -C "$root" pull --ff-only origin master
   ```
