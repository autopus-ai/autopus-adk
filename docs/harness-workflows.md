# Local harness workflows

Run these commands with the ADK build that contains the new subcommands.
All work and session examples use a Git checkout. The examples use synthetic
tasks. Do not put credentials in checkpoint text.

## Pause and resume

```sh
auto session checkpoint api --request "Review the API" --done "Built the server" --next "Check API tests"
auto session status api --json
auto session handoff api
auto session resume api
```

The default ID is `default`. Repeating `--request` or `--done` appends history.
Use `--next`, `--pending`, `--background` and `--evidence` to replace those lists.
Inspect outstanding approvals or jobs before clearing a field with an explicit
empty value. A changed working tree requires inspection and a new checkpoint.
Resume restores the handoff without replaying shell commands.

```sh
auto session run api --agent claude --fallback codex --timeout 3m
```

This sends the task and checkpoint to the named provider. Only opt in to a
fallback if the task can also be shared with that provider. The read-only
runners support Claude, Codex and Antigravity (`agy`). Missing tools, timeouts, quota, authentication
or transport errors can advance to the next named provider. Permission errors,
task failures, changed inputs and cancellation stop the run. The harness saves
the attempt before switching. A crashed run whose process lock is free is
reported as interrupted. Unwrapped sessions need an explicit checkpoint.

### Antigravity sessions

```sh
auto session run api --agent agy --timeout 3m
auto work run client server --owner dev --agent codex --fallback agy
auto harness observe --platform agy --session-id local3 --transcript agy.jsonl --no-propose
auto harness report --platform agy --json
```

Use a pending checkpoint or an active work claim. Each example assumes a
separate task. `gemini` and `antigravity-cli` resolve to the same AGY runner.
The runner invokes the installed CLI in headless sandbox mode with slash
expansion disabled. It creates a temporary copy of ordinary tracked and
non-ignored files. Git metadata, ADK state, local agent settings, dotenv
files and common key files are excluded. No edits are copied back. A
temporary working directory does not restrict access to all host resources.
Only use trusted projects and permission settings, and check what may be
shared before selecting a provider. The print prompt travels in an argument.

A terminal permission denial stops the task even if AGY reports success.
Usage comes from the terminal result. Missing prices or model names remain
unknown. Import JSON or stream-json output from an earlier AGY print command
to include its duration, turns and token totals in harness feedback.
For exports without timestamps, the import uses the file modification time.

## Reserve paths and schedule work

```sh
auto work claim client --owner dev --path frontend --request "Inspect the API client"
auto work claim server --owner dev --path backend --request "Inspect handlers"
auto work claim contracts --owner dev --path docs --after client,server --request "Compare contracts"
auto work conflicts --path backend/routes
auto work status
auto work graph
auto work run client server contracts --owner dev --agent codex --jobs 2
```

The conflict probe above is expected to fail while the server claim is active.
Claims coordinate participating commands in this checkout. They do not lock
files against manual edits or unrelated processes. Ready read-only tasks run
in parallel up to the configured limit. Successful runs complete their claims.
Use `auto work release server --owner dev` to cancel or add `--complete` when
the work was completed independently.

## Select tests

```sh
auto impact --base HEAD --workspace --json
auto verify --changed --explain
auto verify --changed
auto verify --changed --force
```

The base is resolved separately in each repository. Analysis includes untracked
files and follows Go imports, local script imports and workspace consumers.
API routes, SQL objects and generated artifacts are detected heuristically.
Unresolved imports and shared contracts can widen the plan. JS and TS tests
run at package granularity. Unsupported targets are reported as unverified.
Run test commands only in trusted projects.

`--explain` shows the plan. Combining it with `--force` executes it. A private
one-hour record can reuse successful matching checks when the inputs,
environment, tools and plan still match. Local Go replacements and active
Go workspaces disable reuse. Node-based checks run every time because ignored or hoisted dependency contents can change without a lockfile update. This does not waive independent review or Stop gates.

## Workspace overview

`auto workspace status --json` shows the root and immediate Git repositories.
To include deeper paths, create `.autopus/workspace.yaml` at the workspace root.

```yaml
repositories:
  - services/api
  - services/web
```

Use `--only services/api` to disambiguate names. Explicit nested targets are
also included in workspace doctor, impact and update. Inspect
`auto update --workspace --plan` before applying. The `--doctor` comparison
distinguishes changes to individual files when validation includes their paths.

CI and deployment observations are local. Supply each repository's
`.autopus/runtime/workspace/ci.json` and `deployment.json` with `sha` (full
commit), `status` and `observed_at` (RFC 3339). Missing evidence is unknown.
An observation for another commit is shown as a mismatch.

## QA reports and requirement evidence

```sh
auto qa exec --all --json --junit reports/results.xml
auto qa exec --failed
auto qa exec --resume
auto intent status INTENT-demo
auto intent trace INTENT-demo --ac AC-1 --source src/client.go
auto intent verify INTENT-demo --json
```

The JUnit path must stay inside the project. Rerun failures after a fix.
Resume requires matching inputs and restores completed results. Results are
stored under `.autopus/runtime/qa-exec/`. Trace matches scenario spec and AC
identifiers to real runs. A manual test may be linked using `--test path` and
`--evidence path`. The evidence JSON requires `spec`, `ac`, `status` set to
`passed`, and a nonempty `detail`. Manual attestations are distinguished from
execution and cannot override an execution failure.

## Activity and cost

```sh
auto telemetry tasks --task api --json
auto harness report --platform codex --json
auto harness observe --platform omp --session-id local1 --transcript session.jsonl --no-propose
auto harness observe --platform opencode --session-id local2 --transcript export.json --no-propose
```

Task totals group recorded agent runs by spec, run and task. Seconds sum
agent durations. Missing measurements are unknown. Estimated usage is separate
from reported values. Claude Code and Codex Stop hooks can collect activity
from their transcript paths. OMP JSONL and OpenCode export JSON are imported
explicitly. Non-Claude imports only record metrics. Use `auto harness report`
to inspect repeated patterns across platforms before proposing a change.

## OMP evidence

```sh
auto doctor omp-canary status --within 2h --json
auto doctor omp-canary refresh --if-needed
auto doctor omp-canary prune
```

Status and ordinary doctor report expiration without changing receipts.
Refresh performs a new local verification on macOS. Select an existing
receipt with `--id SESSION_ID` to check its freshness. A successful new
verification creates a fresh receipt and preserves history. Schedule
`refresh --if-needed` explicitly for unattended refresh. Prune is a preview
unless `--apply` is supplied. Use `--id` to narrow cleanup. Only expired
installed-canary receipts belonging to the checkout are eligible.
