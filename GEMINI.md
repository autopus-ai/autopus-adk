<!-- AUTOPUS:BEGIN -->
# Autopus-ADK Harness

> 이 섹션은 Autopus-ADK에 의해 자동 생성됩니다. 수동으로 편집하지 마세요.

- **프로젝트**: autopus-adk
- **모드**: full

## 스킬 디렉터리

- Legacy Gemini-compatible: .gemini/skills/
- Antigravity workspace plugin: .agents/plugins/autopus/
- Antigravity workspace hooks: .agents/hooks.json

## Core Guidelines

### Source Size

IMPORTANT: This project declares architecture.max_file_lines = 300, and "auto check --arch" enforces that ceiling on source code files. Split on a real independent concern, never by arbitrary line ranges.

SPEC Markdown under .autopus/specs/** is documentation, never a source-size input. Generated files (*_generated.go, *.pb.go), documentation (*.md), and configuration (*.yaml, *.json) are also excluded.

### Code Review

During review, verify:
- Source files respect the project's declared size policy, if one is declared (REQUIRED)
- SPEC Markdown files under .autopus/specs/** are not split or rejected for line count alone

## Rules

@.agents/plugins/autopus/rules/lore-commit.md
@.agents/plugins/autopus/rules/file-size-limit.md
@.agents/plugins/autopus/rules/language-policy.md
@.agents/plugins/autopus/rules/autonomy.md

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
