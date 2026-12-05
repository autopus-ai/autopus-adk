<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: An independent review's findings are recorded with a count and a class for each finding
Given a repository where an independent review of a change returns 3 findings in its structured output, with class fields "symlink-following writes", "vacuous checks" and "other"
When the user runs `auto harness metrics`
Then the output lists that change with 3 findings, and its per-class breakdown shows 1 "symlink-following writes", 1 "vacuous checks" and 1 "other"

### AC-2: All checklist classes plus "other" and "unclassified" are shown in the per-class report
Given recorded reviews whose findings cover "symlink-following writes", "overwriting tracked/human files", "misreading external formats", "vacuous checks", "other" and "unclassified"
When the user runs `auto harness metrics`
Then the per-class section shows a separate total for each of the four checklist classes, for "other" and for "unclassified", and these totals add up to the total number of recorded findings

### AC-3: A finding with no class field is counted as "unclassified", never guessed from keywords
Given an independent review whose output includes a finding with no class field, and the finding's text contains the word "symlink"
When the user runs `auto harness metrics`
Then that finding is counted under "unclassified", and the "symlink-following writes" total does not include it

### AC-4: A review with zero findings is recorded as zero
Given an independent review of a change that returns no findings
When the user runs `auto harness metrics`
Then the output lists that change with 0 findings, and the change counts toward the number of reviews used for the per-review average

### AC-5: Findings per review are shown over time
Given recorded reviews for several changes made at different times
When the user runs `auto harness metrics`
Then the output lists each reviewed change in chronological order with its findings count, so the user can see whether findings per review go down

### AC-6: Checklist classes that keep escaping are shown as lint candidates
Given recorded reviews where "misreading external formats" findings appear in more than one change
When the user runs `auto harness metrics`
Then the output shows "misreading external formats" with its total and the number of changes it appeared in, marked as a class that still escapes despite the checklist

### AC-7: Recurring "other" findings are grouped so new checklist items can be spotted
Given recorded reviews containing "other" findings where the reviewer gave the same short label (for example "race in temp file cleanup") on two different changes
When the user runs `auto harness metrics`
Then the output lists "race in temp file cleanup" under "other" with a count of 2, as a candidate for a new checklist item

### AC-8: An honest baseline note is shown while there are fewer than N reviews
Given fewer than 10 independent reviews have been recorded
When the user runs `auto harness metrics`
Then the output shows the counts that exist, plus a note that there are too few reviews for a reliable baseline and how many have been recorded so far

### AC-9: The baseline note goes away once the threshold is reached
Given exactly 10 independent reviews have been recorded
When the user runs `auto harness metrics`
Then the output does not include the too-few-reviews baseline note

### AC-10: Metrics work when nothing has been recorded yet
Given a repository with no recorded reviews and no recorded flakes
When the user runs `auto harness metrics`
Then the command exits with code 0 and shows zero reviews along with the baseline note, without an error

### AC-11: A local test that fails and then passes on a rerun of the same commit is recorded as a flake
Given a commit where, during the Stop hook's verify run, a test fails (for example it takes 1.027s against a 1s limit) and then passes when rerun on the same commit
When the user runs `auto verify flakes`
Then the ledger has an entry for that test with its test id, the commit hash and the measured timing

### AC-12: A test that fails on every run is not recorded as a flake
Given a commit where a test fails in the Stop hook's verify run and fails again when rerun on the same commit
When the user runs `auto verify flakes`
Then the ledger has no flake entry for that test from that commit

### AC-13: A failure followed by a pass on a different commit is not a flake
Given a test that failed on commit A and passed only after a new commit B
When the user runs `auto verify flakes`
Then the ledger has no flake entry for that test from that failure and pass

### AC-14: CI job reruns are recorded when `gh` is available
Given `gh` is installed and signed in, and a CI job for commit C failed on a test and passed when that job was rerun on commit C
When the user runs `auto verify flakes`
Then the ledger has an entry for that test with commit C and its timing, and the entry shows it came from CI

### AC-15: Works offline or without `gh`
Given `gh` is not installed, not signed in, or the network is down
When the user runs `auto verify flakes` or `auto harness metrics`
Then the command exits with code 0, lists the flakes recorded locally, and prints a note that CI reruns were not checked

### AC-16: Only tests that flaked at least twice are listed, with first and last seen
Given test X has 2 recorded flakes (on different dates), and test Y has 1
When the user runs `auto verify flakes`
Then the output lists test X with a flake count of 2 and its first-seen and last-seen dates, and does not list test Y

### AC-17: The flake list also appears in harness metrics
Given test X has 2 recorded flakes
When the user runs `auto harness metrics`
Then the output has a flakes section that lists test X with the same count and first-seen and last-seen dates as `auto verify flakes`

### AC-18: The flake ledger only reports and never quarantines
Given test X is listed as having flaked at least twice
When the Stop hook's verify run next runs and test X fails on every attempt
Then test X still runs and its failure is still reported as a failure, not skipped, hidden or marked quarantined

### AC-19: The ledger is stored in the git directory, not the working tree
Given flakes have been recorded in a repository
When the user runs `git status`
Then no new or changed files from the ledger appear, and the ledger file is inside the repository's git directory
