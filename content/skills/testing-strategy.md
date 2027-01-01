---
name: testing-strategy
description: 통합/E2E/계약 테스트 전략 및 테스트 피라미드
triggers:
  - testing strategy
  - integration test
  - e2e test
  - 통합 테스트
  - 테스트 전략
  - contract test
category: quality
level1_metadata: "테스트 피라미드, 통합 테스트, E2E, 계약 테스트, 커버리지 전략"
---

# Testing Strategy Skill

단위 테스트를 넘어 통합/E2E/계약 테스트를 설계하는 스킬입니다.

## 새 테스트를 쓰기 전

1. 사용자가 관찰할 수 있는 실패 한 가지와 그 실패를 재현할 수 있는 가장 낮은 계층을 정합니다.
2. `auto verify test-plan <심볼> --layer unit`으로 기존 테스트를 찾습니다. 대상에 맞춰 `unit`, `repository`, `integration`, `http`, `process`, `e2e` 중 하나를 고릅니다. 검색 결과는 확인할 후보입니다.
3. 기존 테스트가 실제 결함을 잡으면 재사용하거나 확장합니다. Go에서는 `--case unit:./rules:TestAllows --overlay rules/check.go=/tmp/broken.go --expect "invalid role"`로 확인할 수 있습니다.
4. 기존 검사로 재현할 수 없는 결함마다 회귀 테스트 하나만 추가합니다. 다른 계층에는 그곳에서만 확인되는 계약을 명시합니다. 예를 들어 저장 실패와 HTTP 오류 응답은 별도 계약일 수 있습니다.

외부 검색 도구로 위반이 없는지 검사할 때는 위반이 있는 입력에서 탐지되는지도 확인합니다.
도구 누락, 권한 오류, 타임아웃은 실패로 처리하고, 문서에 정의된 불일치 상태만 빈 결과로 인정합니다.
날짜에 따라 바뀌는 수량은 날짜를 주입해 경계 양쪽의 동작으로 검증합니다.

`auto verify mutate --compare-existing --base <ref>`로 기존 검사 대비 새 Go 테스트의 추가 탐지를 검토합니다.
`auto verify timings --test-log tests.jsonl`로 느린 테스트와 반복 준비를 찾습니다. 비용을 측정하기 전에 테스트를 삭제하지 않습니다.

## 테스트 피라미드

```
        /  E2E  \        ← 적게, 핵심 플로우만
       /  통합   \       ← 중간, 컴포넌트 간 연동
      /   단위    \      ← 많이, 빠르고 격리
```

각 동작을 실제로 검증할 수 있는 가장 좁은 계층을 선택합니다. 순수한 분기는 단위 테스트로, 저장·호출 계약은 실제 의존성과의 통합 테스트로, 사용자가 겪는 핵심 흐름은 E2E로 확인합니다. 이미 같은 실패를 잡는 테스트가 있으면 재사용합니다.

## 통합 테스트

### 데이터베이스 통합
```go
func TestUserRepo_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("통합 테스트 건너뜀")
    }
    db := setupTestDB(t)
    defer db.Close()

    repo := NewUserRepo(db)
    user, err := repo.Create(ctx, &User{Name: "test"})
    require.NoError(t, err)

    found, err := repo.FindByID(ctx, user.ID)
    require.NoError(t, err)
    assert.Equal(t, "test", found.Name)
}
```

### HTTP API 통합
```go
func TestAPI_CreateUser(t *testing.T) {
    srv := setupTestServer(t)
    defer srv.Close()

    resp, err := http.Post(srv.URL+"/api/v1/users",
        "application/json",
        strings.NewReader(`{"name":"test"}`))
    require.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
```

## E2E 테스트

### 핵심 플로우만 테스트
```
사용자 등록 → 로그인 → 리소스 생성 → 조회 → 삭제
```

### QAMESH Source Guidance

- QAMESH is the default project QA orchestration layer. Playwright is not a competing mode; when detected, it is registered as a browser/gui Journey runner adapter.
- Ask users to choose the project under test, execution authority, environment/origin, credentials boundary, mobile/cloud device boundary, or explicit canary command. Do not ask them to choose between QAMESH and Playwright.
- Use `auto qa init --format json` as the simple default release-QA setup command for arbitrary projects. It creates project-local starter Journey Packs plus a generic GitHub Actions QAMESH release gate.
- Use `auto qa init --local-only --format json` when only Journey Pack starters are needed. Review generated commands, env, installer version, and required-gate policy before trusting the workflow.
- Use `auto qa plan --format json` before project-level QA execution to inspect Journey Packs, detected adapters, selected lanes, setup gaps, and output paths without running commands.
- Use `auto canary` only for post-deploy smoke/status verification. QAMESH owns deterministic user journey evidence, redacted artifacts, run indexes, and repair feedback; `auto qa release` treats `canary-explicit` as a bridge lane for an explicit post-deploy smoke Journey Pack.
- Use `auto qa run --format json` when deterministic project QA should execute and produce QAMESH run/evidence output.
- Use `auto qa explore --dry-run --format json` before GUI exploration; execute it only for explicit local/staging Journey Packs with allowed origins, forbidden actions, deterministic oracles, and redacted artifact retention.
- Use `auto qa scenario compile --format json` to turn project-declared user scenarios in `.autopus/qa/scenarios/*.yaml` into Playwright specs; the step vocabulary is read-only by construction, so a compiled scenario cannot trip the GUI forbidden-action guard.
- Use `auto qa release --dry-run --format json` to inspect the fixed release lane set, setup gaps, blocker matrix, redacted command previews, and sibling SPEC readiness before launch gates; use `auto qa release --roadmap --format json` for the canonical roadmap surface.
- Use `auto qa evidence` when an external producer already wrote a QAMESH manifest and the task is validation, redaction, and publication.
- Use `auto qa feedback` to turn existing failed QAMESH evidence into provider-specific repair prompt bundles.
- ADK is a harness: each concrete Journey Pack is a project-local Journey Pack under `.autopus/qa/journeys/**`, while ADK owns adapters, execution, redaction, and feedback plumbing.

### 원칙
- 사용자가 실패를 경험하는 핵심 비즈니스 플로우에 집중
- 깨지기 쉬운 UI 셀렉터 피하기
- 테스트 데이터 격리 (각 테스트 독립)
- CI에서 실행 시 타임아웃 설정

## 계약 테스트 (Contract Testing)

실제 소비자의 입력을 공급자에 보내고, 소비자가 의존하는 응답 필드와 실패 시의 오류를 확인합니다. 예를 들어 허용된 상품 코드로 주문하면 해당 상품이 저장되고, 미등록 코드로 요청하면 거절되며 주문이 생기지 않아야 합니다. 양쪽이 같은 상수에서 코드 목록을 읽으면 오타를 놓치므로 기대값을 계약에서 독립적으로 가져옵니다.

## 테스트 격리 전략

| 전략 | 용도 | 예시 |
|------|------|------|
| `t.Parallel()` | 독립적 단위 테스트 | CPU 바운드 로직 |
| `TestMain` | DB 셋업/티어다운 | 통합 테스트 스위트 |
| `t.Cleanup` | 리소스 정리 | 임시 파일, 포트 |
| Build tags | 테스트 유형 분리 | `//go:build integration` |

## 커버리지 전략

커버리지는 프로젝트 표준 명령으로 측정하고(예: Go `go test -coverprofile`, Python `pytest --cov`, TS `vitest --coverage`), 총합보다 미커버 함수·분기 목록을 먼저 봅니다.

기본적으로 수치는 진단용입니다. `workflow.coverage_threshold` 생략 또는 0은 수치 제한이 없고 양수만 프로젝트 기준으로 적용합니다. 수치를 채우기 위한 호출, 입력 자체의 검증, 같은 계산을 복제한 기대값은 피합니다.

1. 변경에서 잃을 수 있는 동작과 잘못된 결과를 먼저 적습니다. 예를 들어 경계가 18이면 17은 거절하고 18은 허용하는지 확인합니다. 허용 목록은 독립적인 기대 집합과 양방향 비교하고, 미등록 값의 거절도 확인합니다.
2. 정상 코드에서 통과시키고, 의심되는 분기를 격리된 복사본에서 뒤집은 뒤 해당 단정이 실패하는지 확인합니다. 복구 후 다시 통과해야 합니다. 빌드 실패, 타임아웃, 준비 오류, skip은 탐지 증거에서 제외합니다.
3. Go에서는 특정 결함에 `auto verify red`, 추가 조사가 필요한 변경에는 `auto verify mutate --base <ref> --test-value`를 사용합니다. 살아남은 변이가 계약을 실제로 깨뜨리는지 확인한 뒤 누락된 단정을 보완합니다. 변이 점수나 테스트 개수에 목표를 두지 않습니다.

## 테스트 전략 체크리스트

- [ ] 변경한 계약을 검증하는 가장 좁은 계층을 선택함
- [ ] 통합 테스트에 `testing.Short()` 가드
- [ ] E2E는 핵심 플로우에 집중함
- [ ] 테스트 데이터 격리
- [ ] 테스트는 사용자가 기대는 동작이 바뀔 때만 실패함: 레지스트리 개수·메시지 문구·버전 리터럴은 원천(레지스트리, 상수)에서 읽고, 출력 전체 비교는 프로젝트의 단일 갱신 명령으로 다시 기록하는 golden 파일에 둠
- [ ] CI에서 전체 스위트 실행
- [ ] 런타임·경로·보안 변경은 stand-in이 아닌 production entrypoint를 기본 설정으로 지나는 시나리오가 하나 이상 있음 (stub만으로 얻은 통과는 그 변경의 증거가 아님)
- [ ] 검증되지 않은 변경 경로와 남은 위험을 기록함
