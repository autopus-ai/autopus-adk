# Test maintenance: tests that fail only when behavior changes

Tests should fail when a user's behavior changes, not when something that is free to change moves. On ADK they
kept doing the second.

## Measured (ADK, last 60–90 days, 2026-12)

- 663 commits touched Go; 124 changed only tests.
- About 25 of those 124 only realigned expectations after a product change:
  - pinned counts ("skill count 21", "route count 9", "agent 17");
  - pinned wording: two tests pinned an exact error sentence and broke in CI only (#437);
  - whole generated surfaces re-recorded: the TUIUX NPD goldens (every generated-skill edit; 74 sections in
    `.autopus/specs/SPEC-TUIUX-001/evidence/base-goldens-recapture.md`) and the `quality_compose` form text.
- Golden tests used four different record switches: `-update` (e2e), `-update-compose-table`,
  `TUIUX_WRITE_GOLDENS=1` and `AUTOPUS_PANERM_S16_CAPTURE=1`. Nobody could re-record all of them with one command.

## Plan

| Step | What | State |
| --- | --- | --- |
| 1 | Rule: implementation-checklist class `change-detector-test`, written as a scope limit, plus the same limit in the reviewer, verification and testing-strategy instructions | Done (this change) |
| 2 | Release-coordinate tests read the coordinate from one place instead of each pinning the literal | Separate change |
| 3 | One golden update mechanism: `UPDATE_GOLDEN=1`, `internal/goldenfile`, `make golden` | Done (this change) |
| 4 | `auto debt` detector driven by history: test lines whose literals keep changing in commits that change only tests | Later |
| 5 | Remove or rewrite the remaining count and wording pins, each with mutation evidence (`auto verify mutate`) that the rewritten test still kills what the old one killed, before anything is deleted | Done (2026-12-10): Go lines `churned-pin` found are converted or declared with a reason in `.autopus/debt/false-positives.tsv`; release shell tests read `tests/testdata/release-coordinate.sh` |

## Decided

| Decision | Why |
| --- | --- |
| The rule is a scope limit, not adjectives: tests only for the behavior this change makes, one regression test per confirmed bug a user can hit; do not pin a registry's count, a message's exact wording, a version or release coordinate, or a whole generated surface; derive the expected value from its source of truth, compare an error's kind, code or one key phrase; whole outputs go in golden files with the project's one update command; never mock what you can run | Agent guidance is followed better as a limit on what to add than as "write good tests" (MSR 2026: agents over-mock and touch tests more than people). Google's change-detector and public-API guidance says the same: a test that breaks on every refactor is a cost without a signal. |
| It is a checklist class with an ID, so reviewers tag findings `class: change-detector-test` and `auto harness metrics` counts it | The checklist already measures which classes reviews keep finding; a new class without a tag could not be measured. Two tests derive the class list from `DefectClasses`, so a reviewer prompt that forgets a class fails. |
| Instruction files changed in wording only, not in workflow | A rule change should not move gates; the gates are steps 4 and 5. |
| One switch, `UPDATE_GOLDEN=1`, read by `internal/goldenfile` | A per-package `-update` flag breaks `go test ./... -update` in every package that does not define it; an environment variable reaches every package. |
| Old switches stay as deprecated aliases | Recapture notes and people's shell history use them; removing them breaks nothing that matters only later. |
| Record only files whose bytes changed | The diff to review is exactly what moved; an unchanged golden keeps its mode and timestamp. |
| CI never records: `CI` set (not `false`/`0`) plus a record request fails the test | A recording in CI would turn every golden into "passes". |
| `make golden` runs only the golden tests (`GOLDEN_RUN`) of packages whose tests import `internal/goldenfile` | `UPDATE_GOLDEN=1 go test -tags e2e ./...` works, but `internal/cli` alone takes about 30 minutes; the golden tests take seconds. |
| `GOLDEN_RUN` (default `Golden\|ComposeLineInput`) selects tests by name | A new golden test whose name has neither word is not run by `make golden` (it still records under `UPDATE_GOLDEN=1 go test`); name golden tests `...Golden...`. Known limit, not checked. |
| `pkg/qa/scenario/testdata/golden/v1` stays outside the mechanism | Those goldens were written by the pre-v2 compiler and are never regenerated: they prove v2 did not move a byte of v1 output. |

## Golden inventory

| Goldens | Test | Switch |
| --- | --- | --- |
| `internal/cli/testdata/quality_compose/*.golden` (23) | `TestComposeTable_Golden*`, `TestComposeLineInput_*`, `TestComposeEffortOptions_Golden*` and the session tests that read them | `UPDATE_GOLDEN=1` (alias `-update-compose-table`) |
| `.autopus/specs/SPEC-TUIUX-001/evidence/base-goldens/*` | `TestTUIUXBaseGoldens_FormlessPlacesKeepTheBaseOutput` | `UPDATE_GOLDEN=1` (alias `TUIUX_WRITE_GOLDENS=1`) |
| `internal/cli/testdata/panerm_s16/*` | `TestPanermS16_*` | `UPDATE_GOLDEN=1` (alias `AUTOPUS_PANERM_S16_CAPTURE=1`) |
| `e2e/testdata/version_output.golden` | `TestGolden` (`-tags e2e`) | `UPDATE_GOLDEN=1` (alias `-update`) |
| `pkg/qa/scenario/testdata/golden/v1/*` | `golden_v1_test.go` | none: frozen by design |

## Rejected

- A syntax-only detector for pinned values: the repository has 329 `Len(x, 3)`-style assertions and most are fine
  assertions about a local fixture the test itself built. Flagging them by shape is a pile of false positives; history
  (step 4) tells a pin from a fixture.
- A blanket test-count budget per change: it punishes the one regression test a bug deserves as much as the ten pins
  it does not, and an agent meets it by deleting the wrong test.
- Keeping per-package flags and documenting a list of commands: the list goes stale the day a new golden test lands.

## Sources

- Google Testing Blog, "Change-Detector Tests Considered Harmful" (2015):
  https://testing.googleblog.com/2015/01/testing-on-toilet-change-detector-tests.html
- Google Testing Blog, "Prefer Testing Public APIs Over Implementation-Detail Classes" (2015):
  https://testing.googleblog.com/2015/01/testing-on-toilet-prefer-testing-public.html
- Software Engineering at Google, ch. 12 "Unit Testing" (unchanging tests, test via public APIs, test state not
  interactions): https://abseil.io/resources/swe-book/html/ch12.html
- MSR 2026 study of agent-written tests (agents over-mock and change tests more than people):
  https://arxiv.org/html/2602.00409v1
- SCION, golden files (one update mechanism, CI compares only, review the diff):
  https://docs.scion.org/en/latest/dev/testing/goldenfiles.html
