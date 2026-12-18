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


## 공통 경로 검증과 반복 결함 예방

구현자는 실패 입력이 처음 잘못 처리되는 곳을 찾고 같은 계약을 쓰는 진입점을 공통 구현으로 연결한다. 리뷰어는 각 진입점에 같은 입력을 넣어 보고 의도적으로 달라야 하는 동작도 검사한다. 사용자가 지적한 결함도 재현되면 위치·원인·방지 방법을 리뷰에 남긴다. 채팅 원문은 학습 데이터로 복사하지 않는다.

- `auto debt check`와 Stop 훅의 [duplicate-rule 검사](design/debt.md)는 제한된 Go 구문에서 새로 늘어난 복제를 찾는다. 다른 언어와 의미가 같은 다른 알고리즘은 실행 검증이 필요하다.
- `auto harness metrics --json`의 `reviews.structure`은 완료된 독립 리뷰 중 별도 줄에 `Structure: PASS` 또는 `Structure: FAIL`로 판정한 건을 센다. `class: symptom-fix` 지적이 있으면 위반으로 센다. 준수율은 통과 건수 / 판정 건수 × 100이며 분모가 0이면 null이다. 종합 승인만 있거나 증거가 부족한 경우는 미판정으로 남는다. 같은 보고서를 다시 관찰해도 중복 집계하지 않는다.
- Claude Code와 Codex는 Stop 시 관찰한다. Codex는 리뷰어의 최종 메시지를 기다린다. OMP·OpenCode는 `auto harness observe`로 지원 형식의 완료 보고서를 가져올 수 있다. 보고서 형식이 없는 세션은 측정할 수 없다.
- 최근 30일간 서로 다른 세 세션에서 같은 영역의 리뷰 지적이 반복되거나 여러 영역에서 `symptom-fix`가 반복되면 `auto harness report`에 표시된다. GitHub PR의 CI가 끝나면 병합 전에 `auto review check`를 실행한다. 로컬 리뷰가 통과하고 현재 HEAD와 PR이 일치하며 성공한 검사가 있고 실패·진행 중인 검사가 없을 때 미처리 패턴에 대해 기존 후보 생성·반증 절차를 백그라운드로 실행한다. 검사 목록이 100개 이상이거나 조회가 실패하면 자동 제안을 보류한다. 이미 병합 검사를 마친 뒤 도착한 Codex 리뷰는 Stop 시 다시 확인한다. Claude의 기존 세션 종료 시 제안도 유지한다.
- `auto harness status`에서 후보와 반증 결과를 확인한다. 사용자 승인 후에만 `auto harness approve HL-NNN`으로 적용한다. 이후 `auto harness encode`로 재발 방지 검사를 입증한다. 자동 제안은 설정된 리뷰 제공자를 사용하며 `AUTOPUS_HARNESS_FEEDBACK=off`로 끌 수 있다.
