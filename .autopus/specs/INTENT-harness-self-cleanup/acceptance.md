<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Worktree with only regenerable QA output is reclaimed
Given an idle harness worktree whose branch is merged, and whose only untracked files are under .autopus/qa/generate/, .autopus/qa/hunt/, .autopus/qa/test-scenarios/candidates/ and .autopus/qa/scenarios/candidates/
When the user runs `auto disk reclaim`
Then the command exits 0
Then the worktree directory no longer exists
Then `git worktree list` no longer lists that worktree

### AC-2: An untracked authored QA intent file keeps the worktree
Given an idle harness worktree whose branch is merged, with an uncommitted file .autopus/qa/test-scenarios/INTENT-login.yaml and regenerable QA output
When the user runs `auto disk reclaim`
Then the worktree directory still exists, and so do .autopus/qa/test-scenarios/INTENT-login.yaml and the regenerable QA output
Then `git worktree list` still lists that worktree

### AC-3: Any other untracked file keeps the worktree
Given an idle harness worktree whose branch is merged, with an untracked file notes.txt at the worktree root
When the user runs `auto disk reclaim`
Then the worktree directory and notes.txt still exist

### AC-4: A modified tracked file keeps the worktree
Given an idle harness worktree whose branch is merged, with an uncommitted change to a tracked file (including a tracked file under .autopus/qa/)
When the user runs `auto disk reclaim`
Then the worktree still exists and the change is still in the file

### AC-5: A clean, fully pushed, unmerged worktree is reclaimed and its branch is kept
Given a clean, idle harness worktree on branch exp-a, which is not merged into the default remote branch and whose tip equals origin/exp-a
When the user runs `auto disk reclaim`
Then the worktree directory no longer exists
Then `git branch --list exp-a` still prints exp-a, at the same commit as before

### AC-6: An unmerged worktree with unpushed commits is kept
Given a clean, idle harness worktree on branch exp-b, which is not merged and has commits that are not on origin/exp-b
When the user runs `auto disk reclaim`
Then the worktree directory still exists and branch exp-b is unchanged

### AC-7: An unmerged worktree whose branch has no remote-tracking branch is kept
Given a clean, idle harness worktree on branch exp-c, which is not merged and has no remote-tracking branch
When the user runs `auto disk reclaim`
Then the worktree directory still exists and branch exp-c is unchanged

### AC-8: A worktree that is not idle is kept
Given a clean harness worktree whose branch tip equals its remote-tracking tip, but which is in use by an active session
When the user runs `auto disk reclaim`
Then the worktree directory still exists

### AC-9: Branch cleanup is a dry run by default
Given local branches merged-1 (merged into the default remote branch), pushed-1 (tip equals origin/pushed-1, not merged) and local-only-1 (has commits that exist on no other ref)
When the user runs `auto disk reclaim --branches`
Then the command exits 0
Then the output lists merged-1 and pushed-1 as branches that would be deleted, and does not list local-only-1
Then `git branch` still lists merged-1, pushed-1 and local-only-1

### AC-10: Branch cleanup with --apply deletes only safe branches
Given the same branches as AC-9
When the user runs `auto disk reclaim --branches --apply`
Then the command exits 0
Then `git branch` no longer lists merged-1 or pushed-1
Then `git branch` still lists local-only-1, at the same commit as before

### AC-11: A branch that is ahead of its remote-tracking branch is never deleted
Given a local branch ahead-1 whose remote-tracking branch origin/ahead-1 is behind it by one commit that no other ref contains, and which is not merged into the default remote branch
When the user runs `auto disk reclaim --branches --apply`
Then `git branch` still lists ahead-1 and the commit is still reachable from it

### AC-12: The current branch is never deleted
Given the current branch is merged into the default remote branch
When the user runs `auto disk reclaim --branches --apply`
Then the current branch still exists and is still checked out
Then the output does not list it as deleted

### AC-13: A branch checked out in any worktree is never deleted
Given branch wt-branch is merged into the default remote branch and is checked out in a linked worktree
When the user runs `auto disk reclaim --branches --apply`
Then `git branch` still lists wt-branch and the linked worktree still has it checked out

### AC-14: Branch cleanup works offline
Given the remote cannot be reached (no network), and local branches like those in AC-9 exist
When the user runs `auto disk reclaim --branches --apply`
Then the command exits 0 with no network error
Then branches are deleted or kept by comparing with the remote-tracking refs already in the repository, as in AC-10

### AC-15: `auto update` refuses when the branch is behind its upstream
Given a git checkout whose current branch is behind its upstream, based on remote-tracking refs that are already fetched
When the user runs `auto update`
Then the command exits with a non-zero code
Then the output says the branch is behind its upstream and tells the user to pull first or use a fresh branch
Then no harness files are written or changed (`git status` is the same as before)

### AC-16: --allow-behind overrides the refusal
Given the same behind checkout as AC-15
When the user runs `auto update --allow-behind`
Then the command exits 0 and writes the harness files

### AC-17: `auto update` proceeds when up to date or only ahead
Given a git checkout whose current branch is level with its upstream, or only ahead of it
When the user runs `auto update`
Then the command exits 0 and writes the harness files

### AC-18: `auto update` uses only refs that are already fetched
Given the remote has new commits that have not been fetched, and the local branch is level with its last-fetched remote-tracking branch
When the user runs `auto update` with no network access
Then the command exits 0, writes the harness files, and does not fail on any network error

### AC-19: `auto update` refuses when the branch has diverged from its upstream
Given the current branch is both ahead of and behind its upstream
When the user runs `auto update`
Then the command exits non-zero with the same pull-first / fresh-branch message as AC-15, and writes no files

### AC-20: `auto update` keeps working where there is no upstream to compare
Given in turn: (a) a directory that is not a git repository, (b) a branch with no upstream, (c) a detached HEAD, (d) a shallow clone
When the user runs `auto update` in each
Then each run exits 0 and writes the harness files without a behind-upstream error

### AC-21: `auto update` keeps working in CI
Given a CI environment where the checkout is behind its upstream
When the user runs `auto update` without --allow-behind
Then the command exits 0 and writes the harness files
