# Test gate: no local repeats of what CI runs (`auto verify policy`)

Acceptance criteria: `.autopus/specs/INTENT-test-policy/`.

On 2026-12-24 one week of sessions on one shared Mac was measured. The rule "run only the narrowest tests" was in every
prompt, yet sessions started about 1,000 test commands wider than it allows and 199 hand-written mutation checks, used
`auto verify plan` three times, and never `auto verify --changed` or `auto verify mutate`. Text did not change the
habit, so a hook does.

| Decision | Why |
| --- | --- |
| Refuse only a run that CI (or the Stop hook) repeats | The user's choice. Without another run of the same tests, refusing one means nobody runs them. |
| Coverage is read from `.github/workflows` for each broad command; nothing is stored | A setting written once goes stale when CI changes, and an unknown key in `autopus.yaml` stops older binaries. Reading usually takes well under 0.1 s. |
| Only what a pull request surely runs and can fail on counts. Left out: other triggers, conditions on the ref, labels or inputs, `paths` that miss the code, `continue-on-error`, `|| true`, and runs inside a shell branch or function | A nightly or push-only job reports after the merge, and a branch a reader cannot decide may not run at all. |
| A local run is a repeat only when CI's covers its packages, tags, race detector, config file and features | `-race` or `-tags integration` that CI lacks finds things CI does not. |
| Go packages with fewer than 20 tests pass, counted per pattern | Of 195 packages, those took 2 s at the median; larger ones 18 s to 9 minutes. |
| Script files are followed only outside a repository | Agents write runners into scratch directories. A project's own script decides for itself. |
| A package list CI computes counts as its module | Shards and changed-package lists are the usual way to run everything. This can overstate coverage; the reason is the way out. |
| `# autopus:covers <command>` in a step states what a reader cannot follow | Guessing would refuse runs nobody repeats. The note sits next to the command it describes. |
| `AUTOPUS_TEST_REASON='<why>'` lets one command through, and is counted | The agent is never stuck, and the reasons show where the gate is wrong. |
| The Stop hook counts only for the session's own repository | It verifies the session's directory; a run in another checkout would otherwise be left to nobody. |
| A mutation loop needs a change to non-test go source in the loop, not just the word | A package may be named `mutate`, and a loop that puts one probe test on two versions compares them. |
| Mutation loops are refused with or without CI | `auto verify mutate` does the same on changed lines, bounded in time and without touching the work tree. |
| The hook is the disk gate's; a project with the machine checks off gets `auto disk gate --only tests` | One process per Bash call. The kill guard and disk checks stay off where they were off. |
| `auto ci report` proposes and never edits | The user's choice: a wrong CI edit can drop a required check. |

Replaying that week's 47,303 Bash commands refused 213 repeats and 47 mutation loops; the slowest took 0.6 s on
a loaded machine. 367 more broad runs were in work trees deleted since, so they could not be judged.

Rejected: always refusing broad runs (no CI, no tests); advice without refusal (the rule already was that); deleting
tests to reach a count.

The independent review reproduced eleven faults by comparing with real bash, make and go, among them a commit message
read as a command (fixed in the shared lexer, `pkg/diskgate`) and `make test PKG=./x` read without its argument. Each has
a test in `pkg/testgate/allow_test.go` or `internal/cli/test_gate_test.go`.

Known limits: Claude Code only, like the disk gate; GitHub Actions only; composite actions, matrix directories and
scripts created and run in the same command are not followed; make functions and included files are not expanded; `-skip` in CI is ignored, so a test CI skips can be
counted as covered.
