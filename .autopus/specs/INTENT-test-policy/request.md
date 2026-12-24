Make the harness set up test running for each project by itself, so agent sessions stop slowing the machine down with repeated heavy tests.

User's words (translated): "Can you put the recommended order into the harness, so that the harness sets it up like that for each project on its own?" The recommended order was: (1) cut duplicate runs: locally run only what changed and leave whole suites and integration tests to CI, and keep mutation checks to the changed lines; (2) improve the slowest CI step; (3) separate CI from the developer machine; (4) do not delete tests to hit a count.

Decided with the user:
1. Block only when it is a duplicate. When an agent (Claude Code Bash tool) starts a broad local test run (whole packages, `./...`, a whole cargo / vitest / jest / playwright / pytest suite, also through a package script, make target, lease wrapper, `sh -c` or a script file), the harness refuses it only if the project's GitHub Actions pull request workflows, or the Stop hook, already run the same tests. The refusal names what covers it and gives the narrower command. Without such coverage nothing is refused.
2. The coverage is read from the project's own workflow files at the time of the command; the user configures nothing. A run CI does not repeat (other build tags, race detector CI does not use, -count above 1, coverage profile, a -run filter, small packages with fewer than 20 tests) is not refused.
3. The agent can still run it by giving a reason: `AUTOPUS_TEST_REASON='<why>' <command>`.
4. A hand-written loop that mutates Go code and runs tests is refused in favour of `auto verify mutate`.
5. On by default; `hooks.test_gate: false` or `AUTOPUS_TEST_GATE=off` turns it off. Anything it cannot read or decide is allowed.
6. `auto verify policy` shows what the harness worked out for this project: which CI jobs cover which tests, whether the gate is on, and how to override it.
7. For CI the harness only diagnoses and proposes: `auto ci report` also names the slowest steps inside jobs and gives a proposal for each finding. It never edits a workflow.
