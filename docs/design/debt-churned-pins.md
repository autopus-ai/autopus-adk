# Churned test pins

A test that restates by hand what the product already knows (the release version, the number of generated agents, the
exact wording of a menu) has to be edited every time the product changes. `auto debt` reports these lines as
`churned-pin` items so a cleanup session can fix the tests that actually cost work.

## Decided

- **Judged by history, not syntax.** A syntax detector cannot tell a brittle pin from a fine local fixture (ADK has
  329 `Len(x, 3)`-style asserts, most of them harmless). Git history can: a line edited again and again with only a
  literal changing is a pin by evidence.
- **One `git log` stream.** `git log --since=@<unix> --no-merges --reverse -M -p -U0` over the test files
  `verifygate.IsTest` knows (Go, TS/JS `.test.`/`.spec.`/`__tests__`, Python `test_*`/`*_test.py` at any depth), read
  line by line. Hunk lines are read by the counts in the `@@` header, so a content line starting with `+++` or `---` is
  never taken for a file header. The window start is computed in Go; a window reaching past the epoch reads all
  history (git wraps a huge relative date into an empty range, which reads as "nothing churned").
- **Pinned against git configuration.** `--src-prefix=a/ --dst-prefix=b/ --inter-hunk-context=0 --no-color
  --no-ext-diff --no-textconv`, `GIT_DIFF_OPTS` dropped from the environment, and context lines inside a hunk (counted
  on both sides) end a run, so `diff.noprefix`, `diff.dstPrefix`, `diff.mnemonicPrefix`, `diff.interHunkContext`,
  `diff.suppressBlankEmpty` and `GIT_DIFF_OPTS=-u3` give the same items. A path with a space (git ends it with a tab)
  is read whole.
- **A literal-only edit.** Within a run of a hunk, each removed line is paired with the next added line of the same
  shape (an index per shape, not a scan per pair): the line's code, white space collapsed and a trailing comment cut
  off, with string and character literals replaced by `S` and numbers (`3`, `2.5`, `0x1F`, `1e-3`, `1_000`) by `N`.
  The expressions of a TS/JS template (`${expr}`) and a Python f-string (`{expr}`) stay in the shape: they are code.
  A pair whose code differs is a literal-only edit; one that differs only in white space or in a comment is no edit.
  Comment-only lines are skipped; `*p = 3` is code, `* text` a block comment's continuation.
- **A line is followed by its text.** An edit `old → new` continues a line whose newest text was `old`. Following text
  instead of line numbers stays right across branches, whose patches have different bases. Several lines of one text
  are kept apart, and an edit continues the one whose last known line number is nearest (the hunk header gives it), so
  two identical assertions bumped together are two pins. A removed line left unpaired (deleted, or changed in shape)
  ends its line's history, and so does deleting the file: the same text later starts from zero. Renames move the
  lines to the new path.
- **Reported:** a line with at least 3 literal-only edits in 90 days (`--churn-min`, `--churn-days`, each at least 1)
  that the work tree still holds, at its current line (identical lines each at their own). The text says how often and the last change, cut to the part that differs:
  `edited 35 times in 90 days, only the literal changed (last: "- 'v0.58.0'" → "- 'v0.59.0'")`.
- **Declaring a pin.** The item key is `churned-pin\x00<file>\x00digest(shape)`; the declaration key drops the file
  (`churned-pin\x00digest(shape)`, the full key is accepted too), like an orphan's. The location column binds the row:
  the item at its file and line first, then one in its file, and only when that file no longer exists (renamed or
  moved) an item of the key in another file, so a row follows a rename but never takes another file's line of the same
  shape. A row that takes no item is stale only once no line of its shape is left in its file (or, for a gone file, in
  the files the history moved the line to): a pin that fell under the threshold keeps its row. Churned-pin rows are
  judged where pins are measured (like orphan rows): a stale or reason-less row is reported by `auto debt`, never by
  the scan, `check` or the Stop hook.
- **Report only.** It runs in `auto debt` (text, `--json`, `--keys`; `--no-churn` skips it), never in `auto debt check`,
  the baseline or the Stop hook: a new pin cannot be judged until it has churned, so there is nothing to ratchet. The
  baseline never records or reports a pin as new.
- **The hint names the fixes:** derive the expected value from its source of truth, assert the kind of error or behaviour
  instead of its wording, or move the whole output to a golden file updated by one command.
- **Settings are flags, not `autopus.yaml`.** There is no debt section, and an older `auto` rejects an unknown key in
  `autopus.yaml`; the defaults fit, and the flags cover a one-off report.

## Measured on ADK (2026-12-10, 90 days)

154 lines in 43 files; the churn pass takes about 2.1 s (load average around 20), under the orphan pass (about 2.8 s).
Identical lines are now reported apart: `pkg/config/quality_preset_history_test.go` lines 116, 118, 121, 136, 139, 141
are all reported with the counts `git log -L` shows, except line 139 (4 against 3: among identical texts the nearest
line is a guess, as lines move between edits). The top is the
release coordinates in `internal/companionmanifest` (35 edits each, one per release), then pinned counts
(`assert.Len(t, files, 4, "should generate 4 TOML agent files")`, `assert.Equal(t, 9, surfaces["commands"])`) and
pinned agent names and menu wording. Five items checked against `git log -L` all churned as reported.

## Rejected

- **Following line numbers through the hunks.** Exact for a linear history, wrong as soon as patches from parallel
  branches interleave; text identity needs no base.
- **Key by file and shape only (the prototype).** Every `assert.Equal(t, S, got)` of a file would add up into one line;
  following the text keeps them apart.
- **Golden, snapshot and `testdata` files.** They are re-recorded by a command, not edited by hand; `testdata/`,
  `__snapshots__/` and `*.snap` are excluded.
- **Blocking new pins.** A pin is debt only once it has churned; blocking at write time would judge every literal.
