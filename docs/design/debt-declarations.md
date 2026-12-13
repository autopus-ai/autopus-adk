# Declaring debt false positives

`auto debt` finds repeated blocks (`duplicate`), parallel implementations (`parallel`), types and lists written again in
another language (`mirror`) and half-wired code (`orphan`) by heuristics. Some of what it finds is not debt: the same words in unrelated enums, a wire type beside a domain type, a
public SDK that may not import `internal/`. Before this, the only place for such an item was `baseline.json`, where it
stayed forever and a renamed key needed `--force`, which also hid real new debt.

## Decided

- **One file, `.autopus/debt/false-positives.tsv`.** One row per item, four tab-separated columns:
  `key<TAB>location<TAB>other_location<TAB>reason`. An optional first row is the header
  `key	location	other_location	reason`; blank rows and rows starting with `#` are skipped.
- **The key is the item's key, NUL written as `\u0000`** (as `auto debt --json` prints it; `\x00` is accepted too).
  Duplicate and parallel keys already hold no path (content and member or name digests), so a row survives a line
  move and a file move. An orphan's key holds its file, so an orphan row matches on sort and name only
  (`orphan\u0000uncalled-code\u0000<symbol>`, `orphan\u0000uncalled-route\u0000<path>`); a full orphan key copied from
  `--json` is accepted and its file part dropped. Two uncalled routes of one path (or functions of one name) need a
  row each, and the location column picks which row goes with which.
  A route row written with the registered path (`/:id/incidents`) also matches the item once it reports the path
  its group is mounted under (`/api/v1/x/:id/incidents`), after every exact match, so resolving mounts does not make
  today's rows stale.
- **One row stands for one item.** Both sides of a pair of the same shape share a key, so each needs its row, and a
  later third copy is new debt, not covered by the rows (the baseline keeps the same rule for parallel items). A row
  takes the item in its location column's file first, else any item of its key left; the location never has to match,
  so a moved item keeps its row. A second row for an item that has one is stale.
- **The reason is required.** A row without one, with fewer than four columns or with a key of another kind is a
  `bad-declaration` item and declares nothing. A byte-order mark is ignored, and a header row may appear anywhere.
- **Declared items leave the baseline as read.** A baseline still holding a declared key (right after moving items
  from `baseline.json` into rows) is compared without it, so the old place cannot excuse a new edited copy;
  `auto debt baseline` then counts those items as removed.
- **A declared item leaves the report and the baseline.** `auto debt`, `auto debt check` and `auto debt orphans` do not
  show it; `auto debt baseline` drops it as a removed item, so no `--force` is needed.
- **A row that matches nothing is a `bad-declaration` item** at its line ("matches no item; remove the row"), like a
  stale `not:` entry in `concepts.yaml`. Duplicate and parallel rows are judged by the scan, so a stale one blocks
  `auto debt check`, `auto debt baseline` and the Stop hook (which blocks it as the change's own, since the change that
  deleted the code made the row stale). Orphan rows are judged where orphans are measured (`auto debt`,
  `auto debt orphans`) and, like orphans, never block; a malformed orphan row is reported there too.
- **Churned test pins** (`churned-pin`, see `debt-churned-pins.md`) are declared the same way. Their declaration key
  is the line's shape (no file, no line number); the location column binds a row to its file and line, and to another
  file only once its own is gone (a rename). Their rows are judged where pins are measured (`auto debt`), are stale
  only once no line of the shape is left, and, like orphan rows, never block.
- **Mirror items** (`mirror`, a type or list written again in another language, such as a Go type and its TypeScript
  twin) are declared like parallel ones (added 2026-12-12 at the backend's request, which had 123 of them): the key
  holds no path, a row stands for one side, and the scan judges the rows, so a stale mirror row blocks like a stale
  parallel row even though mirror items themselves never block. Two kinds of row are expected: "not a mirror" (two
  enums that share a few words, an SDK call beside an engine call), and a real mirror that a parity test keeps in step.
- **`pinned-by: <test> [why]`** as a mirror row's reason says a parity test keeps a real mirror in step, so a reviewer
  can tell "pinned" from "not a mirror". A product side and its test side are declared, never merged: the test keeps
  its own literal copy, because a test that builds its expected side from the product constant passes when the
  product is wrong (#483). The test is an indexed Rust unit test, a Go test function, found by its declaration
  (`func TestUserParity(`; not `TestUserParityLater`, not a comment naming it), or a quoted test title, found inside
  a matching pair of quotes in a test file (`pinned-by: "user parity"` for `it('user parity', …)`; an apostrophe in
  the title is kept). An unquoted name is a Go test function or a one-word title. A title counts only as the first argument of `it`, `test`, `describe` or a sibling (`it.each(…)`, `test.skip`), so `const role = 'user'` is not a test; a name found as neither is rejected with a hint to quote the title. It must appear in a
  test file the scan reads (Go and TypeScript/JavaScript test files, `verifygate.IsTest`); each file is searched
  for the plain name first, so the exact pattern runs only on the few files that contain it. The prefix is read in any case and spacing (`Pinned by:`).
  A row whose test no test file declares, or that names none, is a `bad-declaration` item, so deleting the parity
  test brings the mirror back. Only mirror rows are checked: other kinds keep any reason, and orphan and
  churned-pin rows stay judged where they are measured.
- **Getting the key:** `auto debt check --keys` prints each new declarable item as a row with an empty reason;
  `auto debt --keys` and `auto debt orphans --keys` print every declarable item (mirrors never block, so their rows come
  from `auto debt --keys`). Copy the row and fill in the reason.

## Why

- The backend already keeps its false positives in this exact file and these columns; reading it as is means no
  conversion and a diff that reviews row by row.
- Keying on the item key, not file:line, is what makes a moved or renamed file keep its declaration; the detectors
  already built those keys to survive moves.
- Blocking on a stale or reason-less row keeps the file honest: a row that outlived its item would silently hide the
  next one with the same key.

## Rejected

- **YAML (`false-positives.yaml`).** More structure than four fields need, and the backend would have to convert its
  file. A TSV row is also what `--keys` can print for copying.
- **Matching by both locations.** Breaks on every move, which is the case the request names.
- **One row per key, covering every item of it.** Simpler to write, but a row then excuses every later copy of the same
  shape, which reopens the hole the parallel ratchet closed ("one known list cannot excuse its own copy").
- **Mirror rows that never block when stale.** Mirror items do not block, but a stale row would hide the next mirror
  of the same shape exactly as a stale parallel row would.
- **Checking that a `pinned-by` test compares the two sides.** Existence is required. The [circular-test report](circular-test.md) flags possible shared sources. Reviewers verify the assertion.
- **A substring match on the first word.** A longer test name or a title containing the words would keep a deleted
  parity test's row valid.
- **Orphan rows by full key.** The key contains the file, so a moved function would lose its row.
- **Judging orphan rows in `auto debt check`.** The check (and the Stop hook) do not measure orphans, which read every
  code file; judging the rows there would report every orphan row as stale.
