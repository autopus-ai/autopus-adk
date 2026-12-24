<!-- AUTOPUS:BEGIN -->
# Autopus-ADK Harness

> 이 섹션은 Autopus-ADK에 의해 자동 생성됩니다. 수동으로 편집하지 마세요.

- **프로젝트**: autopus-adk
- **모드**: full
- **플랫폼**: claude-code, codex, antigravity-cli, opencode, omp

## Installed Components

Use the current tool's native skill and agent catalog. Load the requested workflow,
not every installed instruction. `auto skill list` and `auto skill info <name>`
provide optional built-in guidance without enlarging the default catalog.

- Claude: .claude/
- Codex: .codex/
- Antigravity: .agents/plugins/autopus/
- OpenCode: .opencode/
- Shared skills: .agents/skills/
- OMP: .omp/

Detailed generated-file ownership is recorded in `.autopus/<platform>-manifest.json`.

## Language Policy

- **Code comments**: en
- **Commit messages**: ko
- **AI responses**: ko

These are instructions, not mechanically enforced language checks.

## Autopus Branding

For explicit `/auto` or `@auto` workflows, start with this banner and end with `🐙`.
Ordinary responses need no wrapper. Worker summaries remain concise evidence receipts.

```text
🐙 Autopus ─────────────────────────
  프로젝트: {project-name} | 모드: {mode}
  SPEC: {draft}개 draft · {approved}개 approved · {implemented}개 구현중 · {completed}개 완료
  다음: {next-step recommendation}
```

## Document Storage

Product code is separate from `.autopus/` harness state. Root project context and
cross-module SPECs belong to the meta repository; module-specific SPECs and
CHANGELOG changes belong to the owning module. SPECs live under the owner's
`.autopus/specs/`. Generated harness files and brainstorm/runtime output stay local
and are not commit candidates.

Allocate SPEC/BS IDs uniquely across root and module repositories. Before committing,
run `auto sync verify` to classify ownership and generated/runtime exclusions.
`auto check --hygiene --staged` is not a substitute for that ownership check.

## Native Execution

Use this runtime's native tool schemas, permissions, and model configuration.
Codex: invoke @auto or $codex-auto and load only the selected route.
Workers share cwd/filesystem unless actual isolation is established. The worker
ceiling is codex.agents.max_concurrent_threads; auto doctor distinguishes requested
from observed capacity. Configuration writes do not prove effective capacity.
OpenCode: invoke /auto <route> or /auto-<route>. Work inline by default;
use native subagents only for justified independent or isolated work.


## Core Guidelines

### Execution

Work inline by default. Delegate independent slices, necessary specialist review,
or work needing context isolation—not work merely spanning more files or lines.
Give workers owned/forbidden paths and acceptance criteria. Parallel writers need
disjoint ownership; dependencies and shared mutable state require sequencing.

Choose execution depth from scope, risk, uncertainty and known acceptance.
Small verified low-risk fixes stay inline; inspect missing facts before adding
steps. Plan high-risk or unclear work, and reassess after failure or scope growth.
Routing never waives applicable gates or changes the user's model preferences.

### Verification

Reproduce bugs and write meaningful tests before behavior changes. Run the affected
behavior and applicable checks before declaring completion. Honor explicit project
quality thresholds; do not invent universal file-size or coverage limits. Keep
permissions, user-owned files, and security/data-loss boundaries intact. Obtain
approval for destructive or production actions.
For greenfield dependencies or requested migrations, verify versions with primary
sources. Preserve existing brownfield major versions unless migration is requested.

### Autonomy and Questions

Carry the work through without asking permission to continue. Start new work
from the user's request: write acceptance criteria with `auto qa intent` before
implementing, and write a full SPEC only when the user asks for one. UI/UX design
work (a new screen or flow, a redesign, a new visual component) starts with
references, unasked: before writing UI code follow the `ux-first` skill, look at
two or more real product screens, then show the result as an image in the chat. After a change
passes its build and tests, run one independent review in the foreground and
wait for it in the same turn. The reviewer runs the real program on the same
inputs wherever the change models an external program or format (shell, CLI
flags, git, file formats, protocols) and reports only reproduced findings;
apply them and rerun the affected tests. Once it is committed, record the verdict
with `auto review record --verdict pass|changes --evidence "..."` and run
`auto review check` before merging. Run user-scenario QA (`auto qa
intent`, `auto qa go <id> --auto --no-loop`, `auto qa exec --all`) and the QA
hunt only for a large change (40+ product code lines or a new product file)
that a user can run, a security or data-loss change, or when asked. Ask only when the
answer changes what gets built and nothing settles it, and then ask a
multiple-choice question (the platform's question tool, or numbered options)
with the recommendation first. Say in one line what you found that makes the
question necessary, and give each option a description of what gets built
under it, its main trade-off, and whether it is easy to change later.
Otherwise proceed and state the assumption.

### Waiting on background work

In Codex, wait in the current turn with the available agent wait tool or
collect the running command's result by session ID. A timeout means check
progress and follow up, not completion. Relay reviews to the requester
and confirm receipt. Queue builds with `auto disk lease --cpu 2 --mem 4G -- cargo test`. Lease refusal (exit 3) ends the wait. Check stderr. Give polls
a deadline and recheck ancestry on any branch advance.

### Worker Results

Return `owned_paths`, `changed_files`, `verification`, `blockers`, and
`next_required_step`. Report only observed execution, including failures. The parent
verifies evidence and integrates results; a worker's completion claim is not proof.

### Review and Completion

Separate initial finding discovery from verification of fixes. Do not repeat
unchanged reviews. Finish requested actionable work rather than stopping at a
phase boundary; report a concrete blocker when external input is truly required.
Read workflow details only as needed through native skill discovery.

## OpenCode V2 native contract

Use the advertised native tool catalog. Delegation uses subagent, not a shell
command. The required input fields are agent, description, and prompt:

```json
{"agent":"reviewer","description":"Review scoped change","prompt":"Read the assigned diff and context, run the relevant checks, and return findings with evidence."}
```

Only configured subagent-mode agents are eligible. New children need complete
instructions; they do not inherit the parent's conversation. Foreground calls
wait for completion. Use background: true only for independent work; completion
is delivered to the parent. Do not poll or treat the initial running status as
completion. To continue that same child, pass its returned sessionID; it must
belong to the current parent. Do not invent task IDs or cancellation tools.

Omit model unless the user explicitly requested an override. Native model
references use provider/model#variant; translate an Autopus --variant flag to
that suffix rather than forwarding --variant to the V2 CLI. Use shell with its
workdir field for commands. Plugin wiring uses the effective plugins setting;
registration alone does not prove hook execution. If the advertised schema
differs, stop that dispatch and report the mismatch rather than guessing.

<!-- AUTOPUS:END -->

<!-- AUTOPUS:CHECKLIST:BEGIN -->
# Implementation checklist

Read before writing code. Independent reviews keep finding these after the tests pass; check each one before calling the work done.

1. **Writes that follow symbolic links.** Write, rename and delete files only through the project's safe write helper (an os.Root-style API that refuses a symlink anywhere on the path and keeps the file's mode); try a symlinked target and a symlinked parent directory yourself. `auto debt check` and the Stop hook block a new raw file write, rename or removal, but only in a project that declares its safe write helper: a comment `autopus:safe-write-helper <reason>` in the helper's file, or its path under `lint.safe_write_helpers` in autopus.yaml. A raw call that must stay says why: `autopus:allow unsafe-write <reason>`.
2. **Overwriting tracked or human-written files.** Never overwrite or delete a file git tracks or a person wrote: generated files carry an ownership marker, and a file without one is left alone (write next to it instead).
3. **Misreading external formats.** When code reads or writes YAML, Makefiles, SQL migrations, CI configuration, shell, git output or another program's format, run the real program on your fixtures and compare; a fixture you did not run proves nothing.
4. **Vacuous checks.** Every "none / 0 / no error / passes" assertion needs a positive control in the same setup showing the thing is reported when present; a check that re-runs the detector it checks always passes, and so does a test of a mapping, decision or allow-list whose expected result comes from the constant or function the code under test reads: it passes when the mapping is wrong. Break the implementation once and watch the test fail. A one-off shell check for "nothing found" or a zero count runs through `auto verify absent --detector '<cmd with {}>' --control <input that has it> --target <input>`: it runs the detector on the control first and exits 3 when the control is missed, 0 only for a proven absence. `auto debt check` and the Stop hook block a new Go or TypeScript test that asserts nothing, or only that a function returns nothing while no test shows it returning something; a deliberate one says why: `autopus:allow vacuous-test <reason>`.
5. **Tests that pin what is free to change.** Add tests only for the behavior this change makes, and one regression test per confirmed bug a user can hit. A test fails only when behavior a user relies on changes: do not pin the count of a registry, the exact wording of a message, a version or release coordinate, or a whole generated surface. Derive a value that is free to change (a count, a version, a list that grows) from its source of truth (the registry, the constant), but never the expected result of a mapping, decision or allow-list the test checks: write that as an independent literal, compare an allow-list as an equal set in both directions (an entry is behavior users rely on, so adding or dropping one must fail the test), and break the mapping once to watch the test fail. Compare an error's kind, code or one key phrase, keep whole-output comparisons in golden files re-recorded by the project's one update command, and never mock what you can run.
<!-- auto:generated sha256=067a20b38dc310e74341a1605acd86cacd6f22b9bc10b1a824ccdfcbec6c1372 -->
<!-- AUTOPUS:CHECKLIST:END -->
