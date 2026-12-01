# Mutation check and hostile environments (`auto verify mutate`, `auto verify hostile`)

Acceptance criteria: `.autopus/specs/INTENT-verify-mutation/`. In three reviews of this harness's own changes the
implementer's tests all passed and the independent reviewer still found 16, 9 and 9 real defects: tests written by
the agent that made a change check that agent's assumptions. Two checks show where they prove nothing, by code, with
no model call.

## Mutation check on changed lines

| Decision | Why |
| --- | --- |
| Report only: survivors never fail the command or block a stop | The user's answer (Q1). An equivalent mutant (one no test can tell apart) is always possible; a block on it would send the agent to write a test for nothing. |
| Only lines the work tree adds or edits are mutated (`verifygate.AddedLinesSince`, the diff walk the debt and credential gates share) | The question is whether the change's tests prove the change, not the project's coverage; unchanged lines would also multiply the cost. |
| Six operators over the Go AST: flip a comparison, negate a non-comparison `if`, swap `&&`/`\|\|`, return the zero value (`*new(T)` for any non-predeclared type), skip `if x != nil { return }` (as `false && (cond)`, which keeps every name used), flip a `0`/`1` literal | These are the edits behind the reviewers' findings (a wrong boundary, an inverted guard, an empty result treated as success, a swallowed error). `*new(T)` is the zero value of every type without type checking; `false && (cond)` compiles where deleting the statement would leave `err` unused. |
| Mutants are applied with `go test -overlay`, never by editing files; mutants that do not compile are counted, not reported | The work tree may hold the user's unsaved work and another process may read it; an overlay is per-process. The overlay key is the directory `go list` reports, so a symlinked checkout resolves the same way `go` does. |
| Only the changed `Test` functions run, in every changed-test package whose `go list -test -deps` reaches the mutated package | The user's answer (Q3): a mutant only the old suite kills says nothing about the new tests. Packages a changed test does not reach are reported as "no changed test proves this change" without running anything (AC-7), and that is never shown as a pass. |
| The changed tests run once unmutated first; if they fail, nothing is judged | A failing baseline would make every mutant look killed. |
| Defaults: 40 mutants, 5 minutes, 2 at once; the cap samples every file, then every line, before a second mutant of anything | Measured on #410 (pkg/debt, 1015 candidate mutants): 40 ran in 34 s at 4 at once under load average 24. Taking the first 40 in file order found 7 survivors, all in the first two files; breadth-first found 15 across 10 files. |
| Same `Mutant`/`Outcome`/verdict types as `pkg/qa/mutate` (exec QA cases), embedded rather than copied | Same concept, different subject: `qa mutate` plants line-level text faults in any language and judges exec scenarios against a copied project; this one plants AST faults on changed Go lines and judges the changed Go tests in place. The debt ratchet refused the parallel types. |
| `autopus:equivalent-mutant <reason>` on the line, or alone on the line above, suppresses that line; a bare marker does not | The reason is the review evidence; a marker without one is a way to silence the check. |
| The Stop hook runs it after the build and tests pass, within what the budget has left (at most 3 minutes), and appends the result to the verification round, whose review instruction tells the reviewer to read those lines first; `--last` keeps it | The survivors are exactly the lines the review should read closest (Q1: shown in the Stop hook result and handed to the reviewer). Off by `verify.mutation.stop: false` or `AUTOPUS_MUTATION_STOP=off`. |

Rejected: running the package's whole test suite per mutant (Q3 answer; and minutes per mutant on this repository);
type-checked mutation via `go/types` (needs a full load per file for little gain: `*new(T)` covers zero values);
other languages now (the intent starts with Go; others print "not supported yet", AC-6).

Measured on ADK, #410's `pkg/debt` diff applied uncommitted on its first parent: 40 of 1015 candidates run, 25 killed,
15 survived, none failed to compile, 34 s. Survivors included `concepts.go:78` returning `*new(Concepts)` and
`orphan.go:48` returning `nil` for a `git ls-files` error, both passing every changed test.

## Hostile environments

| Decision | Why |
| --- | --- |
| Report only; a difference is the exit code or the normalized output | The user's answers (Q2, Q5). Some differences are deliberate (offline), so the person judges. |
| Commands are found by code: a function building a `cobra.Command{Use: ...}` is a command, `AddCommand` gives its path, and it is touched when its constructor or any function it reaches (by name, across module packages) has a changed line; nearest first under a cap of 10 | A change rarely edits the constructor; the run function and its helpers are where behavior changes. Child constructors are not followed, so adding a subcommand does not touch its siblings. `verify.hostile.commands` adds commands a CLI registers another way (package-level `init`), with their own arguments and paths. |
| Seven scenarios: normal, `git clone --depth 1`, a linked worktree of a private clone, a symlinked path (with `PWD` set), `PATH` linking every executable except `gh` and `git-*` extensions, an empty `HOME` (XDG dirs unset), and every proxy variable at a closed loopback port | These are the environments that broke shipped commands: CI's shallow checkout, worktrees, symlinked workspaces, machines without `gh`, clean `HOME`s and sandboxes without network. The worktree hangs off a private clone so the user's repository gets no worktree entry. |
| Read-only arguments only: `--help`, plus `--dry-run`/`--no-record` when the command declares them | The scenarios run in the user's checkout; nothing may write there. |
| Output is normalized by replacing the checkout, scratch, binary and `HOME` paths (and their real paths) and timestamps and durations | Without it every scenario differs by its own path. The unit test drives a command that prints its working directory and must match everywhere, next to one that must differ in a shallow clone. |

On ADK itself the first run found a real difference: `auto update --dry-run` exits 0 in the checkout and 1 through a
symlinked path ("autopus.yaml 부재"), reproduced by hand with `ln -s` and `cd`.

Limits: method calls are resolved by name within a package, so a command reaching changed code only through an
interface method of another package is missed (declare it), and a common method name over-reaches (on this change a new
`register` method put six `disk` commands one call away); that only moves commands up the nearest-first order. Clones hold `HEAD` only, so a command reading an
uncommitted file can differ in the shallow and worktree scenarios for that reason; the report says so. Symlinks to
executables need privileges on Windows, so the no-`gh` scenario is skipped there.
