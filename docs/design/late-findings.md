# Faults found before the release, not at it (#500)

Request and acceptance criteria: `.autopus/specs/INTENT-late-findings/`.

Merging several branches of a large Go and Next.js project into one release kept turning up two sorts of late fault:
tests that had not followed a correct product change, and real defects in code nobody had used yet. The harness had
called each of them clean.

| Decision | Why |
| --- | --- |
| `auto impact` follows script imports leniently (tsconfig aliases included; an import it cannot place is left out) to find screens and specs | The strict graph behind `affected` widens to the whole project at the first alias. That is right for "what could break" and useless for "what to run first". |
| A spec is chosen when it or a file it imports changed, when it uses a stale mock, or when a URL in it (or its page objects) matches a changed page or API path | Specs reach a screen through a URL, not an import. |
| Browser steps are listed and never run, in `auto verify --changed` as well (`not_run`) | A suite may need a server or point at a shared environment. |
| A stale mock is an object with most of a response type's older fields and not the one the change added; it warns | Matching is by field names, so it is a lead. Request types, optional fields, objects built with a spread and Go `testdata` are left out. |
| Skipped tests are judged from the run's own `go test -json` events | Only a run knows whether a conditional skip fired. Static reading judges the unconditional ones. |
| A block for a skipped test or a partial copy comes once per session and item; `auto debt check` keeps failing | A stop must end; CI must not forget. |
| Partial copies are found with Go's type checker over the repository's own source, without `go list` or a build | Names alone confuse a copy with a conversion to another type. Two fields taken from one value make a copy; one is a key. |
| Neither check is recorded in the baseline: they judge added lines, and older copies only for a field the change adds | A sample of two repositories had 52 older copies that leave fields out, most on purpose. Asking for a reason on new code is cheap; on all code it is noise. |
| `auto verify red` replaces files with `go test -overlay`, requires the expected phrase from the named test, and checks that a surviving test is built from the replaced file at all | In one round 3 of 10 red tests had failed in their setup. An overlay path go does not recognise would read as "still passes". |
| State owners extend the role registry (`states`, `columns`) | #496 already gave roles one owner, writers and context keys, with a check no baseline can excuse. |
| `auto review check` looks into merges above the newest reviewed commit | A review of the integrated tree already covers the merges below it. |
| Strings, regular expressions and comments are told apart by one scanner (`pkg/jstext`), SQL by a tokenizer | The first version read both with regular expressions; a bug hunt then found 20 inputs it misread. |

Rejected: running the browser specs from the Stop hook; blocking on a stale mock; recording partial copies in the
baseline (it would excuse the next field that gets lost); refusing `git merge` in a hook, since a merge is easy to undo and
the check before the merge to the default branch now sees it.

Known limits: skipped-test runs are read for Go only; Vitest, Jest and Playwright cases are caught when written as
`.skip`. Partial copies are Go only, and a field filled by a helper that receives the new value's address needs the
allow comment. Routes are read from Next.js `app` and `pages` directories. Columns are read from SQL in Go string
literals with an `UPDATE` or an upsert, not `MERGE`. A reviewed branch of 40 or more code lines still makes the integration
branch `grown`: the combined tree wants its own review.
