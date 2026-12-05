# Harness self-cleanup

Acceptance criteria: `.autopus/specs/INTENT-harness-self-cleanup/`. A user found more than a dozen leftover linked
worktrees and dozens of stale local branches from earlier agent sessions. The automatic `auto disk reclaim` skipped all
of them for three reasons, one decision each.

## 1. Regenerable QA output does not make a worktree dirty

| Decision | Why |
| --- | --- |
| Reclaim treats a worktree whose only dirt is untracked files under `.autopus/qa/generate/`, `.autopus/qa/hunt/`, `.autopus/qa/test-scenarios/candidates/` or `.autopus/qa/scenarios/candidates/` as clean, and deletes exactly those files right before `git worktree remove` | It fixes the worktrees that already exist. Their `.gitignore` is the one of the commit they were cut from, so a new ignore entry never reaches them. |
| Untracked files are listed one by one (`--untracked-files=all`), and every record must be `??` inside one of those directories | A collapsed `?? .autopus/` could hide an authored file. A modified or staged file, or an untracked one anywhere else, keeps the worktree dirty. |
| Authored QA input is not regenerable: an uncommitted `test-scenarios/INTENT-*.yaml`, a promoted scenario, or a journey keeps the worktree | `INTENT-*.yaml` files are committed on purpose as the intent's scenario specs. Candidates are only what `auto qa generate` wrote and `promote` has not moved. |
| The files are deleted through the reclaim's fd-relative remover (re-identified by inode, size and mtime, never through a symlink). A symlink or a file owned by someone else keeps the worktree as dirty. The re-check before removal must find the same file list. | Same guarantees as the regenerable build-output reclaim. A file that appears after the scan stops the removal. |
| `git worktree remove` still runs without `--force` | Git refuses anything that appeared after the deletion. |

Rejected: adding the directories to the managed `.gitignore` block of `auto update`. It cannot help the worktrees
already left behind. It works only once each project re-runs update and commits the block. It also hides hunt findings
and unpromoted candidates from `git status` in the checkout where a person is meant to review them.

## 2. Fully pushed work is finished work

| Decision | Why |
| --- | --- |
| A clean, idle, owned (harness or registered) worktree whose branch tip equals its remote-tracking tip is reclaimed as `pushed_idle`, and the branch is kept. An agent-locked worktree qualifies the same way. | Benchmarks and closed-PR branches never merge. With the tip on the remote, removing the checkout loses no commit. |
| The remote-tracking ref is the branch's configured upstream when that is under `refs/remotes/`, otherwise `refs/remotes/origin/<branch>`. The match must be equal: ahead fails it, and so does no ref at all. | Only refs already in the repository are read, so this works offline. A commit missing from that ref exists nowhere else. |
| Worktrees outside the harness directories that nobody registered still need a merge into the default remote branch | A checkout the user made by hand is not the harness's to judge by push state. |
| Right before removal the remote-tracking ref must still point at HEAD | A `fetch --prune` that dropped it between scan and apply keeps the worktree. |
| `auto disk reclaim --branches` (dry run, `--apply` to act) deletes a local branch merged into origin/HEAD or origin/main, or equal to its remote-tracking tip. It never deletes a branch checked out in any worktree (the current one included), nor main, master, or the branch origin/HEAD names. | These are exactly the branches whose commits exist on another ref. |
| "In use" also covers a branch held by an in-progress rebase or bisect (`rebase-*/head-name`, `rebase-merge/update-refs`, `BISECT_START` in each worktree's git dir). A symbolic branch ref is never selected, and the branch it names is protected. | During a rebase or bisect the worktree lists only a detached HEAD, yet `git branch -D` refuses the branch. Deleting it would strand the conflict resolution. Deleting through a symref deletes its target, which could be the current or the default branch. Both were found by review. |
| The deletion is `git update-ref --no-deref -d refs/heads/<b> <tip>`, then `git config --remove-section branch.<b>`. The rule is re-read first. | A compare-and-swap: a branch that moved after the scan is kept. |
| `--branches` is a separate mode, not part of the automatic Stop-hook reclaim, and refuses `--auto` | Deleting a branch name is visible in a way removing a checkout is not, so a person runs it. |

Rejected: a `gh` lookup for squash-merged PRs. It needs the network and a login, so it fails offline and in other
forges. A squash-merged branch whose tip is still on its remote is caught by the pushed rule anyway. One whose remote
branch was deleted and pruned is kept, the safe side.

## 3. `auto update` refuses a checkout behind its upstream

| Decision | Why |
| --- | --- |
| Before the first write, update runs `git rev-list --left-right --count HEAD...@{upstream}` and refuses when the upstream side is above zero, diverged included. The message says to pull first or to work on a fresh branch, with `--allow-behind` to write anyway. | Files written into a stale checkout cannot be committed on top of the upstream without a merge. |
| Nothing is fetched | The check must work offline and in less than a second. |
| A non-git directory, a branch without upstream, a detached HEAD, or any git failure proceeds as before. A shallow clone is compared like any other checkout, but its ahead count is dropped. | Where there is nothing to compare, the old behavior is the only safe default. |
| CI (`CI` set to anything but empty, 0, false or no) skips the check | The pipeline owns its checkout, and existing pipelines must not start failing. |
| `--plan` does not check. Workspace updates check every target in preflight, before any repository is written, and pass `--allow-behind` down. | A preview writes nothing. A workspace must not stop halfway. |

Rejected: a commit-count threshold such as "more than 100 behind". Any behind count makes generated files that conflict
with the upstream's, and the override is one flag.
