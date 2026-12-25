# Technical debt (`auto debt`)

Debt is measured as items code can count, so a change that adds one is caught the same way every time; a committed
baseline records what a project already carries, and only items it lacks are new. Moved from
[harness-feedback.md](harness-feedback.md).

## Ratchet

Acceptance criteria: `.autopus/specs/INTENT-debt-ratchet/`. Agents keep adding code; the user asked for debt to be
removed continuously, by a ratchet plus a weekly cleanup.

| Decision | Why |
| --- | --- |
| Debt is three item kinds code can count in any language: untracked markers, files near the size limit, repeated code runs | A count is the same every time; a model judging "debt" is not. Dead code is left to each language's linter (golangci `unused` here). |
| Markers are identified by their text and counted; a duplicate is known when its windows are a subset of a baseline duplicate's or it spans the same files | Moving a line or a file must not make debt new, nor may editing one copy or extracting part of a run (the cleanup flow would otherwise need `--force`); deleting one marker and adding another must still count. |
| A committed baseline; a rewrite refuses new items without `--force` | The baseline only shrinks on its own, and a deliberate addition shows up in review as a baseline diff. |
| The Stop hook blocks only for items in the files the change touched; debt elsewhere warns that the baseline is stale | Review of #392: a baseline is stale between cleanups, and blocking every session for a teammate's merge sends agents to unrelated files. |
| A block repeats only for an item not blocked before in the session, at most twice, on its own counter; it waits while a background agent edits | Removing one of two blocked items must not block again (AC-11), and debt must not use up the build failures' block budget. |
| Imports, `vendor/`-style directories and files over 2 MiB are left out | Import lists repeat in every file; third-party code is not the project's debt; one bundle file blew the time budget. |
| A per-file index keyed by size and mtime, 64-bit window hashes, and a 0.8 s budget per stop | A full scan took 10 s on this repository and 15 s on a large monorepo; with the index a stop takes 0.13 s and 0.3 s. A first scan finishes over several stops and does not block until then. |
| Weekly cleanup is a command that orders items by lines involved, not a scheduler | Every project schedules differently (CI cron, a Claude Code routine); the instruction and the baseline update are what ADK owns. |

Limits: the duplicate measure compares normalized lines, so renamed copies are not found. The hook sees the change
against `HEAD`, so debt committed within the turn is caught only by `auto debt check` in CI. Near-limit is measured
only where `architecture.max_file_lines` is declared (an undeclared ceiling is advisory). The diff walk shared with the
credential gate reads lines of any length; a scanner stopped at a 1 MiB line used to drop every later file.

## Repeated decisions (kind `duplicate-rule`)

A shared Go syntax tree feeds the record, circular-test and predicate checks. The predicate check catches short
copies such as `return qty >= 5 && qty < 20` in two functions of the same package directory. It preserves
parameter types, operand order, literal values and grouping, and ignores whitespace, comments and parameter
names. It requires two or more comparisons in a function returning a single unnamed `bool`. It accepts simple
`if` and `return` statements over named parameters and literals. Methods, generics, calls, local assignments,
package variables, dot imports and files with explicit build constraints are outside this check. It does not
infer whether different code implements equivalent business rules.

Python, TypeScript and Rust share a narrower expression check. It groups top-level functions with different
names in one directory and one language. A function must have at least two comparisons, use a parameter and
contain a single return expression on one line. Parameter names are replaced by their positions. Types, operators,
literal spellings and parentheses must agree. Code inside comments, strings and nested blocks is excluded.

| Source | Supported forms |
| --- | --- |
| `.py` | Plain `def`, with untyped or scalar parameters and an optional `-> bool`. Both `2 <= n < 15` and `n >= 2 and n < 15` are recognized, as separate expressions. |
| `.ts` | Named functions and `const` arrow functions with primitive parameter annotations and optional `: boolean`. A newline immediately after `return` is never joined to the following expression. |
| `.rs` | Free `fn` returning `bool` with primitive parameters, using an expression or explicit return. Attributed functions and detected test modules are skipped. |

This check does not execute the source. Calls, field access, assignments, complex signatures, JSX and
multi-line expressions fall outside its grammar. It does not compare implementations across languages.

With the debt gate enabled and indexed, a new group or an additional copy blocks `auto debt check` and the
Stop hook for the touched change. Baseline version 5 records Go group sizes and version 6 adds the other
languages. Existing Go keys and exception rows keep their meaning. Older baselines use added lines
relative to the merge base or `--base <ref>` in CI and relative to HEAD in the Stop hook. Without a usable
base, CI warns and skips unmeasured kinds. Run `auto debt baseline --base <ref>` to migrate after review.

Move the decision to one owner and run the same case through every caller. If separate contracts intentionally
agree today, copy the row from `auto debt check --keys` into `.autopus/debt/false-positives.tsv` and explain
the distinction in the last column. The exception covers only that predicate and set of function names.

## Parallel implementations (kind `parallel`)

Acceptance criteria: `.autopus/specs/INTENT-debt-parallel/`. The user found agents building a feature's own path instead of
extending the existing one: four role lists, three prompt assembly paths, four or more approval queues. Copy-paste
detection does not see these: the copies are written fresh.

| Decision | Why |
| --- | --- |
| Three signals code can compute: lists sharing ≥3 values and half of the smaller list, types sharing ≥70% of ≥4 fields across directories, and the same non-generic exported type name in two directories | On this repository they find the agent role list in 20 places (mostly tables keyed by role), the provider list in 21, the effort levels in 21, the desktop-observe wire types copying the canonical model, and `Candidate` in seven packages (techstack, checklist, harnessfb, harneval/intake, skillpolicy, diskspace, procreap) — the approval queues, one of them added by this harness's own `auto harness`. |
| Each list or type in a group is its own item, keyed by its file and content, naming the others | The ratchet blocks a new copy on added lines; an edited known list (same file, half its values kept) is the same debt. |
| The verification round names parallel copies on added lines, known ones included, for the reviewer | Whether a match is the same concept is judgement; code supplies the candidates. |
| A copy in another language is a `mirror` item: never blocks, never recorded in the baseline, shown to the reviewer with "generate both from one definition" | The user's choice: it cannot extend the original, but the drift between languages is real; whether to generate both from one schema is an architecture judgement. |
| A TypeScript view that extends or intersects the same named export from a generated module no longer triggers a cross-language name match. The scanner still compares its own fields, value lists and same-language peers. | A relative import must resolve to a `.generated.ts` or `.gen.ts` file with a generator header and the matching type export. Unresolved imports keep the warning. Removing an export rechecks the relationship even if only the generated file changed. |
| Types and plain-name enums are read in Python, Rust, Java, Kotlin, C# and Swift by pattern | The user's choice; a parser library (tree-sitter) would need cgo and weigh down the release. |
| Generic names (Options, Config, Result, Props, and ecosystem conventions such as Django's Migration, .NET's Program, SwiftUI's ContentView ...) are built in, not configurable, and compared case-insensitively; the name signal covers exported types only | The user's choice for the first version; an unexported type cannot be reused from another package. |
| An item's key is its kind and content, counted against the baseline; a copy in the same file is new when the file has more like it than at HEAD | Moving a list keeps it known; a second list next to the original is still a copy. |
| Each item names only the places it overlaps directly; the baseline keeps no places | Chaining joined unrelated lists (54 in one group) and grew the baseline with the square of a group (122KB to 804KB). |
| A map counts its keys when its values are of one kind (a table such as role colors or role models) and not when they mix kinds, the map holds any value, or (Go) the keyed literal is not opened by a map type — `fiber.Map`, `gin.H`, an elided element (a record); a baseline item excuses one current item, taken back by an edited original from an old-content copy; lists and types match within one language family; the name signal covers every named type and interface, the shape signal only types of four or more fields | JSON-schema objects and role-to-model maps are records; a TypeScript mirror of a Go type cannot extend it. |

Limits: Go structs and interfaces are read by syntax tree; TypeScript, Python, Rust, Java, Kotlin, C# and Swift
types and enums by pattern (a declaration with no body ends at its ';' or the next declaration; Swift enum members are its `case` lines; a nested class or an unusual declaration can be missed); other languages get only the
list signal. Lists sharing only common words (low/medium/high, HTTP methods) still block once; the block says such an
overlap is not a second implementation, and a repository-frequency weight was not added because it would change
results with the repository's size. Prompt assembly paths are functions, not lists or types, and are found only when they share a type name.

## Same role built again, and half-wired code (kinds `capability`, `new-table`, `bad-declaration`, `orphan`)

Acceptance criteria: `.autopus/specs/INTENT-capability-debt/`. Same-shape measures miss the same *role* built under
other names and shapes. A Go + TypeScript product repository analysed by hand had ten or more approval queues, five
notification send paths, seven schedulers, two skill stores, two goal tables and about 560 routes left from a former
web client that nothing calls, each new copy half-wired while the old ones stayed.

| Decision | Why |
| --- | --- |
| A role is recognised by deterministic signatures, no model. A scheduler is a cron library's scheduling side in a package (Go, Node; a job library's enqueue or worker side is not one) or a stored schedule: a table with a cron, recurrence or schedule expression, or with a next- or last-run column together with an interval, a job reference or a worker's claim (`lease_until`, `claimed_until`); definition tables (templates, presets, catalogs) are not. An approval queue is a table with a state column, a decision column (`decided_by`, `approver_*`, `reviewed_at` ...) and pending/decided states (in its text, an enum type, or an `approval` name); a table that records decisions (history, log, audit, event, proof, receipt, attestation) is not one. A notification path is a provider SDK import (mail, chat, push), a provider endpoint in a file that makes HTTP requests, or a POST to a webhook-named URL. Tables of one purpose share all of one name's words as the other's tail (`notes` / `team_notes`), are not its child (no `<name>_id`) and share three non-generic columns | Each signature describes what the code does. In-process ticker loops are left out: in the measured repository they were 33 files in 10 packages, mostly heartbeats and sweeps. |
| One implementation is a unit: a send path per file, a scheduler per package, a TypeScript one per file, a table by the name it was created with (a rename keeps it); Go and TypeScript approval types count only where no schema defines tables | Paths are what a person moves on purpose; a type name changes with a refactor and made an untouched file "new". Without the schema rule the row types and DTOs doubled every queue. |
| An item per implementation outside the role's confirmed owner (without an owner, every implementation of a role built twice), keyed by the role without its group label and the unit; every implementation is also recorded as a role unit | The existing ratchet applies: known duplicates are the baseline, one more is one new item, removing one shrinks the baseline. A role growing from one implementation to two reports only the added one; adding a table to a group of one purpose renames nothing (a group takes the name of a confirmed registry role whose owner it holds). |
| A comment `autopus:capability <role> replaces=<x>\|extends=<owner>\|new` right above the implementation accounts for it, and is checked: only in a comment of the file's language; `extends=` must name the confirmed owner; `replaces=` an implementation of the role (or one the same change removed); `new` is refused for a role that has an owner and for a name that is an existing role. One that does not hold is a `bad-declaration` item naming the valid choices | Language-neutral, visible in review, and lives with the code it explains; an unchecked declaration was a way around every rule. A role declared `new` is listed by `auto debt concepts`, but no session rule names it until a person confirms it in the registry. |
| Every table is recorded in the baseline (`tables`, one name each); a table the baseline lacks blocks until declared above its CREATE TABLE, or above the RENAME in the new migration | AC-12. An applied migration is never edited (checksum tools), so a renamed table keeps its identity instead. The down section of a single-file migration (goose, dbmate, sql-migrate) and temporary tables are not the schema. |
| A baseline written before roles and tables (version 2) knows none of them. `auto debt check` and `auto debt baseline` then judge them by the lines added since the base the change started from (`--base`, or the merge base with origin/HEAD, origin/main, main ...), as the Stop hook judges the work tree; without a base, `check` warns that they are not checked and `baseline` refuses without `--force` | The upgrade must neither break every project's CI nor let a change slip a new queue in while the baseline is rewritten. |
| The registry is its own file, `.autopus/concepts.yaml`, not a section of `autopus.yaml` | `autopus.yaml` is configuration ADK generates and rewrites; the registry is a person's decision per role. `auto debt concepts --draft` proposes the largest implementation in code (or, for a role that is only tables, the largest table) as owner, the rest as candidates, with `draft: true`; over a registry with a confirmed role or a comment it writes `.autopus/concepts.draft.yaml` instead, and never writes through a link. A project's own roles add `match:` imports, line patterns or table patterns. |
| A registry that cannot be used (two owners, none, a pattern that does not compile) is a blocking item; every other measure still runs | Otherwise an agent could switch the ratchet off by editing the registry. |
| A new role implementation, a new table or a declaration that does not hold blocks the Stop hook at every stop until resolved, and `auto debt check` exits 1; the block offers only the code fixes, not `auto debt baseline --force` | Q1. Recording a duplicate is a person's decision in review, not the way out for the agent the block stops. |
| The confirmed owners are written to `.claude/rules/capabilities.md` (and `.omp/rules/` where it exists), re-synced after each session, and only where git ignores the file | AC-16. A generated rule tracked by `git add -A` stops updating; ADK projects ignore `/.claude/`. |
| Half-wired code is a report (`auto debt`, `auto debt orphans`, the cleanup brief), never a block, and is not computed in the Stop hook | Q3. It reads every file. Uncalled functions and types are compared by name across non-test code (methods, entry points, framework files and test-helper packages are left out). Routes (net/http, chi, gin, echo, fiber with same-file group prefixes; Express-style servers; Next.js `route` files and `pages/api`) are called when a string literal in non-test code names their tail; `callers:` in the registry adds another repository's checkout, and one missing on this machine is a warning. A table is unused only when nothing outside the migrations names it outside a comment, no Go or TypeScript type maps to it by name, and no migration seeds it. |

Measured on that repository (Go + TypeScript, about 15k files), with the members checked by hand:

| Role | Found | Known | Precision |
| --- | --- | --- | --- |
| Approval queues | 18 | 10 or more | about 72–89% of the 18 are queues awaiting a decision |
| Schedulers | 6 | 7 | 6 of 6 are schedulers; the seventh is not found |
| Notification paths | 6 | 5 | all six use a mail or chat provider; three are files of one email service, counted per file |
| Goal tables | 2 | 2 | both |
| Skill stores | 2 | 2 | the count matches; one member differs from the hand count |
| Uncalled routes | 583 | about 560 | about 95% or more, with the other client repository as a caller root (749 without it) |

A warm `auto debt` scan costs the same as before (about 0.8 s on it, 0.3 s on this repository); the first full index
takes a little longer, spread over stops by the budget. The half-wired report takes about 6 s there.

## Review lessons before implementation, and lint for the mechanical ones (kinds `unsafe-write`, `vacuous-test`, `safe-write-helper`)

Acceptance criteria: `.autopus/specs/INTENT-review-lessons-lint/`. Independent reviews kept finding the same four
defect classes after the implementer's tests passed: writes that follow symbolic links out of the repository,
overwriting tracked or human-written files, misreading another program's format, and vacuous checks.

| Decision | Why |
| --- | --- |
| Every session reads an implementation checklist: the four classes, what the checks block, and the review areas this project's sessions repeated (`auto harness` review-area patterns, with the approved lesson). Claude Code reads `.claude/rules/implementation-checklist.md`; omp an `alwaysApply` rule; Codex, OpenCode and Antigravity a hash-marked block after the adapter section of `AGENTS.md` / `GEMINI.md` (the built-in classes only: those are committed) | The model judges; the checklist is in front of it before it writes code, on every platform. `auto init`, `auto update` and the Stop hook's background observe write it; a project with no lessons gets the four classes, and a missing lesson store is never an error. A Claude rule a person wrote or git tracks is refused and reported; a root-document block a person edited, or a document no adapter manages, is left alone. |
| `auto init` and `auto update` record the first debt baseline where there is none (without leaving an index behind) | Without one the Stop hook checks nothing and `auto debt check` fails, while the checklist says the checks block; a project now has the ratchet from its first session. |
| A raw file write, rename or removal in product code is an `unsafe-write` item in a project that declares a safe write helper: Go `os` (or an alias) `WriteFile`/`Create`/`Rename`/`Remove*`/`Truncate`, called or taken as a value, and `OpenFile` when its flags, on the call or in its function, write; Node `fs`, `fs/promises` and `fs-extra` writes through a default, namespace, `promises` or required alias, and named or destructured imports; Python `open` with a writing mode (the builtin's second positional argument or `mode=`, a method open's first), `shutil.rmtree`, `os.remove`, `Path.write_text`; Rust `fs::write`/`remove_*`, `File::create`, and `File::options`/`OpenOptions` that write | A project without a helper has nothing to point to: it gets the lesson only. Strings (including multi-line raw and template strings) and comments are masked first, so a call in a string never counts and an allow comment in a string allows nothing. |
| A helper is declared by a comment that starts `autopus:safe-write-helper <reason>` in its file, or by `lint.safe_write_helpers` paths; each declaration is a `safe-write-helper` item, and one without a reason declares nothing | A declaration exempts a whole file, so it is a person's decision: a new one blocks until the baseline records it. `auto debt` lists the declared helpers. A comment that merely mentions the annotation declares nothing. |
| A Go or TypeScript test that asserts nothing, or only "empty / zero / nil / no error" about functions no test or helper of its package shows returning something, is a `vacuous-test` item spanning the whole test | Editing an existing test into a vacuous one is caught wherever the edit lands. Go tests are read by the parser and joined per package; an if-guarded `t.Fatal` is read as the testify assertion it stands for (`err != nil` and `len(x) != 0` check for nothing, `got != 3` and `err == nil` check a result), and a helper given `t` that asserts counts as a positive control; compile-time checks, race tests, helper processes, skipped tests and checks on built values (`filepath.Join`) are not candidates; `testdata/` is not tests. TypeScript counts Cypress `should`, Testing Library `getBy`/`findBy` (also as the control for a `queryBy` null check) and local helpers that expect. `autopus:allow vacuous-test <reason>` keeps a deliberate one. |
| All three block the Stop hook at every stop until fixed or allowed; existing ones are recorded (baseline version 4). Over an older baseline they are judged by the lines added since the merge base with the default branch; with no merge base (a shallow or single-branch clone) `auto debt check` warns that these kinds are not checked and exits 0, rather than comparing with a branch tip that has moved on | The user chose to block new violations only. |
| `harnessfb.WriteOwned` refuses a symbolic link on the path (named as a symlink), a file git tracks (compared without case) and a file without the ownership marker (`ErrNotOwned`), leaving each as it was | The safe helper the lint points to must itself hold the two rules it stands for. |
| Misreading external formats stays a lesson: a change to YAML, a Makefile, a migration or CI configuration never fails the check by itself | Whether code reads a format right cannot be decided by pattern; running the real program on the fixtures can. |

Measured on this repository: 490 raw writes, 115 vacuous tests (62 assert nothing) and the 2 declared helpers,
recorded in the baseline (`.autopus/debt/kept.md`). In a sample of 15 raw writes every one was a raw call (some
write temporary directories, which the allow comment covers). In a sample of 10 vacuous tests 8 were vacuous by a
reader's judgement; the other two were deliberate negative tests (idempotence, rejected inputs) that need the allow
comment or a positive control.

## Go context checks and invariant owners

`auto debt check` reports `context-risk` when an assignment discards the
second result of a call ending in `FromContext` or a type assertion on
`.Value(key)`. It also points out repeated `context.WithValue` sites for
the same key spelling. Trace each caller and verify how a missing value
is handled before it reaches storage or a transport. These syntax checks
cannot establish which runtime paths supply a value, whether it is later
validated, or whether two packages use the same key type. They never block.

A project can restrict Go writes in `.autopus/concepts.yaml`. For example,

```yaml
roles:
  - name: turn-identity
    owner: internal/turn/identity.go
    match:
      context_keys: [runKey, identity.AgentKey]
      writers: [stampIdentity]
  - name: process-privilege
    owner: internal/launcher
    match:
      writers: [syscall.Setuid]
  - name: order-state
    owner: internal/orders
    match:
      states: [model.OrderCancelled]
      columns: [orders.status]
```

`states` are constants only the owner may set, pass on or compare with.
`columns` are the `table.column` names only the owner's SQL may update
(an `UPDATE`, or the `DO UPDATE` of an upsert, in a Go string).
`auto debt concepts --sites` lists every place that does what a role
reserves, the owner's own included. Run it on the merged tree when
branches come together: another branch may have brought a new path.

Use a repository-relative file or directory as owner. A direct call to a
listed writer or a `context.WithValue(ctx, runKey{}, value)` outside the
owner fails with `invariant-owner`, even after a baseline refresh. Set
`draft: true` on a role while evaluating it. List low-level writers only,
so callers can still invoke the owner's public entry point.

Names are exact Go identifiers or single selectors. An import alias is
resolved to the last component of the import path. Keys also match empty
composite literals and string literals that spell an identifier. Names
apply across packages. This check does not follow function variables,
dynamic keys, dot imports or indirect writes.
