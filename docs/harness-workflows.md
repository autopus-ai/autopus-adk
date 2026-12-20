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
- 최근 30일 동안 반복된 패턴을 `auto harness report`에서 확인한다. 원인이 밝혀진 경우 리뷰 지적 줄에 `cause: <id>`를 붙인다. 파일 경로나 증상만 같다면 별개로 조사한다. 원인을 확정하지 못하면 ID를 억지로 부여하지 않는다.
- `auto harness status`에서 후보와 반증 결과를 확인한다. 사용자 승인 후에만 `auto harness approve HL-NNN`으로 적용한다. 이후 `auto harness encode`로 재발 방지 검사를 입증한다. 자동 제안은 설정된 리뷰 제공자를 사용하며 `AUTOPUS_HARNESS_FEEDBACK=off`로 끌 수 있다.

### 구현과 재검증

1. 편집 전에 `auto impact --find LoadConcepts`로 Git 인덱스의 선언과 참조, 테스트와 역할 등록부를 확인한다. `--workspace`는 설정한 저장소를 함께 찾는다. 미추적 파일과 스테이징 전 변경은 인덱스 검색에 포함되지 않는다. 검색 결과는 검토할 후보이며 동작의 동등성을 보장하지 않는다.
2. 같은 규칙은 소유한 구현 한 곳으로 모은다. `auto debt check --base origin/main --keys`로 Go 및 Python·TypeScript·Rust의 지원되는 짧은 판정식 복제를 확인한다. 다른 언어 사이의 동일 의미나 임의의 코드는 판정하지 않는다.
3. 구현 후 작업 범위 안에서 중복 분기와 불필요한 우회를 정리한다. 수정 뒤 `auto verify --changed --force`로 해당 경로를 재검증한다. 실패하거나 검증이 끝나지 않으면 완료로 보고하지 않는다. 변경 검증의 마지막 결과와 Stop 검증은 따로 기록된다. 변경 검증이 Stop이나 독립 리뷰를 대신하지 않는다.
4. 사용자가 지적한 문제를 재현하고 해결한 뒤에만 에이전트가 아래 명령으로 요약을 남긴다. 리뷰에서 발견한 경우에는 `--source review`를 쓴다. 사용자 대화와 로그 원문은 넣지 않는다. 명시적인 ID는 접근 토큰, 사용자 정보나 명령어가 들어가지 않는 짧은 이름으로 정한다.

```bash
auto checklist record --source user --cause shared-normalization \
  --pattern "Batch lookup skipped normalization" \
  --resolution "Use the same normalizer for individual and batch lookups" \
  --missed-by "Single-item test" --when-path 'pkg/search/**' --files pkg/search/batch.go
```

### CI 이후

GitHub 저장소에서 현재 커밋의 통과 리뷰를 기록하거나 병합 전 `auto review check`가 성공하면 로컬 CLI가 별도 프로세스로 현재 브랜치의 PR을 확인한다. 최대 한 시간 동안 분 단위로 대기하며, 저장소와 커밋이 맞아야 진행한다. 로컬 프로세스를 종료하면 대기도 끝난다. CI 실패는 미해결로 기록할 수 있지만 제안 단계는 통과해야 시작한다. 검사 목록이 비었거나 100개 이상이거나, 성공한 검사가 없거나, 진행 중·실패·알 수 없는 상태가 남으면 진행하지 않는다. 실행하려면 인증된 `gh`가 필요하다.

- `auto harness feedback --json`은 현재 실행 상태와 원인별 기록·후보를 표시한다. CI 기록은 Git 공통 디렉터리의 `autopus/feedback`에 커밋별로 저장한다. 원시 로그는 저장하지 않는다. 최근 브랜치 실행 40건과 실패 시도 20건, 시도당 진단 50개를 대상으로 한다.
- `auto debt feedback`은 미해결 신호를, `auto learn feedback`은 해결 기록을 보여 준다. 실패와 같은 커밋에서 통과하면 `rerun`으로 구분하고 이름이 확인된 테스트는 `auto verify flakes --min 1`에도 기록한다. 이후 PR 커밋에서 같은 워크플로가 성공하면 `recovered`로 표시한다. 두 커밋의 차이는 조사할 근거이며 특정 수정이 원인이라는 증명은 아니다.
- `auto harness feedback --resume`은 로컬 리뷰와 PR 상태를 다시 확인한 뒤 중단된 단계부터 재개한다. 동일 커밋에서 새 검사 결과를 다시 읽을 때는 `--refresh`를 사용한다. 실행 중인 커밋의 중복 처리는 잠금으로 제한한다.
- 같은 원인으로 반복된 세션과 서로 다른 커밋의 사례를 묶어 기존 후보 작성 및 반증 절차를 사용한다. `auto checklist status`와 `auto harness status`에서 반증 대기와 승인 대기를 구별한다. 자동화는 새 규칙을 승인하거나 폐기하지 않는다. 사용자가 승인한 규칙만 적용된다.
- 규칙의 신호를 사람이 확인한 뒤 `auto harness assess HL-001 --session <id> --verdict false-positive --evidence "기존 동작을 확인한 근거"`로 평가한다. 실제 위반은 `confirmed`를 쓴다. `auto harness report --json`에서 적용 전후 사례 수, 검토 표본의 오탐률과 정리 제안을 확인한다. 표본이 없으면 비율은 null이다. 동일 표본은 마지막 판정만 반영한다.
