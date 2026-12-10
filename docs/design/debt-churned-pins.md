# Churned test pins

A test that restates by hand what the product already knows (the release version, the number of generated agents, the
exact wording of a menu) has to be edited every time the product changes. `auto debt` reports these lines as
`churned-pin` items so a cleanup session can fix the tests that actually cost work.

## Decided

- **Judged by history, not syntax.** A syntax detector cannot tell a brittle pin from a fine local fixture (ADK has
  329 `Len(x, 3)`-style asserts, most of them harmless). Git history can: a line edited again and again with only a
  literal changing is a pin by evidence.
- **One `git log` stream.** `git log --since=<days>.days --no-merges --reverse -M -p -U0` over the test files
  `verifygate.IsTest` knows (Go, TS/JS `.test.`/`.spec.`/`__tests__`, Python `test_*`/`*_test.py`), read line by line.
  Hunk lines are read by the counts in the `@@` header, so a content line starting with `+++` or `---` is never taken
  for a file header.
- **A literal-only edit.** Within a hunk, each removed line is paired with the next added line of the same shape: the
  line, white space collapsed, with string and character literals replaced by `S` and standalone numbers by `N`. A pair
  whose text differs is a literal-only edit. Comment lines are skipped (a number in a comment is prose).
- **A line is followed by its text.** An edit `old → new` continues the line whose newest text was `old`. Following text
  instead of line numbers stays right across branches, whose patches have different bases; a structural edit ends the
  chain, so a line counts only its literal-only edits since its last change in shape. Renames move the chains to the
  new path.
- **Reported:** a line with at least 3 literal-only edits in 90 days (`--churn-min`, `--churn-days`) that the work tree
  still holds, at its current line. The text says how often and the last change, cut to the part that differs:
  `edited 35 times in 90 days, only the literal changed (last: "- 'v0.58.0'" → "- 'v0.59.0'")`.
- **Key without a line:** `churned-pin\x00<file>\x00digest(shape)`, so a row in `.autopus/debt/false-positives.tsv`
  survives the line moving. Churned-pin rows are judged where pins are measured (like orphan rows): a stale or
  reason-less row is reported by `auto debt`, never by the scan, `check` or the Stop hook.
- **Report only.** It runs in `auto debt` (text, `--json`, `--keys`; `--no-churn` skips it), never in `auto debt check`,
  the baseline or the Stop hook: a new pin cannot be judged until it has churned, so there is nothing to ratchet. The
  baseline never records or reports a pin as new.
- **The hint names the fixes:** derive the expected value from its source of truth, assert the kind of error or behaviour
  instead of its wording, or move the whole output to a golden file updated by one command.
- **Settings are flags, not `autopus.yaml`.** There is no debt section, and an older `auto` rejects an unknown key in
  `autopus.yaml`; the defaults fit, and the flags cover a one-off report.

## Measured on ADK (2026-12-10, 90 days)

145 lines in 41 files; the churn pass takes about 2 s (load average around 20), half the orphan pass. The top is the
release coordinates in `internal/companionmanifest` (35 edits each, one per release), then pinned counts
(`assert.Len(t, files, 4, "should generate 4 TOML agent files")`, `assert.Equal(t, 9, surfaces["commands"])`) and
pinned agent names and menu wording. Five items checked against `git log -L` all churned as reported.

## Rejected

- **Following line numbers through the hunks.** Exact for a linear history, wrong as soon as patches from parallel
  branches interleave; text identity needs no base.
- **Key by file and shape only (the prototype).** Every `assert.Equal(t, S, got)` of a file would add up into one line;
  following the text keeps them apart.
- **Golden and `testdata` files.** They are re-recorded by a command, not edited by hand; they are excluded.
- **Blocking new pins.** A pin is debt only once it has churned; blocking at write time would judge every literal.
