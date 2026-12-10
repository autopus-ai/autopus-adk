# Harness quality metrics: review findings per checklist class, and a flake ledger

Acceptance criteria: `.autopus/specs/INTENT-harness-quality-metrics/acceptance.md`.

## Decided

### Review findings (does the implementation checklist work?)

- **Source: the transcript the harness observation already reads.** `pkg/harnessfb` parses every
  finished reviewer report (foreground result, background notification, agent message, teammate
  message) for its verdict and file:line findings. A report with a verdict is now also kept as a
  `ReviewResult` (count, per-class counts, "other" labels) and the observation (`auto harness observe`,
  started by the Stop hook) records it as a `review-findings` event in the field-metrics log.
- **Store: the existing field-metrics event log** (`<git common dir>/autopus/metrics/events.jsonl`,
  `pkg/fieldmetrics`). `Event` gained optional fields (`key`, `count`, `classes`, `labels`, `commit`,
  `seconds`, `source`); old lines still parse. An event with a key is counted once (the last one),
  so a transcript read twice does not double a review.
- **Class comes only from the reviewer's tag.** The Stop hook's review instruction asks for
  `class: symlink-write | tracked-overwrite | external-format | vacuous-check | change-detector-test | other(<short label>)`
  on each finding's line. The IDs live on `harnessfb.DefectClasses` next to the checklist text. A
  finding without a tag, or with an unknown one, is `unclassified`.
- **Report: `auto harness metrics`** shows reviews, findings, findings per review, one line per
  review (oldest first, last 20), per-class totals (they add up to the findings), a checklist class
  seen in 2+ reviews as a lint candidate, an "other" label seen in 2+ reviews as a new checklist item
  candidate. Below 10 reviews it prints a baseline note; from 10 it compares the older and newer half.
- **Counted unit is a finished review report**, not a change: repeat reviews of one change are
  separate rows. The verdict is shown so a person can tell them apart.

### Flake ledger

- **Local source: the Stop hook's HEAD check.** When a changed tree fails Go tests, `verifygate`
  already reruns them on a HEAD snapshot with `-count 2`. A test whose HEAD runs both failed and
  passed is flaky on that commit; `ChargedRun.Flaky` carries it and `auto verify stop` records a
  `test-flake` event (test, HEAD commit, failed run's elapsed time). Cached HEAD answers are not new
  sightings and are not recorded. The verdict is unchanged: the failure still blocks.
- **CI source: `auto verify flakes --ci`** reads `gh run list` (now with `attempt`) through the same
  `projctx` gh helper `auto context harvest --ci` uses. A run rerun to success has its earlier
  attempts' `--log-failed` read; a failed run with a passing run of its workflow on the same commit is
  read too. `--- FAIL: TestX (1.03s)` gives the test and time, the next `FAIL <pkg>` line of the same
  job its package. The key `<run>/<attempt>` makes rescans idempotent. Without gh or offline it prints
  a note and lists what is recorded.
- **Report: `auto verify flakes`** (and a section of `auto harness metrics`) lists tests with at least
  `--min` (default 2) sightings, with count, first/last seen, commits, sources and the longest failed
  run. Report only: nothing is skipped or quarantined.

## Why

- One store and one reader: the field-metrics log already lives in the git common directory, is
  shared by worktrees, is never committed, and is what `auto harness metrics` reads. A second log
  would be the duplicate role the capability-debt rule exists to stop.
- A keyword classifier would count the very words the checklist teaches, inflating its own classes.
  "unclassified" shows how much of the data is untagged instead of hiding it.
- The HEAD check is the only place the Stop hook runs the same commit twice; a blocked tree is never
  rerun unchanged (`lastBlock`), so "same tree failed then passed" never occurs locally.
- CI reruns are where load-sensitive tests show up (the 1.03s case is run 46649701076, attempt 1).

## Rejected

- **Guessing classes from finding text.** Inflates numbers; see above.
- **A per-change aggregate.** A change boundary is not in the event log; per-review rows plus the
  verdict let a person read it without a second model of changes.
- **Recording a flake when the tree fails and HEAD passes.** Different trees: that is the change's
  failure, not a flake (AC-13).
- **Scanning CI on every `auto harness metrics`.** It needs the network and up to 20 log downloads;
  CI is read only when asked with `--ci`.
- **Auto-quarantine.** Out of scope by request; a flaky failure still blocks the stop.
- **Backfilling reviews from old session records.** They keep only a capped, area-bucketed findings
  list without review boundaries; counting them would be a different measure than the new one.
