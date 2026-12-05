# `auto verify absent` and hook parity across platforms

Acceptance criteria: `.autopus/specs/INTENT-verify-absent-parity/acceptance.md`.

## A. `auto verify absent`

Decided:

- Name: `verify absent`. It states the claim the run proves (absence), and it sits next to the other report-and-exit
  checks under `verify`.
- Input reaches the detector through a required `{}` placeholder, replaced by the shell-quoted input. A detector
  without `{}` is a usage error: one that ignores its input would hit the control and the target alike.
- Hit rules, chosen with `--hit` and printed in every report: `output` (default, non-blank stdout), `exit` (0 hit,
  1 miss), `count` (one non-negative integer, above 0 a hit).
- Only exit 0 and 1 are answers under every rule (1 is grep's "no match"). Any other status, a signal, a timeout, a
  non-integer count, or stderr output without `--allow-stderr` is a detector error, never a miss. The historic false
  zeros were all errors that looked like "nothing": a missing file, `null`, a pipeline stage that failed in front of
  `wc -l`.
- Fixed shell: `/bin/bash -c` when it exists, else `/bin/sh -c`, with `command set -o pipefail 2>/dev/null || :`.
  dash (Debian's and Ubuntu's `/bin/sh`) has no pipefail and a bare `set -o pipefail` aborts it, which a review
  reproduced on ubuntu:24.04; the report states whether pipefail is on. No stdin; each run in its own process group,
  killed at `--timeout` (default 60s); a process still alive when the shell exits is killed and makes the run an
  error (a hit it prints later would be lost).
- `{}` quoted again (`'{}'`, `"{}"`) and inputs starting with `-` are usage errors; flag errors exit 2 too, never 1.
- The output and stderr rules judge every byte written; only the report keeps the first 64 KiB.
- Every control must hit, and all controls run before any target: a broken detector's side effects never reach the
  target.
- Exit codes: 0 absent, 1 present, 2 usage, 3 control failed, 4 detector error on a target. An error on any target
  outranks a hit on another: the run is incomplete.

Rejected:

- Treating a non-zero exit as a miss under the `exit` rule (as the intent's AC-7 phrased it): `grep -q` exits 2 on a
  missing file, which is exactly a false zero.
- Running in `$SHELL`: zsh is the source of one of the false zeros.
- An "any control may hit" mode: a detector that fails on one kind of input would still prove absence.

## B1. Rule-version notice outside Claude Code

Decided: a separate `auto rules notice --platform <codex|agy|gemini|omp|opencode>` that only notes (start version,
then once when the session's instructions changed). `auto rules sticky` stays Claude-only, because it also re-attaches
rule bodies, a Claude Code contract the other platforms do not share. Each platform's session surface is the
instruction files its manifest records (root document, rules, agent definitions; not skills). Records are kept per
platform so a Claude Code session id never collides with another platform's. omp's manifest has no generator; the
version comes from a sibling manifest written by the same update.

Each wiring was observed firing in the installed CLI with a loopback model (no paid call):

| Platform | Event | Output |
| --- | --- | --- |
| Codex 0.170.0 | `UserPromptSubmit` | `hookSpecificOutput.additionalContext` |
| Antigravity 1.5.18 | `PreInvocation` (every model call; answer only `invocationNum` 0) | `injectSteps[].systemMessage` |
| Gemini CLI 0.52.0 | `BeforeAgent` | `hookSpecificOutput.additionalContext` |
| omp 18.18.6 | extension `before_agent_start` | `{message: {customType, content, display: false}}` |
| OpenCode 2.0.10 | plugin session `prompt` hook, delivered by the `context` hook | system part |

Codex runs hooks through a login shell, so the `auto` on the login `PATH` is the one that runs; an older one without
`rules notice` makes the hook fail (a warning, not a block).

Rejected: a SessionStart hook. It fires before the session has loaded anything comparable to the first prompt, and
the prompt hook already gives the first-prompt note.

Gaps: OpenCode 1.x (no host to verify), omp without any Stop check enabled or under the OMP context policy (the
notice rides in the Stop-gate extension, and the policy locks `.omp/extensions`).

## B2. Stop gate on OpenCode

Decided: OpenCode 2.0.10 has no Stop hook, but a plugin can subscribe to the event stream. A live probe showed
`session.execution.started`, `session.text.ended {sessionID, text}` and `session.execution.succeeded|failed|
interrupted`, and that `ctx.session.prompt` after a succeeded execution starts a new one with that text as the user
turn. That is the Stop contract: judge a finished run, send the reason back once, judge the answer with
`stop_hook_active` set. Only `succeeded` is judged (as agy judges only a model-chosen stop); a session with `parentID`
is a sub-agent's and is left to its parent.

Rejected: `session.idle`/`session.status`. Both are in the 2.0.10 schema (`session.idle` marked deprecated), but
neither reached the plugin's stream in the probe.

Not measured: a real sub-agent session (the HTTP API cannot create one with a parent), and OpenCode 1.x.
