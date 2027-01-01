# Changelog — autopus-adk

All notable changes to this project will be documented in this file.

## [Unreleased]

- **새 회귀 테스트를 쓰기 전에 같은 실패를 잡는 기존 검사를 확인할 수 있습니다.** [테스트 범위와 비용 판단](docs/design/test-value.md)
  - `auto verify test-plan`이 기존 후보를 찾고, 지정한 Go 테스트가 같은 결함을 감지하는지 비교합니다.
  - 외부 명령의 실패를 빈 결과로 처리하는 테스트를 부채 검사에서 차단합니다.
  - `auto verify mutate --compare-existing`이 기존 테스트 대비 신규 테스트의 추가 탐지와 중복 검토 후보를 보고합니다.
  - `auto verify timings`이 Go 테스트 시간과 반복 준비 후보를 분석합니다. 명시적으로 요청하면 준비 비용을 재측정합니다.

- **신뢰한 GitHub Actions 실행에서 통과한 Go 패키지를 Stop이 재사용할 수 있습니다.** [설정과 검증 범위](docs/design/verify-workspace.md)
  - `auto verify ci-go`가 남긴 실행 기록과 현재 트리, 워크플로, 잡, Go 환경, 패키지 범위를 비교합니다. 증거가 부족하면 전체 테스트를 로컬에서 실행합니다.
  - 저장소별로 직접 켜는 기능입니다. 변경한 테스트와 변경 전 실패 비교, 필수 QA는 로컬에 유지합니다.

- **부채 검사와 Stop 실행 기록의 신뢰성을 개선했습니다.** [검사 시간과 상태 확인](docs/design/verify-workspace.md)
  - Go 테스트 헬퍼의 채널 수신문에서 부채 분석기가 중단되던 문제를 고쳤습니다.
  - 색인 미완료와 검사 오류를 Stop 출력과 `--last`에 표시합니다. 부채 판정이 빠진 실행은 리뷰 통과 근거로 쓸 수 없습니다.
  - 실행 중이거나 비정상 종료된 검증에 이전 통과 기록이 표시되지 않습니다.
  - 삭제된 테스트와 수정한 테스트가 섞여도 남은 테스트의 변경 전 비교를 진행합니다.

- **요청 한 줄에서 시작해 실제 Chromium으로 웹 QA를 실행합니다.** [실행 예시와 안전 범위](docs/design/qa-automation.md)
  - `auto qa go --request "..." --browser http://localhost:3000 --auto`는 인수 조건마다 화면을 관찰하고 다음 행동을 선택합니다. 새로운 브라우저에서 기대 결과를 검증하고 반복되는 단정 실패는 수정 브랜치에서 재검증합니다.
  - `--check-only`로 제품 변경 없이 실행하고, 저장한 시나리오는 `--browser-replay`로 다시 검사할 수 있습니다.

- **모델과 추론 강도는 사용자의 도구 설정을 따릅니다.** [리뷰 설정](docs/quality.ko.md)
  - 코드 리뷰, 탐색 QA, 프론트엔드 QA(frontend-specialist), UX 판정에 모델을 강제로 배정하지 않습니다. 새 프로젝트에는 역할별 모델표를 쓰지 않습니다.
  - `auto quality review code`와 `auto quality review spec`으로 코드와 설계 문서 리뷰에만 각각 모델을 지정할 수 있습니다. `inherit`로 되돌립니다.
  - 실제 배정이 없는 역할 6개를 실행 계획과 비용 추정에서 제외했습니다. `auto react apply`는 사용자의 기존 Git stash를 꺼내지 않습니다.

- **변경 전 테스트를 직접 확인한 근거를 리뷰에 남길 수 있다.** [허용 조건과 사용법](docs/design/verify-workspace.md)
  - Node의 명시적 건너뛰기, 이름 있는 export 로드 오류, 변경 전에도 통과한 테스트를 구분한다. 필수 QA와 동일 트리 검증은 유지한다.
  - `auto verify stop`이 열린 입력을 무한정 기다리던 문제를 고쳤다. 재시도 한도에 도달해도 `--last`에 실패한 시험 이름을 표시한다.

- **Vitest 변경 전 검증에서 npm 준비 단계와 jest-dom 단정 실패를 인식한다.** [검증 범위](docs/design/verify-workspace.md)
  - 준비 명령이 의존성을 수정할 때는 복사본을 사용한다. 종료 코드와 별도의 JSON 보고서를 대조하며 명시적으로 분리한 Node 테스트도 파일별로 검증한다.

- **워크스페이스에서 변경한 저장소별로 QA를 실행하고, Full 검증 증거를 확인한다.** [설정과 명령](docs/design/qa-automation.md)
  - 위험 경로는 작은 변경도 Full로 올리고, 명시적으로 연결한 회귀 시나리오는 변경 범위에 맞춰 선택한다.
  - 수동 항목을 실행형·GUI 검사에 연결하고 확인한 버그를 회귀 항목으로 남긴다.
  - 릴리즈 필수 여정과 전체 실행 증거를 확인하고 실행률, 실패 비율, 경과 시간을 구분해 보고한다.

- **혼합 프로젝트에서 실행하지 않은 웹 테스트를 이전 코드에서도 통과했다고 보고하던 오류를 고쳤다** ([#507](https://github.com/autopus-ai/autopus-adk/issues/507), [판정 기준](docs/design/verify-workspace.md)).
  - 루트에 테스트가 없으면 변경 파일이 속한 워크스페이스 패키지에서 실행한다. Go 테스트 결과와 Vitest 파일별 실행 증거를 분리하고, 환경 오류와 미실행은 미검증으로 표시한다.

- **CI 대기 시간과 러너 사용량을 나누고, 전체 검사로 선택 실행의 누락을 확인한다.**
  - `auto ci report`는 관측된 선행 경로, 반복 준비, 샤드 편차, 캐시 복원·재생성 비교와 패키지·테스트별 시간을 표시한다.
  - `auto ci select`는 기준 커밋과 실제 의존성으로 테스트를 예측하고 전체 검사와 대조한다. 필수 검사와 이전 실패를 유지하며 누락된 실패를 보고한다.
  - `auto ci advise`는 로컬 검사를 먼저 실행하고 동일한 변경의 기존 실행, 재시도 여부와 프로젝트별 시간 예산을 확인한다. 원격 작업을 직접 실행하지 않는다.
  - ADK의 테스트 샤드 도구에서 과거 실행 시간에 따른 배분을 기존 배분과 비교할 수 있다.

- **같은 트리의 push 전체를 중복 시간으로 계산하던 문제를 수정했다** ([#504](https://github.com/autopus-ai/autopus-adk/issues/504), [사용 예](docs/design/ci-reuse.md)).
  - `auto ci report`는 재사용 후보, 실행 전 대기, 실제 경과 시간, job 실행 시간 합계를 구분한다. `--job-evidence`로 확인된 공통 검증 시간만 제시한다.
  - 검사 범위나 환경을 확인하지 못하면 반복 시간은 미상으로 남기고 전체 push 생략을 권하지 않는다.

- **기본 커버리지 목표를 없애고 변경한 동작의 회귀를 확인한다** ([#505](https://github.com/autopus-ai/autopus-adk/issues/505), [근거와 이행 방법](docs/design/test-effectiveness.md)).
  - `workflow.coverage_threshold` 생략과 0은 진단 전용이다. 기존 양수는 유지한다. ADK CI는 함수별 커버리지를 보고하고 `auto debt check --tests-only`로 새 무단정·상시 skip 테스트를 차단한다.
  - Go에서는 같은 단순 판정 호출을 정답으로 쓰거나 고정 입력 길이만 확인하는 테스트도 찾는다. 수치와 무관하게 실패한 테스트 명령은 실패로 판정한다.
  - `auto verify red`는 의도한 단정이 실패한 뒤 원본 테스트를 다시 실행한다. 패닉과 원본 재실행 실패를 탐지 성공으로 인정하지 않는다.

- **디자인 원칙이 에이전트에게 전달되고, 화면은 설명보다 보여 주기를 따른다** (#502). [설계](docs/design/show-dont-tell.md)
  - `source_of_truth`가 있으면 `auto design context`에서 `DESIGN.md` 본문이 빠지던 오류를 고쳤다. `DESIGN.md`가 항상 먼저 나오고,
    `First Principle`·`원칙` 절은 분량 제한과 관계없이 모두 나온다. 빠진 절은 이름을 알려 주며, `auto design pack`도 원칙을 보여 준다.
  - `auto design init`의 `DESIGN.md`와 `ux-first`·`frontend-verify`·`ux-validator`에 "설명하지 말고 보여 주기" 기본 원칙을 넣었다.
    `ux-validator`는 글 없이도 판단할 수 있는지(`glance`)를 함께 채점한다. 프로젝트의 `DESIGN.md`가 항상 우선한다.
  - `auto design text`가 화면별로 보이는 글자 수를 전후로 비교하고 크게 늘면 경고한다.
  - `lint.shared_components`에 선언한 공통 부품을 우회해 라이브러리 부품을 직접 쓰는 새 파일을 `auto debt check`와 Stop 훅이 막는다.
    이미 우회하던 파일은 막지 않는다. 의도한 사용은 `autopus:allow shared-component <이유>`로 남긴다.
  - 사용자가 같은 디자인 지적을 두 번 하면 `DESIGN.md`의 원칙으로 올리자고 제안한다.

- **릴리스 직전에야 드러나던 결함을 작업 중에 잡는다** (#500). [설계](docs/design/late-findings.md)
  - `auto impact`가 바뀐 화면·API 경로·fixture에 걸리는 Playwright spec을 실행 단계로 보여 주고, 직접 영향을 전체 목록과 나눈다.
    응답 타입에 필드가 늘었는데 fixture가 그대로면 알려 주며 Stop 훅도 경고한다. 파일이 많은 변경에서 걸리던 시간도 줄였다.
  - 변경에서 추가하거나 고친 Go 테스트가 건너뛰어지면 "증명되지 않음"으로 보고 Stop 훅이 한 번 막는다. CI에서는
    `auto debt check --test-log`로 확인한다. 의도한 건너뛰기는 `autopus:allow skipped-test <이유>`로 남긴다.
  - 같은 타입의 값을 옮기면서 일부 필드를 빠뜨린 Go 코드를 `partial-copy`로 막는다. 구조체에 필드를 추가하면 그 필드를 빠뜨리는
    기존 복사도 찾는다. 의도한 누락은 `autopus:allow partial-copy <이유>`로 남긴다.
  - `auto verify red`는 망가뜨린 구현에서 테스트가 **기대한 메시지로** 실패하는지 확인하고, 준비 오류와 빌드 실패를 다른 종료 코드로 구분한다.
  - `.autopus/concepts.yaml`의 역할에 `states`와 `columns`를 적으면 소유자 밖에서 그 상태를 바꾸거나 판단하는 코드가 실패한다.
    `auto debt concepts --sites`가 그 지점을 모두 나열한다.
  - `auto review check`는 통합 브랜치에 병합된 브랜치마다 통과한 리뷰가 있는지 확인한다.

- **CI가 맡는 테스트를 로컬에서 되풀이하지 않는다**: Claude Code 세션이 전체 스위트나 패키지 전체를 돌리려 하면 그 저장소의 PR
  workflow를 읽어, 같은 테스트를 CI나 Stop hook이 돌릴 때만 거절하고 좁은 명령을 알려 준다. 설정은 필요 없다. 손으로 짠 Go 변이
  루프는 `auto verify mutate`로 안내한다. `AUTOPUS_TEST_REASON='<사유>'`로 한 번 실행하고, `hooks.test_gate: false`나
  `AUTOPUS_TEST_GATE=off`로 끈다. `auto verify policy`가 적용 상태를 보여 준다. [설계](docs/design/test-gate.md)
- **`auto ci report`가 느린 단계와 제안을 보여 준다**: job 안에서 시간을 가장 많이 쓰는 단계를 찾고 finding마다 개선 제안을 붙인다.
  workflow는 바꾸지 않는다.
- **자동 디스크 회수가 스크래치패드를 훑지 않는다**: 지우지도 않을 폴더 전체를 매번 읽어 공용 기계의 CPU를 썼다. `auto qa exec`의
  케이스 안에서는 자동 회수를 띄우지 않아, 케이스가 끝난 뒤 남아 도는 프로세스가 생기지 않는다.
- **큰따옴표 안의 `$(…)`를 셸처럼 읽는다**: 커밋 메시지나 PR 본문에 적힌 명령을 디스크·CPU 게이트가 실행으로 오해하던 오류를 고쳤다.

- **UI 디자인은 레퍼런스부터 시작한다**: 새 화면·흐름·개편이면 에이전트가 요청 없이도 실제 제품 화면을 조사하도록 항상 적용되는
  규칙과 `ux-first` 스킬을 바꿨다. Stop 게이트는 화면마다 열리는 스크린샷이 있는 제품 레퍼런스 2개를 요구하고, 기존 화면을
  크게 다시 쓴 변경도 확인한다. `auto ux refs --kind product|docs-ui`는 `--screenshot`, `--observed`, `--adaptation`이 없으면 거절한다.
- **주석·승인 절차를 없앴다**: 결과는 채팅에 이미지로 보여 주고 의견도 채팅으로 받는다. `auto ux serve`, `notes`, `approve`와
  `auto ux start --choice`를 제거했다. 이전 버전에서 승인한 화면은 계속 통과한다. `auto harness metrics --json`의 UX 항목은
  `researched`, `waivers`, `blocks`다.

- #495 화면별로 실제 UI 관찰과 디자인 결정, 누락과 열리지 않는 캡처를 상태 출력과 검토 페이지에 표시한다. 승인 절차와 최대 8개 자료 예산은 유지한다.
- #496 수정 커밋의 진입점 기록과 Go 컨텍스트 누락 위험을 경고한다. 선언한 소유자 위반과 반복된 구조 결함을 검사하고 실제 테스트 경로와 재현 결과 변화를 확인한다. [사용법](docs/fix-evidence.md)

- 검증된 수정 기록에 기대값과 실제값이 있으면 리뷰와 CI가 통과한 뒤 격리된 Eval 후보로 연결한다. 승격은 별도 검토를 거친다.
- `auto experiment compare`로 기준 커밋, 실험 대안, 별도 최종 구현을 같은 실행 조건에서 비교하고 관련 사례의 재발과 정량 목표를 확인한다.
- `auto verify mutate --test-value`, `auto harness report --rule-evidence`, `auto telemetry models`로 테스트별 변이 탐지, 규칙 축소 시 손실, 기록된 모델별 품질과 자원 사용량을 분석한다.
- CI 로그의 줄 버퍼를 재사용하고 진단 문자열 변환을 줄여 긴 로그의 메모리 할당을 줄였다.

- 구현 전 `auto impact --find`로 공통 구현과 호출 경로를 찾고, Go·Python·TypeScript·Rust의 짧은 판정식 복제를 검사한다.
- `auto harness feedback`에서 GitHub CI의 실패·수정 후 통과·동일 커밋 재시도와 사용자·리뷰 지적을 원인별로 확인한다. 승인된 변경의 CI가 통과하면 개선 후보를 만들며 중단 시 `--resume`으로 재개한다.
- 규칙별 재발 건수와 사람이 판정한 오탐률을 측정하고, 검토가 필요한 규칙을 제안한다. 적용과 폐기에는 사용자 승인이 필요하다.

- **시안 선택과 승인을 연결한다** (#489). `auto ux start --choice`로 선택을 표시하고 `auto ux serve --wait`로 첫 승인이나 의견을 세션에 전달한다. 검토한 화면 범위·선택·시안이 달라지면 기존 승인이 만료된다. 정적 미리보기에서 오버레이 외의 스크립트를 제한한다.
- **같은 규칙의 중복 구현을 검사한다**. 구현 전 원인을 추적하고 리뷰에서 관련 경로를 재검증한다. `auto debt check`와 Stop 훅은 같은 Go 패키지 안의 짧은 판정 함수 복제도 검사한다.
- **리뷰 결과를 다음 구현에 반영한다**. Codex의 최종 리뷰를 수집하고 `auto harness metrics`에서 공통 경로 준수율과 미판정 건수를 구분한다. CI 통과 후 병합 전 검사에서 반복 사례가 있으면 개선 후보 작성과 반증을 시작한다. 규칙 적용은 사용자 승인 후에 진행한다.

- Antigravity CLI(`agy`)를 세션 실행, 작업 실행, 명시적 대체 에이전트와 활동 보고서에서 지원한다. 임시 복사본에서 실행하고 권한 거부를 실패로 기록한다.
- 체크포인트 복구와 인계, 작업 경로 소유권과 의존 관계, 병렬 읽기 작업, 작업별 토큰·비용·재시도 집계를 추가했다.
- 워크스페이스 상태와 명시적 중첩 저장소, 변경 영향 분석, 선별 검증, 안전한 성공 기록 재사용을 지원한다.
- Doctor의 실패 판정과 엄격한 종료 코드, 업데이트 전후 파일별 진단, OMP 설치 검증·갱신·정리, OpenCode 버전 조회 실패 시의 변경 오탐을 개선했다.
- QA 실행 파일을 격리해 재사용하고 JSON·JUnit 출력, 실패 재실행, 중단 복구, 요구사항별 근거 추적을 지원한다. 생성 단계에도 시간 제한을 적용한다.

- **Codex 설정의 여러 줄 배열을 온전히 갱신한다**. Context7의 `args`가 여러 줄이면 첫 줄만 교체해
  나머지 인수가 TOML에서 키로 읽히던 오류를 고쳤다. 미리보기와 워크스페이스 사전 검사에서도 실제 설정을
  병합하고, 최종 TOML이 잘못되면 쓰기를 거부한다. 0.60.8이 기록한 체크섬과 일치하는 파일에서
  기본 Context7 인수가 그대로 중복된 경우에만 갱신 중 중복을 복구한다.

- **Codex도 대기 약속을 남기고 종료하기 전에 한 번 더 확인한다** (#482). Stop과 SubagentStop에서 같은 턴에 결과를
  확인하게 하며, 하위 에이전트가 이어서 작업하는 동안 실행 표시를 유지한다. 예약 깨우기는 Claude Code에서만 지원한다.

- **rewake가 멈춘 세션을 실제로 깨우고, 결과를 못 받은 팀원을 리드에게 알린다** (#482, 2026-12-13): `auto verify rewake`는 훅
  시작 때 transcript 크기를 잰 뒤 그 뒤에 쓰인 user/assistant 줄을 "세션이 깨어남"으로 읽었는데, Claude Code가
  transcript를 100ms 배치로 기록해 멈춘 턴의 마지막 응답이 측정 직후에 써지면 첫 poll에서 조용히 종료했다(실제 세션에서
  12-12 07:26 UTC 이후 깨움 0회, 리드와 팀원이 5시간 멈춤). 이제 멈춤 시각보다 앞선 timestamp의 줄은 깨어남으로 세지
  않는다. 또 팀원(agent team)이 떠 있으면 같은 대기가 `AUTOPUS_REWAKE_TEAM_MINUTES`(기본 10분)부터 2분마다 팀원을
  점검해, statusline과 같은 판정(#465)으로 "시작한 실행은 끝났는데 결과가 전달되지 않은 채 idle"인 팀원이 있고 리드가
  idle이면 리드를 깨워 그 팀원에게 SendMessage하게 한다. 일하는 중이거나 끝난 팀원은 리드를 깨우지 않고, 같은 멈춤으로는
  한 번만 깨운다(`<session>.rewoke-team`).

- **순환 테스트 후보를 보고한다** (#483). `auto debt`와 `auto debt check`가 Go, TypeScript·JavaScript,
  Rust에서 제품 매핑과 같은 원천을 쓰는 테스트를 `circular-test`로 표시한다. Rust는 인라인 및 분리된
  테스트 모듈을 지원한다. 관련 mirror 선언의 `pinned-by`도 함께 표시한다. 후보는 baseline이나 Stop
  차단에 포함되지 않는다. [검출 범위와 한계](docs/design/circular-test.md)를 참고한다.

- **체크리스트가 매핑 테스트를 순환 테스트로 만들도록 읽히지 않게 한다** (#483, 2026-12-13): 구현 체크리스트 5번의
  "기대값은 원천에서 읽으라"가 매핑·판정·허용 목록 테스트에도 적용되는 것처럼 읽혀, 테스트가 검증 대상과 같은 상수로
  기대값을 만들고 매핑이 틀려도 통과했다. 5번은 자주 바뀌는 값(개수, 버전, 늘어나는 목록)에만 원천을 쓰고 매핑 결과는
  독립 리터럴과 양방향 집합 비교로 쓰라고 좁혔고, 4번에 같은 순환 테스트를 넣었다. 리뷰어 지침, verification 스킬,
  `auto debt` churned-pin 힌트, pinned-by 선언 문서에도 같은 구분을 적었다.

- **Go toolchain을 1.27.5로, golang.org/x/net을 v0.64.0으로 올린다** (2026-12-11): 새로 공개된 GO-2026-7052(ReverseProxy trailer 전달의
  과도한 CPU), GO-2026-7051(IDNA 처리의 과도한 CPU), GO-2026-7049(HTTPS 프록시 HTTP/2 연결 풀 오분류),
  GO-2026-7038(encoding/json 오류의 과도한 메모리)이 go1.27.4와
  x/net v0.62.0의 `auto` 코드 경로에서 호출되어 Dependency Vulnerability Check가 실패했다. 올린 뒤 govulncheck는 취약점
  0건이다. 릴리즈 빌드(`.goreleaser.yaml`), 릴리즈 준비 스크립트, canary helper 설치 스크립트의 toolchain 고정도 함께
  옮겼으므로 다음 `--apply` 전에 canary helper를 다시 설치해야 한다. x/crypto는 x/net 요구로 v0.60.0이 됐다.

- **값이 바뀔 때마다 고쳐 쓰던 테스트 줄을 원천에서 읽게 한다** (2026-12-10): churned-pin이 찾은 비릴리스 Go 테스트의
  고정값(에이전트·규칙·skill·workflow 개수, 모델 이름, 프리셋 차이 수, 훅 개수, 표의 변경 표시 수, OMP 순서)을 정규
  에이전트 레지스트리, content 소스, `WorkflowSpecs`, 모델 상수에서 계산하거나 이름 집합으로 비교하고, effort 선택지
  전체는 golden 파일(`UPDATE_GOLDEN=1`)로 옮겼다. 영역마다 제품 변조로 원래 테스트가 잡던 것을 여전히 잡는지,
  정당한 변경(에이전트·규칙 추가, 모델 이동)에서는 통과하는지 확인했다. `auto` 문맥 사실의 golden 탐지는 공유 golden 도우미(`internal/goldenfile`처럼 기록 스위치를 상수로 읽는 패키지)를 들여오는 테스트에
  그 스위치(`UPDATE_GOLDEN=1`)를 안내한다. 릴리스 셸 테스트 9개와 gh mock 2개는 좌표를
  `scripts/companion-release/tests/testdata/release-coordinate.sh` 하나에서 읽어, 좌표 이동 때 테스트 쪽에서 바뀌는 줄이
  96줄에서 4줄로 줄었다. 일부러 남긴 34줄은 이유와 함께 `.autopus/debt/false-positives.tsv`에 선언했다.

- **`auto debt` 보고가 orphan을 baseline 대비 새 항목으로 세지 않는다** (2026-12-10): orphan 측정을 켠 `auto debt`가
  uncalled-code를 모두 `new:`로 나열했다(ADK에서 `new since it: 271` 중 269개). orphan은 보고 전용이라 baseline에 기록되지
  않으므로 비교에서 새 항목이 아니다. `auto debt check`와 Stop hook은 orphan을 측정하지 않으므로 바뀌지 않는다.
- **`auto debt`가 리터럴만 거듭 고친 테스트 줄(`churned-pin`)을 보고한다** (2026-12-10): 최근 90일의 git 기록에서
  문자열·숫자 리터럴만 바뀐 편집이 3번 이상인 테스트 줄(릴리스 버전, "agent 17개" 같은 개수, UI 문구를 손으로 고정한 줄)을
  지금 줄 번호와 함께, 가장 많이 고친 줄부터 보여 준다. 줄은 줄 번호가 아니라 텍스트로 따라가므로 브랜치가 섞여도 맞고, 모양이
  바뀌면 횟수가 다시 시작하며, 이름이 바뀐 파일도 따라간다. golden·`testdata` 파일과 주석 줄은 세지 않는다. 고칠 방법(진실의
  원천에서 기대값 얻기, 문구 대신 오류 종류 비교, 출력 전체를 한 명령으로 갱신하는 golden으로 옮기기)을 함께 알린다. 보고 전용이라
  `auto debt check`·baseline·Stop hook은 세지 않는다. `--no-churn`으로 끄고 `--churn-days`·`--churn-min`으로 기준을 바꾸며,
  남겨야 하는 고정값은 `.autopus/debt/false-positives.tsv`에 key(줄의 모양, 파일·줄 번호 없음)와 이유로 선언한다. 위치
  열이 그 파일·줄에 묶고, 파일 이름이 바뀌면 따라간다. 같은 텍스트의 줄 여러 개는 따로 세고, 지운 줄·모양이 바뀐 줄·지운 파일은
  기록이 끝나며, TS 템플릿·Python f-string의 식, 줄 끝 주석은 리터럴로 보지 않는다. 사용자의 git 설정(접두어, 문맥 줄,
  `GIT_DIFF_OPTS`)과 공백 있는 경로, 하위 폴더의 pytest 파일도 다루고 snapshot은 제외한다. ADK에서는 43개 파일 154줄,
  약 2초가 걸렸다.
- **golden 파일을 스위치 하나로 다시 기록한다** (2026-12-10): 새 `internal/goldenfile`이 저장소의 golden 테스트
  (quality_compose 표, TUIUX base golden, PANERM S16 parity, e2e version 출력)를 맡는다. `UPDATE_GOLDEN=1 go test -tags e2e ./...`나
  `make golden`(이를 쓰는 패키지의 golden 테스트만)이 모두 다시 기록하고, 바이트가 바뀐 파일만 쓴다. `CI`가 설정된 실행에서
  기록을 요청하면 테스트가 실패한다. 예전 스위치 `-update`, `-update-compose-table`, `TUIUX_WRITE_GOLDENS=1`,
  `AUTOPUS_PANERM_S16_CAPTURE=1`은 폐기 예정 별칭으로 계속 동작하고, `make update-golden`은 `make golden`을 부른다.
  배경과 다음 단계는 `docs/design/test-maintenance.md`에 있다.

- **구현 체크리스트에 "바뀌어도 되는 것을 고정하는 테스트" 분류를 더한다** (2026-12-10): 다섯째 분류
  `change-detector-test`는 테스트를 이번 변경이 만든 동작과 사용자가 겪을 수 있는 확인된 버그(버그 하나에 회귀 테스트
  하나)로 제한하고, 레지스트리 개수·메시지 문구 전체·버전이나 릴리스 좌표·생성된 표면 전체를 고정하지 말고 기대값을
  원천(레지스트리, 상수)에서 읽거나 오류의 종류·코드·핵심 구절 하나로 비교하며, 출력 전체 비교는 golden 파일과 단일 갱신
  명령에 두라고 적는다. reviewer는 이 분류를 `class: change-detector-test`로 태그하고 `auto harness metrics`가 센다.
  reviewer agent의 Tested 기준, verification 스킬의 회귀 확인, testing-strategy 체크리스트도 같은 범위 제한으로 고쳤다.
  `auto update` 뒤 새 세션부터 적용된다.

- **`auto debt orphans`가 다른 곳에 마운트된 그룹의 라우트와 `{name}` 자리표시자 호출을 따라간다** (2026-12-10): 핸들러가
  넘겨받은 그룹(`h.RegisterRoutes(group)`)에 등록한 라우트를, 그룹을 만들어 넘긴 호출에서 접두어를 따라가 전체 경로로
  해석하고 그 경로로 알린다(파일이 달라도, 필드·생성자로 받는 타입을 따라 메서드를 찾는다). 클라이언트 경로의
  `{action}`·`${route}` 같은 자리표시자는 라우트의 리터럴 세그먼트 하나를 대신하되, 같은 리터럴이 둘 이상 맞을 때만
  (`/workspaces/{id}/symphony/{action}`은 `symphony/enable`을 부르고 `/messages/{id}`는 `messages/search`를 부르지 않는다)
  센다. id 이름의 자리표시자는 라우트 파라미터만, 테스트 지원 파일(e2e 탐침)의 자리표시자는 리터럴을 대신하지 않고,
  정적 라우트가 있으면 같은 호출을 파라미터 라우트의 호출로 세지 않는다. `{}/api/...`처럼 포맷한 base 뒤 경로도 읽는다.
  호출 쪽 세그먼트와 라우트 쪽이 모두 와일드카드일 때만 맞던 우연한 일치는 더 세지 않아, 백엔드에서 그렇게 가려지던
  라우트 19개가 새로 보고된다(그중 `recurring-intents/:scheduleId` 두 개는 데스크톱이 `format!("{}/{}", base, id)`로
  부르는데 리터럴이 없어 정적으로 볼 수 없다).
- **`auto debt orphans`가 SQL 문자열 연결 안의 호출을 호출로 센다** (2026-12-10): 여러 줄에 걸친 Go raw 문자열과
  JavaScript 템플릿 리터럴의 상태를 줄 사이로 이어 읽는다. 전에는 줄마다 문자열 상태를 새로 시작해, `` `SELECT ...` +
  fn(x) + ` ...` ``나 raw 문자열 다음 인자 `` )`, ws, fn()) ``처럼 raw 문자열 안에서 시작하는 줄의 코드와 문자열이
  뒤바뀌었다. 호출은 문자열로 건너뛰고 SQL 본문에 쓴 이름은 호출로 세서, 부르는 함수를 uncalled로 알리고(백엔드 29개)
  SQL 주석에만 나오는 이름은 놓쳤다. 템플릿 리터럴의 `${...}`는 코드로 읽고, 백틱이 든 정규식 리터럴은 건너뛴다.
- **릴리즈 Go 테스트가 현재 좌표를 한 곳에서 읽는다** (2026-12-10): `internal/companionmanifest`와
  `pkg/companionmanifest`의 릴리즈 계약 테스트가 현재 tag·version·phase와 직전 릴리즈의 측정 핀을 리터럴로 반복하지
  않고, append-only 계보 표 `releasePhases`의 마지막 행과 `release_coordinate_current_test.go`의 직전 핀 선언에서 읽는다.
  workflow·스크립트가 다른 좌표를 말하면 테스트는 전처럼 실패한다. 좌표 이동이 바꾸는 Go 파일은 14개 226줄에서 좌표
  선언과 계보 이력 4개 38줄로 줄고, 좌표가 들어간 테스트 이름(`ExactA59…` 등)은 `Current`로 바뀐다.
- **`auto debt`의 오탐을 한 파일에 선언한다** (2026-12-10): `.autopus/debt/false-positives.tsv`의 한 줄(`key<TAB>location<TAB>other_location<TAB>reason`)이
  `duplicate`·`parallel`·`orphan` 항목 하나를 오탐으로 선언한다. key는 항목의 key이고 NUL은 `\u0000`(또는 `\x00`)으로 쓴다.
  duplicate·parallel key에는 경로가 없고 orphan은 파일을 빼고 종류와 이름(함수 이름, route 경로)으로 맞추므로, 줄이나
  파일을 옮겨도 선언이 유지된다. 한 줄은 항목 하나만 선언한다(위치 열의 파일에 있는 항목을 먼저 고른다). 그래서 같은 모양
  쌍의 양쪽은 줄이 하나씩 필요하고, 나중에 생긴 세 번째 복사본은 새 부채로 잡힌다. 선언된 항목은 `auto debt`,
  `auto debt check`, `auto debt orphans` 출력에서 빠지고 `auto debt baseline`이 `--force` 없이 baseline에서 지운다.
  baseline에 아직 남은 선언 항목은 비교에서 빼서, 그 옛 자리가 새 복사본을 면제하지 못한다. 이유가 빈 줄, 열이 모자란 줄,
  선언할 수 없는 종류의 key는 `bad-declaration`으로 거부되어 아무것도 선언하지 않는다. 더 이상 아무것도 맞추지 않는 줄도
  `bad-declaration`("matches no item; remove the row")으로 알리며, duplicate·parallel 줄은 `auto debt check`·
  `auto debt baseline`·Stop hook을 막고, orphan 줄(잘못된 줄 포함)은 orphan처럼 `auto debt`·`auto debt orphans`에서 보고만 한다.
  BOM은 무시하고 header 줄은 어디에 있어도 건너뛴다. 등록된 경로로 쓴 route 줄(`/:id/incidents`)은 orphan이 마운트된
  전체 경로(`/api/v1/x/:id/incidents`)를 보고해도 계속 맞는다.
  `auto debt check --keys`는 새 항목을, `auto debt --keys`와 `auto debt orphans --keys`는 모든 선언 가능한 항목을 이유 칸이
  빈 줄로 출력해 복사할 수 있게 한다. 형식과 이유는 `docs/design/debt-declarations.md`에 있다.
- **백그라운드 실행이 끝난 뒤 잠든 세션을 깨운다** (2026-12-09): Claude Code Stop hook에 `auto verify rewake`를
  `asyncRewake`(timeout 3600초)로 더한다. 턴이 백그라운드 작업(팀원 제외)이나 외부 일을 두고 한 약속을 남기고 예약된
  깨우기 없이 끝나면 뒤에서 기다리다가, 20분(`AUTOPUS_REWAKE_MINUTES`, 최대 50) 안에 세션이 다시 멈추지 않고 세션
  기록에 새 프롬프트·작업 알림·응답도 없고 2분 넘게 조용하면 exit 2로 세션을 깨워 무엇을 기다렸는지(`language.ai_responses` 언어) 알리고 끝났는지
  확인하게 한다. 같은 세션의 나중 stop이 기다림을 넘겨받고, 같은 작업 묶음에는 한 번만 깨운다. 에이전트 팀 팀원은
  Stop이 아니라 SubagentStop을 돌리므로 `TeammateIdle` hook `auto verify teammate-idle`을 더한다. 팀원의 마지막 메시지가
  깨울 것 없는 약속이면 exit 2로 계속 일하게 하며, 같은 메시지에 한 번, 팀원당 한 시간에 세 번까지만 막는다. 끄려면
  `AUTOPUS_REWAKE=off`, `AUTOPUS_WAITER_STOP=off`. hook이 앞에서 도는 `claude -p`에서는 기다리지 않는다. `auto update` 뒤
  새 세션부터 적용된다.
- **디스크 lease 대기자도 선착순으로 들어가고, 같은 세션의 같은 대상 중복 lease를 거부한다** (2026-12-09): `--need`만 준
  대기자도 대기표를 받아 먼저 줄 선 디스크 대기자가 남아 있는 동안 들어가지 않는다. 전에는 5초마다 polling하다 공간이
  빈 뒤 먼저 polling한 쪽이 들어가서, 팀이 정한 순서를 믿을 수 없었다. `--cpu`도 준 요청은 두 줄에 서되 지금 기다리는
  자원의 줄에서만 앞사람으로 세서, 한 자원의 막힘을 다른 자원만 원하는 요청에 넘기지 않는다. 디스크만 준 대기표는
  `.dwait` 접미사를 써서 이전 `auto`가 CPU 대기자로 세지 않고, 대기자의 aging 간격을 대기표에 남겨 설정이 다른
  프로젝트끼리도 순서가 엇갈리지 않는다. 죽은 대기자는 바로 빠지고, 파일 시스템보다 큰 `--need`는 바로
  exit 1로 거부한다. 같은 세션(`CLAUDE_CODE_SESSION_ID`, 없으면 `CODEX_THREAD_ID`)이 같은 빌드 대상(`CARGO_TARGET_DIR`,
  없으면 `--dir`이나 작업 디렉터리)에 디스크 lease를 하나 더 요청하면 기존 lease의 pid·label·경과 시간을 알리고 끝나기를
  기다리라고 안내하며 새 종료 코드 4로 거부한다. CPU만 쓰는 lease는 검사하지도 세지도 않는다. Claude Code 하위
  에이전트는 부모의 세션 ID를 쓰므로 같은 대상의 하위 에이전트끼리도 중복이 된다. lease로 감싼 명령 안에서 잡는 lease는 예외이고, `AUTOPUS_LEASE_ALLOW_DUPLICATE=1`로 끌 수 있다. 대기자는 디스크
  줄의 순서를 알리고, `auto disk status`는 lease와 대기자의 세션(앞 8글자)과 대상, 디스크 대기 순서를 보여 준다.
- **오래된 autopus.yaml이 업데이트를 막지 않는다** (2026-12-09): 2026-08 이전에 만든 `autopus.yaml`의 최상위 `router:`(모델
  티어)와 `telemetry:` 블록을 은퇴한 키로 다룬다. 전에는 엄격한 로더가 `field router not found`로 파일을 거부해 `auto update`
  자체가 돌지 않았다. 이제 로드할 때 무시하고 한 줄로 알리며, `auto update`가 두 블록을 지우고 지운 키를 적는다. 알림 문구는
  "the orchestra pane backend was retired" 대신 "this version no longer reads them"으로, update·doctor 문구는
  "retired orchestra keys" 대신 "retired keys"로 바뀐다(doctor JSON check ID는 그대로).
- **새 화면은 승인된 프로토타입부터 만든다** (2026-12-06): `auto ux` 명령군(start, refs, serve, notes, approve, status,
  waive)과 core 스킬 `ux-first`. 새 화면·흐름마다 레퍼런스를 한 번 최대 8개 조사하고(Mobbin MCP가 있으면 그것, 없으면 웹
  검색과 Playwright 스크린샷), 디자인 토큰으로 만든 HTML 프로토타입 하나(변형 최대 2개)를 `auto ux serve`의 127.0.0.1
  서버에서 사람이 요소에 메모를 달고 승인한다. 승인은 프로토타입 파일마다 sha256을 남기고 바뀌면 무효가 된다. Stop hook이
  새 화면 파일(프레임워크별 기본 규칙 또는 `ux.screen_globs`)을 승인·면제 없이 더한 변경을 막는다(`ux.gate: block|warn|off`,
  세션당 최대 3번). 면제는 `auto ux waive --reason` 또는 `autopus:ux-exempt <이유>` 주석. `auto harness metrics`가
  프로토타입·수정 라운드·승인·면제·차단을 센다. 새 최상위 키 `ux`는 init이 쓰지 않으며, 이 키를 적으면 오래된 `auto`는
  파일을 거부한다.
- **구현 체크리스트가 효과가 있는지 리뷰 지적으로 잰다** (2026-12-05): 하네스 관찰이 끝난 독립 리뷰 보고(판정이 있는 것)마다
  지적 수와 분류별 수를 현장 지표 로그(git 공통 디렉터리)에 남긴다. 분류는 리뷰어가 지적 줄에 쓴 `class:` 태그
  (`symlink-write`, `tracked-overwrite`, `external-format`, `vacuous-check`, `other(<라벨>)`)로만 정하고, 태그가 없으면
  `unclassified`로 센다. Stop hook의 리뷰 지시가 태그를 요구한다. `auto harness metrics`가 리뷰별 지적 수, 분류별 합계,
  여러 리뷰에서 나온 체크리스트 분류(lint 후보), 반복되는 other 라벨(새 항목 후보)을 보이고, 리뷰 10개 전에는 기준선
  안내를 붙인다.
- **불안정 테스트 장부** (2026-12-05): Stop hook이 실패한 Go 테스트를 HEAD에서 두 번 다시 돌릴 때 한 번은 실패하고 한 번은
  통과한 테스트를 커밋·시간과 함께 기록한다. `auto verify flakes --ci`는 gh로 재실행되어 통과한 CI 실행의 앞선 시도
  로그를 읽어 같은 커밋에서 실패 후 통과한 테스트를 기록한다. `auto verify flakes`와 `auto harness metrics`가 2회 이상
  기록된 테스트를 처음·마지막 날짜와 함께 보인다. 보고만 하며 격리하지 않는다. gh가 없거나 오프라인이면 그렇게 알리고
  기록된 것만 보인다.
- **새 프로젝트는 검증 핵심만 설치한다** (2026-11-27): 새 최상위 키 `machine_ops`. `auto init`이 새 프로젝트에
  `machine_ops: false`를 쓰고, 그러면 디스크 게이트, 자동 디스크 회수, `disk-triage`·`ci-optimize` 스킬이 빠진다. 키가
  없는 기존 프로젝트는 지금처럼 모두 켜져 있다. `hooks.disk_gate`·`disk.reclaim.auto`를 직접 적으면 그 값이 이기고,
  `skills.compiler.bundles: [ops]`로 두 스킬만 다시 넣을 수 있다. 이 키를 모르는 오래된 `auto`는 파일을 거부한다.
- **Antigravity CLI에도 Stop hook 검증을 건다** (2026-11-27): `.agents/hooks.json`의 Stop에 `auto verify stop --dialect agy`를
  등록한다. agy의 camelCase 입력(`conversationId`, `cwd`, `fullyIdle`, `terminationReason`)을 게이트 입력으로 바꾸고, 막을 때는
  `{"decision":"continue","reason"}`로 답한다. `fullyIdle`이 false이면 기다리고, `NO_TOOL_CALL`(정상 종료)이 아닌 종료는 판단하지
  않는다. agy 1.5.18을 LLM gateway와 가짜 모델 서버로 실제 실행해, 실패한 테스트를 `continue`로 돌려보내고 다음 stop에서 끝나는
  것을 확인했다. 입력에 마지막 응답이 없어 언어 검사와 응답 줄 표식은 적용되지 않는다.
- **큰 기능은 설계 결정을 1쪽 노트로 남긴다** (2026-11-27): autonomy 규칙에 새 명령·패키지·하위 시스템이면
  `docs/design/<feature>.md`에 결정, 이유, 기각한 대안을 적으라는 문장을 더했다. 작은 변경은 지금처럼 커밋과 PR에 남긴다.
  sticky 규칙 본문 4000바이트 상한에 맞춰 다른 문장을 줄였다. 첫 노트는 `docs/design/harness-feedback.md`.
- **다른 언어로 쓴 진행 메모를 턴이 끝나기 전에 바로 알린다** (2026-11-27): `auto verify language --note`를 Claude Code
  PostToolUse hook(모든 도구)으로 등록한다. 방금 쓴 진행 메모가 `language.ai_responses`가 아니면 다음 메모부터 그 언어로
  쓰라고 맥락에 한 번 더한다. 막지 않고, 메모 하나에 한 번만 알린다. Stop hook의 언어 검사는 그대로 마지막 안전망이다.
  한 세션에서 Stop hook이 언어로 막은 일이 20번 넘게 있었다: 첫 영어 메모 뒤에 이어지는 메모가 모두 영어였다.
- **Codex에도 Stop hook 검증을 건다** (2026-11-27): `auto verify stop`과 `auto verify language`를 `.codex/hooks.json`의 Stop
  이벤트에 등록한다. Codex의 Stop 입력(`session_id`, `cwd`, `stop_hook_active`, `last_assistant_message`)과 `{"decision":"block"}`
  응답이 Claude Code와 같다. Codex는 백그라운드 작업을 알려 주지 않아 `SubagentStart`/`SubagentStop` hook(`auto verify
  stop --subagent start|stop`)으로 실행 중인 하위 에이전트를 기록하고, 게이트는 그동안 기다린다(2시간 지난 기록은 버린다).
  Codex 세션은 `auto harness` 측정에 넣지 않는다. Codex는 프로젝트 hook을 `/hooks`에서 신뢰해야 실행하고, hook이 바뀌면 다시
  승인해야 한다. 언어 검사는 마지막 응답만 본다. Antigravity(다른 입출력 형식)와 OpenCode(차단형 Stop 없음)는 아직 아니다.
- **`auto harness report`가 승인한 규칙의 효과를 보여 주고, 초안 비용을 줄인다** (2026-11-27):
  - 승인한 규칙마다 그 패턴이 나온 세션 비율과 세션당 시간을 승인 전후로 비교한다. 승인 뒤 세션 5개부터 판정하고,
    5분의 1 이상 줄지 않으면 retire 후보로 표시한다.
  - provider가 빈 임시 git 저장소에서 초안을 쓰고 반증한다. claude 초안이 약 5.1만에서 1.1만~2만 토큰으로 줄었다. codex는
    git 저장소 밖에서 실행을 거부하므로 저장소로 만든다.
- **하네스가 자기 시간 낭비를 재고 규칙 후보로 만든다** (2026-11-27): `auto harness`.
  - Claude Code Stop hook이 세션 기록을 백그라운드로 읽어 테스트 대기, 리뷰, 고친 것 없는 반복 리뷰, 이유별 Stop hook 차단,
    timeout을 `.autopus/runtime/harness/`에 쌓는다. 모델 호출이 없고 hook의 결과를 바꾸지 않는다. 400MB 넘는 기록도
    매번 새로 붙은 부분만 읽는다.
  - 세션 3개 이상에서 나온 패턴은 같은 백그라운드 실행이 provider 하나로 규칙 초안을 쓰고 다른 provider에게 반증을 맡긴다.
    그 provider들의 세션은 다시 기록되지 않는다.
  - `approve`(사람)는 git 디렉터리 안의 반증 기록을 확인한 뒤 `.claude/rules/harness-lessons.md`를 다시 쓴다. `retire`는
    규칙을 뺀다. `AUTOPUS_HARNESS_FEEDBACK=off`로 끈다.
- **검증 라운드는 기본으로 리뷰만 돌린다** (2026-11-24): Pilot C에서 결과를 바꾼 단계는 독립 리뷰뿐이었고, 놓친 결함
  18개 중 11개는 외부 도구의 의미가 필요해 리뷰어가 실제 프로그램을 실행해서야 찾았다. 시나리오 QA는 3번 모두 실패했고
  헌트는 결과를 바꾸지 못했다.
  - light 라운드의 hook 메시지는 리뷰만 지시한다. reviewer는 포그라운드로 돌고, 메인 에이전트는 같은 턴에서 결과를 기다린다. 변경이 외부
    프로그램이나 형식(셸, CLI 플래그, git, 파일 형식, 프로토콜)을 흉내 내면 같은 입력으로 실제 프로그램을 돌려 비교하고,
    실행으로 재현한 finding만 보고한다. 보안·데이터 손실 경로나 사용자 요청이면 규칙에 따라 크기와 관계없이 시나리오 QA와
    헌트를 더한다.
  - full 라운드(40줄 이상 또는 새 제품 파일)는 같은 리뷰에, 사용자가 실행할 수 있거나 보안·데이터 손실 경로에 닿는 변경이거나
    사용자가 요청했을 때만 시나리오 QA(`auto qa intent` → `auto qa go --no-loop` → `auto qa exec --all`)와 헌트를 더한다.
  - autonomy 규칙, 루트 안내 문서, reviewer 에이전트(Claude·Codex·Gemini)를 같은 내용으로 바꿨다. `AUTOPUS_FOLLOWUP=off`와
    세션당 한 라운드는 그대로다.
- **예산보다 긴 Go 패키지가 Stop hook을 매번 막지 않고, 끝나지 않은 테스트를 통과로 보고하지 않는다** (2026-11-22):
  - 예산 안에 실패가 없고 테스트가 계속 끝나는 스위트는 막지 않는다. 같은 트리는 다시 돌리지 않고 노트만 다시 보낸다.
    검증 라운드는 "tests did not finish within the budget"라고 말한다.
  - 마지막 단계 창의 절반 동안 진척이 없는 테스트나 패키지는 hang 의심으로 트리마다 한 번만 막는다. 가장 오래 멈춘 것을
    먼저 보여 준다. 같은 트리의 다음 stop은 막지 않고, 통과로 기록하지 않는다. 끝난 테스트가 없는 패키지, 취소(SIGINT/SIGTERM),
    확인하지 못한 test-first도 기록하지 않는다.
  - 새 설정 키 `hooks.verify_stop_budget`(1m~30m, 기본 8m): `auto update`가 Claude Code hook과 omp extension에 `--budget`으로
    넘기고, timeout(예산 + 90초, 최소 600초)도 함께 옮긴다. 다음 세션부터 적용된다. `--budget` 없이 실행된 게이트는 이 키로
    예산을 줄이기만 한다. 이 키를 모르는 예전 `auto`는 `autopus.yaml`을 읽지 못하므로, 키를 쓰기 전에 그 파일을 읽는 모든
    기계의 `auto`를 올린다.
- **공유 기계에서 lease 밖의 무거운 명령을 load로 막는 CPU gate** (2026-11-20): 기본 꺼짐. 기계 단위 환경 변수
  `AUTOPUS_CPU_GATE=on`으로 켜는 것을 권한다. 설정 키 `hooks.cpu_gate: true`도 쓸 수 있지만(환경 변수가 이긴다), 이 키를
  모르는 오래된 `auto`는 키가 든 `autopus.yaml`을 거부하므로 그 파일을 읽는 모든 `auto`가 새 버전일 때만 쓴다. 켜면 disk
  gate hook이, CPU lease가 돌거나 기다리는 동안 lease의 입장 검사가 대기자를 세울 상황이면 CPU lease 밖에서 CPU를 쓰는
  명령을 막고 `auto disk lease --cpu N -- <command>`로 안내한다. CPU lease도 대기자도 없으면 load가 높아도 통과시킨다.
  입장 검사는 1분 load에 최근 grant 몫을 더한 값을 `disk.lease.max_load_ratio` × 논리 CPU와 비교한다. 막는 명령은
  컴파일·테스트, 린터·타입 검사기·테스트 러너, 스위트를 돌리는 `auto qa`·`auto checklist run`·`auto workflow gate`,
  `--cpu` 없는 lease이다. 패키지 설치, `npx playwright install`, checkout은 막지 않고 here-document 본문은 명령으로 읽지
  않는다. 설정은 cwd에서 위로 가장 가까운 `autopus.yaml`에서 읽는다. `cpu_gate`만 켜도 hook이 등록되고,
  `disk_gate: false`면 디스크 검사만 빠진다.

- **릴리스 전 리뷰에서 나온 교훈 순환과 낡은 하네스 경고의 결함을 고친다** (2026-11-18):
  - 낡은 하네스 경고: manifest를 실제로 쓰는 경로가 생성 버전을 기록하지 않아, 릴리스 빌드에서는 `auto update` 뒤에도 경고가 사라지지
    않을 뻔했다. manifest는 일반 파일만 상한을 두고 읽고, `0.51.8-3-g…` 같은 빌드는 비교하지 않는다.
  - 후보 id: id가 파일 이름과 다르거나 형식이 틀린 후보는 거부한다. 이전에는 `../`가 든 id로 프로젝트 파일을 덮어쓸 수 있었다.
  - 승인 확인: 파일에 적힌 상태만 믿지 않고, 초안 작성자가 아닌 provider의 `survived` 판정이 있고 `refuted`가 없는지 확인한다.
    승인 대기열은 승인하면 실행될 verify 명령을 보여 준다.
  - diff 읽기: 공백·한글 경로, `diff.mnemonicPrefix`, 변경이 넣은 `-diff` 속성, `++`로 시작하는 추가 줄, 아주 긴 줄을 견딘다.
  - 실행 기준과 위치: `run`의 기본 기준은 `origin/HEAD`(없으면 HEAD)이다. 어느 하위 폴더에서 실행해도 작업 트리 최상위를 쓴다.
  - verify 명령: 시간이 다 되면 자식 프로세스까지 끝낸다. 출력은 64KiB까지 받는다. 시간 초과와 실행 불가(exit 126/127)는 오류로
    분류한다. 적중 기록을 쓰지 못하면 경고만 하고 결과는 그대로 둔다.
  - 기록 단계: 생성된 안내는 숨김 명령 `auto learn` 대신 `auto checklist record`를 부른다. 초안 provider는 세션 환경에서 감지한다.
    verify 없는 점검은 침묵을 이유로 퇴역 후보가 되지 않는다. 반증 중에 사람이 내린 결정은 덮어쓰지 않는다. 반증 프롬프트는 교훈
    텍스트를 데이터로 구분해 넘긴다.
  - 문서: README와 docs/README.ko.md에 순환을 설명하는 절을 더했다. `ci-optimize` 스킬은 lease 메모리 기준의 1/8 축소를 반영한다.

- **검사를 통과하고도 놓친 결함이 조건부 점검으로 자라는 순환** (2026-11-18): 세션에서 나온 사고 교훈은 지금까지 사람이 세션
  사이에서 전달할 때만, 그리고 항상 켜진 skill 문장으로만 하네스에 들어갔다. 이제 다음 순환이 돈다.
  - 기록: `auto checklist record`가 놓친 검사(`--missed-by`)와 diff 조건(`--when-path`/`--when-keyword`)을 남긴다.
    숨김 명령 `auto learn record --type escape`도 같은 저장소에 쓰지만, 생성된 안내는 `auto checklist record`만 부른다.
    검증 라운드 안내가 세션에 이 기록을 맡긴다.
  - 후보: `auto checklist propose`가 서로 다른 커밋에서 반복됐거나, 재현 명령이 수정 전 실패·수정 후 통과한 교훈만 관찰 모드
    후보로 만든다. 나머지는 `후보 조건 미충족` 또는 `재현 실패`로 보고한다.
  - 반증: `auto checklist refute`가 초안을 쓴 provider와 다른 review provider에게 반증을 묻는다. 반증된 후보는 승인 대기열에서
    빠진다. 다른 provider가 없으면 후보는 대기 상태로 남는다.
  - 결정: `approve`·`reject`·`promote`·`retire`는 사람의 결정이다. 승인된 점검은 관찰 모드로 들어간다.
  - 적용: `auto checklist run`은 기준 커밋 트리의 점검만, diff 조건에 맞을 때만 적용한다. 그래서 변경이 자신을 평가하는 점검을
    바꿀 수 없다. 관찰 모드는 잡아도 실패시키지 않고, 강제 모드는 실패시킨다.
  - 정리: `auto checklist status`가 승인 대기열, 승격 제안, 그리고 최근 50번 적용되는 동안 잡은 것이 없는 퇴역 후보를 보고한다.
- **설치된 하네스가 실행 중인 auto보다 오래되면 세션에 알린다** (2026-11-18): 새 릴리스의 규칙은 각 프로젝트에서 `auto update`를
  돌려야 설치되는데, 이를 알려 주는 것은 손으로 돌리는 `auto doctor`뿐이었다. 그래서 v0.51.7의 규칙이 설치되지 않은 세션이 그
  규칙을 모른 채 일했다. 이제 manifest가 생성한 auto 버전(`generator`)을 기록하고, Claude Code의 UserPromptSubmit hook이 그 값을
  실행 중인 버전과 비교해 다르면 `auto update`를 권하는 한 문단을 붙인다. 개발·dirty 빌드에서는 비교하지 않는다.
- **새 작업은 문서 묶음이 아니라 사용자 요청에서 시작한다** (2026-11-18): router의 `planned` 경로와 autonomy 규칙이 이제 구현 전에
  `auto qa intent`로 요청에서 인수 기준을 쓰고 필요한 설계 결정만 적으라고 말한다. 전체 SPEC(`auto spec new`, `auto spec review`)은
  사용자가 요청할 때만 쓴다. "설계부터" 요청에서 세션이 네 문서 SPEC과 세 provider 토론 리뷰로 가던 경로를 막는다.

- **SPEC 품질 검사와 리뷰가 바뀐 입력을 받는 기존 게이트와 실제 진입점 증거를 묻는다** (2026-11-17): SPEC·리뷰·단위 테스트가 모두
  통과한 변경이 깨끗한 기계의 첫 실제 실행에서 모든 작업을 거부당한 사례가 있었다. 요구사항이 정한 값을 기존 정책 게이트가
  거부했는데, 리뷰는 코드를 SPEC에 대어 보고 테스트는 그 게이트에 닿지 않는 대역을 썼다. 이제 spec-quality의 Q-CORR-05가 바뀐
  입력을 소비하는 기존 게이트 목록을 요구하고, 런타임·경로·보안 SPEC은 lean이어도 Risk-First Integration Probe를 생략하지 못하며
  stub만으로 얻은 증거는 PASS가 되지 않는다. review·testing-strategy는 게이트를 건너뛰는 테스트 대역을, secure-hunt와 review는
  권한 있는 코드가 덜 신뢰받는 쪽이 쓸 수 있는 경로를 따라가는 위협(심볼릭 링크 교체, TOCTOU)을 점검한다.

- **lease의 기본 여유 메모리 기준이 작은 기계에 맞춰 줄어든다** (2026-11-15): `disk.lease.min_free_mem_gb`의 기본값 8 GiB는
  큰 공용 기계를 기준으로 정한 값이라, 16 GiB runner에서는 기준과 `--mem 6G`의 합이 실제 가용 메모리(유휴 때 약 12.6 GiB)를
  넘었다. 그래서 그런 lease가 매번 `--wait` 15분을 다 기다린 뒤 lease 없이 실행됐다. 이제 키와 `AUTOPUS_LEASE_MIN_FREE_MEM_GB`가
  둘 다 없으면 기준을 전체 메모리의 1/8로 제한한다(16 GiB → 2 GiB, 64 GiB 이상은 8 GiB 그대로). 명시한 값은 그대로 쓴다.

- **light 라운드를 일찍 받은 세션은 기능이 커지면 full 라운드로 한 번 승급한다** (2026-11-13): 검증 라운드는 세션당 한 번이라,
  여러 턴에 걸쳐 기능을 키우는 대화형 세션은 첫 턴의 작은 변경으로 light 라운드를 쓰고 나면 커진 기능이 full 라운드(요청 기반
  시나리오)를 받지 못했다. 이제 light 라운드 뒤 제품 코드가 40줄 이상 더 늘거나 제품 파일이 생기면 full 라운드를 한 번 더 받는다.
  light 라운드의 지적을 고친 것만으로는 승급하지 않는다. 세션 상태는 `<tier> <lines> <newfiles>`로 기록하고, 예전 형식(`1 light`)은
  이미 라운드를 받은 것으로 본다. full 기준 40줄은 세 저장소의 최근 머지 PR 600개로 확인해 유지한다(150줄로 올리면 라운드 비용은
  5~7%만 줄고 기능 추가 PR의 17~27%가 시나리오 생성을 건너뛴다).

- **QA가 정책 일치와 비효율을 검증하고, 사용자 시나리오부터 돌리며, 검증 라운드가 기본으로 켜진다** (2026-11-13):
  - qa-hunt에 `policy_mismatch`와 `inefficiency` oracle을 더했다. `policy_mismatch`는 제품 정책(SPEC·문서·`--help`·비즈니스 규칙)이나
    프로젝트 규칙(`CLAUDE.md`·`AGENTS.md`·rules)을 `policy.source`·`policy.quote`로 원문 그대로 인용해야 하고, `auto qa hunt verify`가
    인용이 그 파일에 실제로 있는지 확인한다. `inefficiency`는 숫자로 된 `measure`(metric·threshold·observed·basis)가 있어야 한다.
    근거가 빠지면 invalid다. 잴 수 없는 지적은 `.autopus/qa/hunt/observations.md`에 남고 report에는 링크만 실린다.
  - `/auto qa` 기본 흐름이 사용자 시나리오(`auto qa intent` → 시나리오 실행) 다음 헌트의 두 단계가 됐다. `auto qa go --no-loop`는
    컴파일까지만 해서, 커밋하지 않은 작업 트리에서 `auto qa exec --all`로 시나리오를 돌릴 수 있다(loop는 dirty tree를 거부한다).
  - `auto qa intent` 질문의 선택지마다 `details` 설명이 붙고, autonomy 규칙은 질문할 때 선택지마다 무엇이 만들어지는지·장단점·되돌리기
    쉬운지를 적게 한다. Codex·OpenCode의 `AGENTS.md` 사본도 같다.
  - `auto verify stop`의 검증 라운드가 기본으로 켜진다(`AUTOPUS_FOLLOWUP=off`로 끔). 줄 수 대신 제품 코드의 바뀐 코드 줄(파일 크기 한도가 세는 모든 언어,
    테스트·주석·빈 줄·문서·설정·생성 파일 제외)을 세어, 없으면 라운드가 없고, 1~39줄이면 light(기존 시나리오 재실행·리뷰·verify 모드), 40줄 이상이나 새
    제품 파일이면 full(intent·시나리오·리뷰·헌트)이다. 빌드 도구가 없는 언어의 변경도 라운드를 받는다. 경로는 git의 NUL 구분
    목록에서 얻어 rename(`git mv`든 그냥 `mv`든)·권한 변경·줄바꿈 변환·공백/비ASCII 경로·`diff.mnemonicPrefix`가 새 파일로 잘못 세지 않고, 테스트 판정은 언어별
    관례를 따른다(Go는 `_test.go`만). 세션당 한 번이고, 다른 세션이 이미 라운드를 돌린 같은 트리는 건너뛰며, 상태를 기록하지 못하면
    라운드를 건너뛴다. git이 diff를 내지 못하면 0줄이 아니라 full로 본다. 라운드가 막을 때도 버전·secret 경고가 system
    message로 남고, omp 확장도 block일 때 경고를 알린다.

- **비밀값 가림 범위를 넓히고, 런타임 상태를 사용자 전용 디렉터리에 둔다** (2026-11-12):
  - `pkg/secretscan`이 따옴표 안 공백이 있는 값, Authorization 헤더의 scheme 뒤 자격 증명, Cookie 헤더 전체,
    curl 사용자 자격 증명, OpenPGP 개인 키 블록, Slack·Stripe·Google API·GitLab·npm 토큰과 JWT를 가린다.
    upstream 탐지 표는 그대로 두고 별도 표로 더했다. 선형 시간 테스트는 1배와 4배 입력을 비교해 부하에 덜 흔들린다.
  - `auto verify stop`의 세션 상태와 worker 정책 캐시가 공용 temp 대신 사용자 cache 디렉터리(`autopus/verify-stop`,
    `autopus/worker-policy`)를 쓴다. 디렉터리는 0700, 현재 사용자 소유, symlink 아님을 확인한 뒤 쓰고, 파일은 임시 파일과
    rename으로 쓰며 symlink를 따라 읽지 않는다.
  - 호출하는 곳이 없던 legacy worker의 PreToolUse hook 설치 코드를 지웠다. legacy `auto worker`가 실제로 적용하는 정책은
    TimeoutSec과 Codex OS sandbox이며, AllowedCommands·DeniedPatterns·AllowedDirs는 `auto worker validate`로 검사할 때만
    쓰인다는 점을 `SecurityPolicy` 주석에 적었다.

- **Claude haiku 등급을 Haiku 5.5로 올리고 effort를 받게 한다** (2026-11-12): haiku 등급의 모델은
  `claude-haiku-4-5`에서 현행 `claude-haiku-5-5`로 바뀐다. Haiku 5.5는 effort `low`~`max`를 받으므로 haiku
  에이전트도 Claude Code effort Select에 나오고, 고른 effort는 에이전트 파일의 `effort:` 줄로 쓰인다. 리뷰 탭과
  `auto quality review model claude claude-haiku-5-5`, judge 모델도 effort를 유지한다. 고르지 않으면 지금처럼
  effort 줄을 쓰지 않아 모델 기본값(medium)을 따른다. `claude-haiku-4-5`를 직접 지정하면 예전처럼 effort를 뺀다.
  비용 추정 단가는 Haiku 5.5 기준(100K 토큰 이하 $0.10/$0.50 per MTok)이다.

- **리뷰어 단계는 모든 품질 선택 뒤에, update는 바뀐 기본값만 한 번 묻는다** (2026-11-12): 여러 CLI 리뷰의 model은
  `auto init`에서 "고급 → 구성 편집 → 멀티프로바이더 리뷰"를 지나야만 닿았고 Ultra·Balanced에서는 보이지 않았다. 이제
  review gate가 켜져 있고 provider가 둘 이상이면 품질을 무엇으로 골랐든 리뷰어 단계가 나와 CLI마다 참여 여부, 지금
  model과 바꾸기, judge를 묻는다. claude 리뷰 model은 고른 preset의 reviewer model을 따른다(balanced
  `claude-opus-5-5`, ultra `claude-fable-5-1`, 둘 다 max). 리뷰 설정은 한 곳에만 둔다: model은
  `orchestra.providers.<p>`, 참여 CLI는 `spec.review_gate.providers`, judge는 `spec.review_gate.judge`이고, `auto
  orchestra review`도 review gate의 목록과 judge를 읽는다. 그래서 리뷰어 단계에서 끈 CLI는 `/auto review`에서도
  빠진다. 새 설정은 `orchestra.commands.review.providers`를 쓰지 않는다. `auto update`는 대화형 터미널에서 바뀐
  기본값(예: `claude 리뷰 model claude-opus-5-5 · max → claude-fable-5-1 · max`, ADK가 쓴 orchestra review 목록)만
  줄로 보이고 한 번 묻는다. 전체 편집 화면은 새 `--configure-models`로 연다. `--yes`·CI·TTY가 아닌 입력은 같은
  줄을 안내로만 쓴다. 직접 고른 model·목록·judge는 줄에 나오지 않고 옮기지 않는다.

- **모델 선택 화면에서 은퇴한 역할·명령을 걷어내고 문구를 사실대로 고친다** (2026-11-12): `auto init`의 Quality
  Mode 선택지는 이제 각 preset이 4개 에이전트에 주는 tier를 설정에서 읽어 보여 준다(예: `Balanced — reviewer,
  qa-explorer: opus · frontend-specialist, ux-validator: sonnet`). 예전 "strict review, high coverage"는 preset이
  하지 않는 일이었다. Review Gate 단계는 "Require human review before merging" 대신 여러 CLI 리뷰를 켠다고 말하고
  감지한 CLI를 보여 준다. balanced 설명의 "UX 검증은 경량 모델"은 사실(Sonnet)대로 고쳤다. `orchestra.commands`
  기본값에서 은퇴한 `plan`·`brainstorm`을 뺐다. 두 명령은 그대로 돌고, brainstorm은 설정이 없어도 debate를 쓴다.
  `auto update`는 ADK가 쓴 값 그대로 남은 두 항목만 지우고 한 줄로 알린다. 리뷰 탭에서 끈 provider는 orchestra
  review·secure와 `auto spec review --multi`에서 계속 돈다. OMP 역할-모델 표와 balanced rung 표에서는 아무도 부르지
  않는 여섯 역할(architect, debugger, deep-worker, devops, perf-engineer, spec-writer)을 뺐다. 그 이름으로 쓴
  `role_model_policy` 핀은 task(planner 행)로 해석돼 계속 유효하다.

- **릴리즈 좌표 이동을 측정 한 번과 적용 한 번으로 끝낸다** (2026-11-11): A44, A45, A46 이동은 매번 한 시간쯤
  손으로 고쳤다. `advance-release-coordinate.sh`가 바꾸는 파일은 replace 대상 16개와 receipt 표뿐이었고, 나머지 26개 파일
  (validate-source.sh의 phase 행과 ancestor 핀, 계보 선언 핀 11개와 분기, phase 목록, upgrade canary·preflight·
  Homebrew 전임자 핀, 현재 좌표를 고정한 테스트, runbook 두 개)은 손으로 고쳤다. A46 때는 일괄 치환이 이력 주석
  ("v0.51.4 ruleset was the 34th")까지 바꿔 되돌려야 했다. 이제 `measure-published-release.sh vX`가 게시된
  릴리즈를 읽기만 해서 핀을 JSON 하나로 낸다. release id, 게시 시각, asset 수, tag object, commit, tree,
  checksums.txt와 아카이브 네 개, 아카이브 안 darwin manifest 두 개, 증거 태그, tap head, Cask·Formula blob이
  들어간다. 내려받은 바이트, API digest, checksums.txt를 서로 대조하고, 태그 서명을 R2 trust root로 검증하고,
  조상 관계를 확인한다. 하나라도 어긋나면 멈춘다. 그 JSON을
  `advance-release-coordinate.sh vX A{n} vY A{n+1} --measurements FILE`에 주면 43개 파일을 모두 옮긴다.
  `advance-release-coordinate-rules.pl`에 파일마다 옮기는 방식을 적었다. 이력 줄은 사건 내용으로 찾아서
  남긴다. 그다음 템플릿으로 새 runbook을 만들고, 이전 runbook에 gh로 잰 게시 기록을 넣는다. A46 부모
  `04bafae0`에서 A45 → A46을 다시 돌리면 코드 파일 43개가 실제 커밋 `795a40f9`와 바이트 단위로 같다.
  게시된 FROM은 측정 없이 옮기지 않는다는 guard는 그대로다. 옮기는 법: `docs/runbooks/release-coordinate-move.md`.

- **로컬은 바뀐 범위만, 전체 스위트는 PR CI가 판정한다** (2026-11-11): 여러 세션과 CI runner가 한 기계를 나눠 쓰는 환경에서 에이전트가 PR CI와 같은 전체 테스트·integration 스위트를 로컬에서 다시 돌려 같은 일을 두 번 하고 다른 작업까지 느리게 했다. verification 스킬에 기준을 둔다: PR CI가 전체 스위트를 돌리는 저장소에서는 로컬에서 바뀐 패키지·RED·바꾼 계약을 겨냥한 테스트·빌드·린트만 돌리고, 전체 스위트는 CI 결과로 판정하며 `Not-tested`에 남긴다. CI가 없거나, CI에서만 나는 실패를 진단하거나, 사용자가 요청할 때는 예외다.

- **`auto disk lease --cpu`가 기계에 여유가 있으면 병렬로, 없으면 우선순위대로 들여보낸다** (2026-11-11):
  24코어·128 GiB 공유 Mac에서 lock 하나로 줄 세운 무거운 작업 다섯 개가, load average 9/24에 메모리 51%가 비어
  있는데도 하나 뒤에서 기다렸다. 슬롯만으로는 한가한 기계와 바쁜 기계를 구별하지 못하고, 다른 세션과 CI runner는
  lease 없이 기계를 쓴다. 이제 맨 앞 대기자는 슬롯이 비어도 1분 load average가 `disk.lease.max_load_ratio`
  × 논리 CPU(기본 0.85)를 넘는 동안 기다린다. 최근 허가분 중 아직 load average에 드러나지 않은 몫(60초 시간 상수의
  지수 감쇠)을 더해 세므로 한꺼번에 들어가도 넘치지 않는다. 새 `--mem SIZE`(예: `8G`, 기본 없음)는 메모리를 예약하고,
  가용 메모리에서 도는 lease들의 `--mem` 예약을 뺀 값이 자기 `--mem`과 `disk.lease.min_free_mem_gb`(기본 8)의
  합 이상이어야 들어간다. macOS에서는 커널 메모리 압력이 critical인 동안에도 기다린다. 값은 프로세스를 띄우지
  않고 읽고(macOS `sysctl`의 `vm.loadavg`·`hw.memsize`·`kern.memorystatus_level`, Linux `/proc/loadavg`·
  `MemAvailable`), 2초 안팎(±25% jitter)마다 다시 본다. 기계별로 `AUTOPUS_LEASE_MAX_LOAD_RATIO`·
  `AUTOPUS_LEASE_MIN_FREE_MEM_GB`가 키를 덮어쓴다. `auto disk status`와 timeout 줄은 막은 이유를
  `waiting: load 22.1 > 20.4`, `waiting: mem 6.2 GiB < 8+4 GiB`처럼 보여 준다. 바닥선과 함께 기계 메모리를 넘는
  `--mem`은 바로 exit 1이다. 도는 lease가 없는데 load만으로 맨 앞 대기자가 `disk.lease.max_load_wait_minutes`
  (기본 10) 넘게 막히면 한 번에 하나씩 그냥 들여보내고 `lease_forced` 이벤트로 남긴다. 우선순위·aging·FIFO는
  그대로이고, 값을 읽지 못하면 슬롯만으로 판단한다. Windows는 이전처럼 lease 없이 실행한다. 옮기는 법:
  무거운 작업을 lock 하나로 줄 세우는 셸 wrapper는 `auto disk lease --cpu N --mem SIZE --priority … -- cmd`로
  바꾼다. `ci-optimize`·`disk-triage` 스킬도 이 동작을 안내한다.

- **Go toolchain을 1.27.4로 올린다** (2026-11-11): 2026-11-11 공개된 GO-2026-6859(net/http, HTTP/1 서버가 MaxBytesReader 헤더 경합으로 죽음)가 go1.27.3의 `auto` 코드 경로에서 호출되어 Dependency Vulnerability Check가 실패했다. go1.27.4에서 수정됐고, 올린 뒤 govulncheck는 호출되는 취약점 0건이다. 릴리즈 빌드와 canary helper의 toolchain 고정도 함께 옮겼다.

- **`auto ci report`로 CI 병목을 재고, `auto disk lease --cpu`로 공유 기계의 CPU를 나눈다** (2026-11-11):
  CI를 고치기 전에 재는 일은 `gh api`와 jq를 손으로 이어 붙여야 했다. `auto ci report`는 사용자의 `gh` 로그인으로
  jobs API 타임스탬프(`filter=all`)만 읽어 job별 실행·대기 중앙값/p90, event별 끝-끝 시간, runner별 busy 분/일,
  실패·취소·재실행 분, PR run이 이미 시험한 tree를 다시 돈 push run, 새 push 뒤에도 끝까지 돈 PR run을 계산하고,
  로컬 workflow lint(`timeout-minutes` 누락, PR concurrency 누락, push·release·`workflow_call`까지 취소하는 group,
  fork PR이 닿는 self-hosted job, PR head를 checkout하는 `pull_request_target`, PR lane과 라벨을 공유하는 release
  job)를 더해 심각도와 분/일 순으로 보여 준다. 요청은 예산(기본 1000)과 동시 4개로 묶이고, run이 많으면 고르게
  표본을 뽑아 보정 비율을 적는다. GitHub Actions에는 job 우선순위가 없으므로 같은 기계의 경합은 기계에서 나눈다.
  `auto disk lease --cpu N -- <cmd>`는 CPU 슬롯 N개를 예약하고(기본 슬롯은 논리 CPU 수,
  `disk.lease.cpu_slots`), 명령에 `AUTOPUS_LEASE_CPUS=N`과 `GOMAXPROCS=N`(이미 정했으면 그대로)을 넘긴다.
  runner는 job을 병렬로 시작하고 무거운 단계만 우선순위대로 들어간다. `--priority interactive|ci|background`
  (기본 ci, GitHub Actions에서는 PR·merge_group이 interactive, schedule이 background)가 높은 class부터, 같은 class는
  선착순으로 들여보내고, 대기자는 `disk.lease.aging_minutes`(기본 10)마다 한 class씩 올라 굶지 않는다. 도는 holder는
  끊지 않는다.
  `--wait`가 다하면 exit 3이다. 여러 runner 계정은 `AUTOPUS_LEASE_DIR`나 `disk.lease.dir`로 sticky 공유
  디렉터리를 함께 쓴다. `auto disk status`는 CPU holder와 대기열을 보여 준다. `--need`·`--for`만 쓰는 기존 디스크
  lease는 그대로 동작한다. `ci-optimize` 스킬은 `auto ci report`를 첫 단계로, CPU lease를 공유 기계 대책으로
  안내한다. GitHub Actions 예:

  ```yaml
  - name: Test
    run: auto disk lease --cpu 8 --wait 30m --label test -- sh -c 'go test -p "$AUTOPUS_LEASE_CPUS" ./...'
  ```

- **에이전트가 기억한 옛 버전 대신 현재 버전을 쓰게 한다** (2026-11-11): 하네스 없이 구현하면 에이전트는
  언어·프레임워크·DB·이미지 버전을 학습 때 기억한 대로 고정한다(`postgres:13`, `"react": "^18"`, `go 1.22`,
  `node:20-alpine`). 모델에게 부탁하는 대신 결과를 기계적으로 확인한다. 새 `auto deps latest <생태계>:<이름>`은
  Go 모듈(GOPROXY), npm, PyPI, crates.io, Docker Hub 공식 이미지, Go·Node·Python 툴체인(go.dev, nodejs.org,
  endoflife.date)에서 pre-release를 뺀 최신 stable을 출처 URL·조회 시각과 함께 보여 주고, Node는 active LTS도
  보여 준다. `auto deps outdated [--dir] [--json]`은 직접 의존성, 툴체인 고정, Dockerfile·compose·Kubernetes의
  이미지 태그를 current/minor-behind/major-behind(N)/unknown/skipped로 나눈다. `auto verify stop`은 빌드 전에
  이번 턴이 HEAD 대비 새로 추가하거나 바꾼 고정만 보고, 최신 stable보다 릴리스 라인이 통째로 뒤처진 항목이 있으면
  한 번 돌려보낸다(`hooks.version_stop.max_major_behind`, 기본 0). 건드리지 않은 오래된 의존성은 지적하지 않는다.
  일부러 고른 버전은 답변의 `version-pin: <name> <reason>` 한 줄이나 manifest 줄의 `version-pin:` 주석으로
  통과한다. 조회는 전체 10초 deadline, 요청당 5초, 동시 4개, 24시간 디스크 캐시로 돌고, 오프라인·사설·느린
  레지스트리는 경고만 남긴다. `GOPRIVATE`·`GONOPROXY`·`GONOSUMDB`에 걸린 Go 모듈은 공개 proxy로 보내지 않는다.
  `AUTOPUS_VERSION_STOP=off` 또는 `hooks.version_stop: false`로 끈다. 조회 절차, 메이저 업그레이드 순서, 런타임
  LTS 기준, 의도된 고정 방법을 담은 `stack-freshness` 스킬을 core 스킬로 설치한다.

- **CI 비용·속도 최적화 스킬 `ci-optimize`를 더한다** (2026-11-11): CI가 느리거나 비쌀 때 에이전트가 일반 기법부터 적용하면 엉뚱한 곳을 고치기 쉽다. 이 스킬은 순서를 준다: jobs API 타임스탬프로 job별 대기·실행 시간과 runner별 점유율을 재고(폐지된 timing API 대신), 병목을 대기·실행·중복·버린 시간으로 분류해 가장 큰 것 하나부터 고친 뒤 같은 방법으로 다시 잰다. PR 한정 concurrency(reusable workflow 접두사 포함), 트리 해시 기준 push 재사용, job 단위 경로 필터와 필수 체크 집계, self-hosted의 host 로컬 캐시와 macOS 과다 할당, 디스크, timeout 위생, public repo fork PR과 `pull_request_target` 경계를 담는다. 측정 스니펫은 실제 저장소에서 돌려 확인했다. core 스킬로 설치한다.

- **디스크 하네스: 무엇이 늘었는지 보여 주고, 공간이 모자랄 때 무거운 명령을 막고, 끝난 작업을 작업 중에
  정리한다** (2026-11-11): 한 머신에서 에이전트 세션 여러 개가 함께 돌면 여유 공간이 한 시간 안에 수십 GiB씩
  오르내리고, 그 사이 테스트 실행이 ENOSPC로 무효가 된다. 그런데 `auto disk status`는 전체 추세만 보여 줘서
  무엇이 늘었는지 알 수 없었다. 이제 status는 Go 모듈 캐시, npm·pnpm·yarn·bun, Cargo registry, pip·uv,
  Gradle·Maven, Xcode DerivedData와 시뮬레이터(macOS), Docker Desktop·colima·lima·podman VM 디스크,
  `/var/lib/docker`(Linux) 가운데 머신에 있는 것만 시간 예산 안에서 잰다. 이 머신에만 있는 경로는
  `disk.consumers.extra_roots`에 적는다. worktree의 `node_modules`와 scratchpad의 1 GiB 이상 파일도 따로 센다.
  표본은 고리 버퍼에 남고 소비자는 지난 한 시간 동안의 증가량 순서로 나온다(`colima +38.0 GiB in 52m`). Claude
  Code의 공간 부족 경고에는 가장 많이 늘어난 소비자가 붙는다. 새 PreToolUse hook `auto disk gate`는 바닥선
  (`disk.min_free_gb`) 아래에서 빌드·테스트·설치·컨테이너 빌드·`git worktree add`를 막는다. 하위 에이전트의 호출에도
  적용되며, `auto disk lease -- <command>`는 통과한다. 막을 명령은 `hooks.disk_gate.extra_commands`로 더하고,
  끄려면 `hooks.disk_gate: false`를 쓴다. `auto disk reclaim`은 기본 원격 브랜치에 들어간 깨끗하고 쉬고 있는
  linked worktree를 위치와 상관없이 지운다. 실행 중인 프로세스의 작업 디렉터리인 것은 남긴다. 잠근 프로세스가
  끝났거나 쉬고 있는 Claude Code agent worktree는 깨끗하고 merge된 경우에만 잠금을 풀고 지운다. 쉬고 있는
  worktree에서 git이 무시하는 `node_modules`·`.next`·`dist`·Cargo `target`도 지운다. 오래된 대용량 scratchpad
  파일은 목록에만 올리고 `--include-large-files`를 줄 때만 지운다. Stop hook은 모든 세션을 통틀어 30분에 한 번
  merge된 worktree와 재생성 가능 디렉터리만 백그라운드에서 정리한다(`disk.reclaim.auto`). 새 `disk-triage`
  스킬(core, 기본 설치)은 증가 표를 먼저 읽고, 내가 만든 재생성 가능한 것만 지우고, 다른 세션의 작업·백업·VM 디스크·
  공유 캐시는 먼저 물어보라고 안내한다. OMP에는 pre-tool hook이 없어 게이트가 적용되지 않는다. 기존 설치는
  `auto update` 뒤 새 세션부터 게이트가 등록된다.

- **보안 검증을 `/auto secure` 라우트와 `secure-hunt` 스킬로 되살린다** (2026-11-11): v0.51.0에서 설치 표면을
  검증 하네스로 줄이며 `secure` 라우트, `security-audit` 스킬, `security-auditor` 에이전트를 함께 지웠다. 보안 검증은
  검증 하네스에 속하므로 라우트를 다섯 플랫폼 모두에 다시 설치한다. 다만 예전처럼 OWASP 목록을 풀어 쓰지 않는다.
  모델은 OWASP를 이미 알기 때문에, 새 `secure-hunt` 스킬은 절차와 판단만 준다. `auto secure scan --json`의 스캐너
  결과는 단서로만 쓰고 도달성(govulncheck 심볼 도달성 등)을 따진다. 그다음 바뀐 범위의 진입점·신뢰 경계·자산·공격자
  입력을 짧게 정리하고, 사용자 소유의 로컬·스테이징 대상에 실제 공격을 시도한다. 판정은 `qa-hunt`와 같은 규약의
  `repro.sh`를 `auto qa hunt verify`로 다시 돌려 하므로 새 판정 코드는 없다. 확인된 취약점과 확인되지 않은 의심은 따로
  보고한다. `auto orchestra secure`는 `--multi`를 줄 때만 돈다. 오래된 바이너리에 `auto secure scan`이 없으면 그렇다고
  알리고 설치된 스캐너를 직접 돌린다. `secure-hunt`는 core 스킬이 되고, `security-auditor` 에이전트와 예전
  `security-audit` 스킬은 되살리지 않는다. 격리된 문맥이 필요하면 `qa-explorer`에 맡긴다.

- **규칙 재주입 hook의 제한 시간을 15초로 늘린다** (2026-11-11): 매 메시지마다 핵심 규칙을 다시 넣는 `auto rules sticky` hook은 평소 0.1초 안에 끝나지만, `auto update --self` 직후 첫 실행은 macOS가 새 바이너리를 검사하는 시간과 머신 부하가 겹쳐 5초 제한을 넘겼다. Claude Code는 제한을 넘긴 hook의 출력을 그 턴에서 버리고 다시 실행하지 않으므로, 그 메시지에는 규칙이 다시 들어가지 않았다. 제한은 hook 프로세스에만 걸리고 모델 추론 시간과는 무관하며, 평소 경로에서는 기다리는 시간이 늘지 않는다. 기존 설치는 `auto update` 뒤 새 세션부터 적용된다.

- **`auto secure scan`으로 이미 있는 보안 스캐너를 한 번에 돌린다** (2026-11-11): 프로젝트마다 gitleaks,
  govulncheck, npm/pnpm/yarn audit, cargo audit, pip-audit를 따로 실행하고 출력 형식도 제각각이었다. 이제
  `auto secure scan`이 `--dir`의 파일로 Go·Node·Rust·Python을 알아내고, 설치된 스캐너만 프로젝트 디렉터리에서 시간
  제한(`--timeout`) 안에 실행해 결과를 한 가지 모양으로 모은다. 기본은 표, `--json`은 기계용이다. 설치되지 않은
  도구는 이유를 적고 건너뛰며 그것만으로 실패하지 않는다. 아무것도 설치하지 않는다(pip-audit는 `--no-deps
  --disable-pip`). secret 값은 출력하지 않는다. gitleaks를 `--redact`로 실행하고 `파일:줄`, 규칙, fingerprint만 보인다.
  `--fail-on`(기본 `high`)에 닿으면 1, 스캐너가 실패했으면 2로 끝난다. 이 저장소에서 실행하면 gitleaks와
  govulncheck가 돌아 발견 0건으로 통과한다. 취약한 `golang.org/x/text`를 호출하는 임시 모듈에서는 govulncheck 텍스트
  출력과 같은 GO-2022-1059 한 건을 보고했다.

- **Stop 게이트가 이번 턴에 더한 자격 증명을 잡는다** (2026-11-11): 에이전트가 토큰이나 개인 키를 코드나 설정 파일에
  붙여 넣어도 빌드와 테스트는 통과하므로 게이트는 그대로 세션을 끝냈다. 이제 `auto verify stop`은 빌드 전에
  `HEAD` 대비 추가된 줄과 gitignore되지 않은 새 파일을 내장 패턴(개인 키 헤더, AWS key id, GitHub·Slack·Stripe·Google
  토큰, 대입된 JWT)으로 검사하고, 걸리면 값 없이 `파일:줄 (규칙)`만 담아 한 번 돌려보낸다. 같은 발견이 다시 나오면
  경고만 남긴다. 빌드할 것이 없는 설정 파일 변경도 검사한다. 정밀도를 우선해 placeholder, 문서 예시, `sk_test_` 같은
  값은 맞추지 않는다. 테스트 fixture는 줄 끝의 `autopus:allow-secret`(또는 `gitleaks:allow`)이나 `.gitleaksignore`
  fingerprint로 통과한다. `AUTOPUS_SECRET_STOP=off` 또는 `hooks.secret_stop: false`로 끈다. 매처를 끄면 새 테스트
  세 곳이 실패하는 것도 확인했다.

- **omp 세션에도 Stop 게이트를 붙인다** (2026-11-10): omp 어댑터는 hook을 설치하지 않아(`SupportsHooks() == false`)
  omp 세션에서는 테스트 검사도 응답 언어 검사도 돌지 않았다. 이제 `auto update`가 프로젝트 확장
  `.omp/extensions/autopus-stop-gate.ts`를 써서, 리드 에이전트의 실행이 끝날 때 `auto verify stop`과
  `auto verify language`를 실행하고 막히면 이유를 followUp 메시지로 돌려보낸다. 실행 결과(`event.messages`)는 세션 전체라
  마지막 사용자 메시지 이후만 이번 실행의 응답으로 본다. `auto verify language`는 transcript가 없는 런타임을 위해
  `turn_replies` 입력을 받는다. 실제 omp 18.18.6 RPC 세션에서 실패하는 테스트가 followUp으로 돌아가 차단 한도까지
  반복되는 것과, 영어 응답이 한 번 돌아가 한국어로 다시 오는 것을 확인했다. print 모드(`-p`)는 `agent_end`를 확장에
  전달하기 전에 끝나 게이트가 돌지 않는다. OMP context policy를 켠 프로젝트는 관리형 RPC 런타임이 `.omp/extensions`를
  bridge와 pipeline route 두 개로 잠그므로(SPEC-OMP-004) 게이트를 설치하지 않는다.

- **`methodology: tdd`를 Stop 게이트가 기계적으로 집행한다** (2026-11-10): 방법론 스킬이 은퇴한 뒤 `tdd` +
  `enforce: true`는 읽는 곳이 없어 `auto doctor` 경고만 남겼다. 예전처럼 에이전트에게 RED 단계를 따르게 하면 토큰만
  늘었으므로, 이번에는 결과를 확인한다. `auto verify stop`은 빌드와 테스트가 통과한 뒤 바뀐 테스트 파일만 `HEAD`
  소스 위에 얹은 임시 복사본(`git archive`)에서 실행하고, 거기서 실패해야 통과시킨다. 소스가 바뀌었는데 테스트 변경이
  없거나, 바뀐 테스트가 변경 전 코드에서도 통과하면 한 번 돌려보낸다. 검사할 동작이 없는 변경은 응답의
  `TDD-exempt: <이유>` 줄로 통과하고, 실행할 수 없으면 경고만 남긴다. `AUTOPUS_TDD_STOP=off`로 끈다. Go·JS/TS·Python이
  대상이다. `auto doctor`는 이제 이 설정을 통과로 보고한다. 테스트를 일부러 약하게 만들어 통과시키도록 게이트를 바꾸면
  테스트가 실패하는 것도 확인했다.
- **응답 언어 hook이 진행 메모까지 검사한다** (2026-11-10): `auto verify language`는 마지막 응답만 읽어서, 도구 호출
  사이에 영어로 쓴 진행 메모는 한 번도 잡지 못했다. 이제 Stop hook payload의 `transcript_path`에서 마지막 프롬프트 이후
  assistant가 쓴 텍스트를 모두 읽어 하나라도 설정한 언어가 아니면 한 번 돌려보낸다. 진행 메모가 걸리면 그 메모의
  첫 줄을 이유에 담아, 같은 내용을 설정한 언어로 다시 알리게 한다. 도구 출력, 주입된 meta 메시지, subagent sidechain,
  이전 턴은 검사하지 않는다. transcript는 끝 8MiB만 읽으므로 200MB짜리 세션에서도 3초 안에 끝난다. 실제 세션에서 확인할 때,
  hook이 등록되기 전에 시작한 세션은 hook을 한 번도 실행하지 않았다는 것도 확인했다. Claude Code는 hook 설정을 세션을
  시작할 때 읽기 때문이다. README에 재시작 안내를 더했다.

- **긴 작업 에이전트에서 기본 턴 한도를 없앤다** (2026-11-10, #301): 에이전트 정의의 `maxTurns`가 긴 작업을 마무리
  단계 없이 끊었다. 커밋 직전에 멈추거나 보고서를 한 줄도 남기지 못했고, lead가 매번 다시 깨워야 했다. 재개하면 같은
  작업에 한도를 다시 쓰므로 비용 상한 역할도 하지 못했다. 이제 qa-explorer(200)·reviewer(120)·frontend-specialist(100)는
  한도 없이 생성되고(Codex의 `Source max turns`, OpenCode의 `steps`도 빠진다), 짧은 판정만 하는 ux-validator만
  30을 유지한다. 네 에이전트 지침에 "결과를 먼저 남기고 보강한다", "기다림은 한 명령 안의 sleep 루프로 한다"를 더했고,
  ux-validator에는 남은 턴이 적으면 새 증거를 열지 말고 판정을 내라는 마무리 규칙을 더했다. 한도가 없어진 에이전트가 다시
  한도를 갖게 되면 테스트가 실패한다.
- **`auto verify stop`이 pnpm 모노레포와 실행 불가 상황에서 종료를 막지 않는다** (2026-11-10, #300): pnpm 프로젝트라도
  lockfile이 아직 없으면 `npm run typecheck`를 돌렸고, script 안의 `pnpm`을 찾지 못해 exit 127로 종료가 막혔다.
  이제 `packageManager` 필드 → `pnpm-workspace.yaml` → lockfile 순으로 매니저를 정하고, pnpm·yarn이 PATH에 없으면
  `corepack`으로 실행한다. 의존성 미설치(`node_modules` 없음)와 exit 127은 환경 문제로 보고 경고만 남기며 통과로
  기록하지 않는다. 작업 트리를 바꿀 수 있는 백그라운드 에이전트(subagent·workflow·teammate)가 돌고 있으면 검증을
  다음 종료로 미룬다. 셸이나 monitor는 제외해 상시 작업이 검증을 끄지 않게 했다.

- **서버형 QA case에 재시작 단계를 더한다** (2026-11-10): HTTP end-to-end에서 에이전트가 "재시작 후에도 저장한 이름이
  남는가" 같은 기준을 자동화할 수 없어 manual로 남겼다. 이제 `requests` 사이에 `restart: true` 항목을 두면 서버를
  SIGTERM으로 내리고(5초 안에 안 끝나면 프로세스 그룹째 강제 종료) 같은 포트로 다시 띄운 뒤 준비를 기다린다. 다시
  뜨지 못하면 그 단계를 가리키는 제품 결함이다. 재시작 항목은 단독이어야 하고, 앞뒤에 요청이 있어야 한다. 파일에 저장하는
  서버는 재시작 뒤 조회를 통과하고, 메모리에만 두는 서버는 그 조회에서 제품 결함으로 잡히는 것을 확인했다.
  claude end-to-end에서 함께 드러난 두 가지도 고쳤다. 준비용 요청(데이터를 넣는 POST)에도 기대값을 요구해 재시작 case를
  포함한 5개 case가 버려졌으므로, 이제 마지막 요청만 기대값을 요구한다. 또 `{status: 200, body: a,b}`처럼 따옴표 없는
  본문이 쉼표에서 잘려 거부됐으므로, 프롬프트 예시를 따옴표로 바꾸고 규칙을 더했다. 세 번째 실행에서 거부 0건, 수락 기준
  10개 모두 확인, 재시작 단계 사용.

- **릴리스 root 헬퍼를 더 단단하게 한다** (2026-11-09): 비밀번호 없는 root 헬퍼의 위험을 줄인다.
  (1) `install-canary-helper.sh`가 체크아웃이 아니라 GitHub main을 빈 임시 저장소로 새로 받아(git 설정·replace ref·
  attribute 무시) 깨끗한 Go 환경(sumdb 켬, 임시 모듈 캐시)으로 빌드하고, 설치된 파일의 해시를 다시 확인한다.
  (2) 헬퍼에 `sweep`(6시간 지난 루트와 계정 정리, 진행 중인 run은 잠금으로 건너뜀)과 canary 계정 수 상한(2개, 전역
  잠금 안에서 확인)을 더했다. sweep은 이름·UID·그룹·셸·홈이 모두 같은 nonce에서 유도된 계정만 지운다. canary가 걸어
  둔 파일 플래그도 descriptor로 풀고 지운다. (3) `uninstall`과 `ADK_RELEASE_REMOVE_HELPER=1`(성공한 `--apply` 뒤 헬퍼를
  스스로 지움)로 비밀번호 없는 root 경로를 릴리스 동안만 둘 수 있다. (4) 구조화한 fuzz(링크를 따라 쓰지 않음, 계정
  유도와 sweep 인식 일치)와 sweep·uninstall 단위 테스트를 더했다. 독립 보안 리뷰를 두 차례 더 거쳤다.

- **릴리스 `--apply`가 대화형 sudo 없이 돈다** (2026-11-09): 로컬 live canary의 root 작업(격리 루트, 일회용 canary 계정,
  프로젝트 반입·반출, 소유권 변경, 권한 낮추기)이 스크립트 곳곳의 `sudo -n` 대신 root 소유 헬퍼 하나
  (`/Library/PrivilegedHelperTools/co.autopus.release-canary`)를 거친다. `scripts/release-tools/install-canary-helper.sh`가
  헬퍼를 빌드·설치하고 그 파일만 비밀번호 없이 허용하는 sudoers 규칙을 한 번 넣는다. 헬퍼는 어떤 인자도 믿지 않는다:
  경로는 nonce로 정해진 루트뿐이고, 계정은 nonce·시도 번호로 유도해 marker로 확인하며, 호출자가 만든 실행 파일을 root로
  돌리지 않는다. 운영자 쪽 파일은 운영자 권한의 자식이 읽고 쓰고, canary가 쓴 트리는 경로가 아니라 descriptor로만 다루며
  하드 링크·다른 장치·예상 밖 소유자·특수 파일은 건드리지 않고 그 루트를 더 쓰지 못하게 표시한다. 소유권을 넘길 때
  setuid/setgid를 지운다. `prepare-release`는 설치된 헬퍼가 그 소스 커밋에서 빌드한 것과 같은지(`-buildvcs=false`로
  재현 가능) 확인하고 다르면 재설치를 안내한다. 독립 보안 리뷰를 네 차례 거쳤고, 같은 리뷰에서 기존 스크립트가 canary가
쓴 트리에 root로 `chown -R`하던 하드 링크 경로도 함께 닫혔다. `canary-helper-smoke.sh`가 설치 뒤 root 쪽 동작을
릴리스 없이 끝까지 확인한다. probe 모드만 기존 대화형 sudo를 쓴다.

- **릴리스 환경 승인 단계를 없앤다** (2026-11-09): `adk-companion-release` 환경의 승인자는 release actor 본인이었고
  self-review가 허용돼 있어, 태그 ruleset이 이미 그 actor로 제한한 결정을 한 번 더 누르는 단계였다. 릴리스 권한
  검증(`verify-release-tag-ruleset.sh`)이 이제 승인자 규칙이 **없음**을 정확히 요구한다. 다시 추가되면 drift로
  멈춘다. 누가 게시할 수 있는지는 그대로 ruleset의 bypass 목록과 환경의 정확한 태그 정책이 정한다.

- **`auto qa go --resume`이 이전 loop의 수정을 이어받는다** (2026-11-09): SPEC 없는 재실행은 시나리오만 되살려서, 이전
  loop가 이미 고친 버그를 에이전트가 다시 고쳤다. `--resume`은 새 loop 브랜치를 가장 최근 loop 브랜치 끝에서 만들어
  시나리오와 수정을 함께 이어받는다(생성·복원·compile은 건너뛴다). 새로 커밋할 것이 없으면 병합할 브랜치로 이어받은
  브랜치를 안내한다. 이전 실행이 버그를 고친 스크래치 프로젝트에서 에이전트 호출 없이 3초 만에 통과했다.

- **서버형 제품도 QA case로 검증한다** (2026-11-09): exec case는 명령을 한 번 돌리고 출력만 봐서, HTTP API처럼 떠 있는
  서버는 검증할 수 없었다. 이제 exec case에 `requests`를 두면 `argv`가 빈 로컬 포트(`$PORT`, 환경변수 `PORT`)에서 서버를
  띄우고, `ready` 경로나 포트가 응답할 때까지 기다린 뒤 요청을 순서대로 보내 요청마다 `status`·`body`·`body_contains`·
  `body_not_contains`·`headers`를 확인하고 서버를 프로세스 그룹째 내린다. 요청은 그 서버의 경로로만 보낼 수 있다.
  시작하자마자 죽는 서버는 제품 결함, `$PORT`에서 듣지 않는 서버는 돌릴 수 없는 case다. exec를 확장한 것이라
  `qa exec --all`, Stop 게이트, `qa mutate`가 그대로 서버 case를 돈다. 저장한 이름을 대문자로 돌려주는 버그를 심은
  HTTP API로 claude end-to-end를 돌렸다. claude가 `requests` case를 생성했고, loop가 버그를 고쳐 111초 만에 통과했다.

- **배포 전 QA 에이전트 매트릭스** (2026-11-09): 에이전트마다 고유한 결함이 드러났지만 그 확인은 손으로 했다.
  `scripts/qa-agent-matrix/run.sh`가 claude·codex·agy·opencode × 버그를 심은 fixture 둘(CLI wordtop, HTTP API itemsapi)로
  intent → 권장 답 → `qa go --auto`를 돌리고, loop 브랜치 끝을 에이전트가 볼 수 없는 oracle 테스트로 판정한다. 첫 실행은
  8칸 중 7칸이 통과했고, agy wordtop은 생성 답이 두 번 모두 YAML로 읽히지 않아 실패했다. oracle을 만들 때 opencode의
  수정이 "횟수 출력"을 빼서 실패한 것처럼 보였는데, 요청이 횟수 출력을 정하지 않았으므로 oracle을 줄 순서만 보도록 고쳤다.

- **시나리오 생성 재시도가 거부 이유를 에이전트에게 알려 주고, 쓸 수 없던 답을 남긴다** (2026-11-09): QA 에이전트
  매트릭스에서 agy가 두 번 연속 YAML로 읽히지 않는 답을 냈는데, 재시도는 같은 프롬프트를 다시 보냈고 답 원문이
  남지 않아 무엇이 깨졌는지 알 수 없었다. 이제 YAML 파싱 실패 거부에 파서 오류(`line 5: mapping values are not
  allowed`)를 붙이고, 재시도 프롬프트에 첫 답의 거부 사유를 최대 세 개와 따옴표 규칙을 더한다. 아무것도 받아들여지지
  않은 답은 `.autopus/qa/generate/<SPEC>/rejected-reply.txt`에 저장하고, 최종 오류가 그 경로를 알려 준다. 재실행한 agy
  wordtop 두 번은 재시도 없이 통과해서, 이 변경이 그 실패를 줄이는지는 아직 확인하지 못했다.

- **QA 시나리오가 매 변경의 회귀 검사가 된다** (2026-11-09): `auto qa go`로 만든 exec case는 그 명령을 다시 돌릴 때만
  실행돼서, 고친 동작이 다음 변경에서 다시 깨져도 알 수 없었다. 이제 `auto qa exec --all`이 프로젝트의 exec case를 모두
  돌린다(어긋남 1, 돌릴 수 없는 case만 있으면 2). Stop hook `auto verify stop`은 제품 코드 변경으로 build·test를 고른
  경우 마지막 단계로 이것을 돌려, 깨진 동작을 `Expected:`/`Received:`와 함께 막는다. 종료 코드 2는 변경 탓이 아니라
  막지 않는다. 스크래치 프로젝트에서 출력을 바꾼 변경이 막히고 되돌리면 통과하는 것을 확인했다.

- **`auto qa mutate`: 시나리오가 버그를 잡는지 결함을 심어 잰다** (2026-11-09): 지금까지는 시나리오가 통과하면 그만이었고,
  `stdout_contains`처럼 무엇이든 통과시키는 case는 사람이 버그를 심어 봐야 드러났다. 이제 `auto qa mutate`가 제품 소스에
  작은 결함(`==`↔`!=`, `<`↔`<=`, `&&`↔`||`, `true`↔`false`, 숫자 ±1)을 하나씩 심은 임시 복사본에서 exec case를 돌린다.
  어느 case도 실패하지 않은 결함을 `파일:줄`, 바뀐 코드, 힌트와 함께 보고한다. 빌드가 깨진 결함은 점수에서 빼고, 멈춘
  결함은 잡힌 것으로 센다. 바로 앞 줄의 `!=`로 같을 수 없는 비교의 경계 결함은 같은 프로그램이라 심지 않는다. 네 에이전트가
  wordtop에 만든 시나리오는 56~69%를 잡았다. claude의 시나리오는 `-n 1` 경계를 검사하지 않았고, 그 case를 하나 더하자
  두 결함이 잡혀 60%가 73%가 됐다.

- **응답이 설정한 언어가 아니면 Stop hook이 다시 쓰게 한다** (2026-11-08): `language.ai_responses: ko`인데도 작업 중간의
  짧은 진행 메시지("Waiting for the internal/cli result.")가 영어로 나갔다. 언어 정책은 지시일 뿐 막는 장치가 없었다.
  이제 `ai_responses`가 `ko`·`ja`·`zh`이면 Claude Code에 Stop hook `auto verify language`를 등록한다. 마지막 응답의
  산문(코드 블록·인라인 코드·URL 제외)에서 그 언어의 글자가 라틴 글자의 10% 미만이면 한 번 돌려보낸다. 다시 쓴 응답
  (`stop_hook_active`)은 막지 않는다. 실제 세션의 응답 2,411개로 돌려 보니 한국어 산문이 있는 응답을 막은 경우도, 영어 응답을
  통과시킨 경우도 없었다. `hooks.language_stop: false` 또는 `AUTOPUS_LANGUAGE_STOP=off`로 끈다.

- **멈춘 loop 뒤 `auto qa go` 재실행이 시나리오를 되찾고, TypeScript 컴파일 에러도 제품 결함으로 본다** (2026-11-08):
  (1) loop는 생성한 시나리오를 자기 브랜치에만 커밋하므로, 멈춘 뒤 SPEC 없이 `auto qa go`를 다시 돌리면 compile에서
  `no scenarios found`로 멈췄다. 이제 작업 트리에 시나리오가 하나도 없으면 가장 최근 loop 브랜치의 끝에서 시나리오 파일을
  작업 트리로만 되살리고(스테이징하지 않고, 있는 파일은 덮지 않는다) 그대로 돈다. 그 브랜치의 제품 수정은 가져오지 않는다.
  (2) build 실패가 제품 소스를 가리키는지 볼 때 tsc·C# 형식(`src/index.ts(3,7): error TS2322`)을 몰라, TypeScript 제품의
  컴파일 에러가 "돌릴 수 없음"으로 남았다. 이제 그 형식도 제품 결함으로 분류한다. (3) `auto qa loop`·`auto qa go` 요약의
  `iterations: 2 of max 1`은 수정 상한을 넘은 것처럼 읽혔다. 마지막 수정 뒤 확인 실행까지 센 것이라
  `lane runs: 2; fix attempts: 1 of max 1`로 나눠 보인다.

- **QA loop가 컴파일 안 되는 제품을 고치고, opencode까지 네 에이전트가 끝까지 돈다** (2026-11-08): 남은 과제를 마저 풀었다.
  (1) exec case의 build가 실패하고 에러가 제품 소스 파일(`./main.go:25:2: ...`)을 가리키면 "돌릴 수 없음"(exit 2)이 아니라
  `Expected: "the product builds"`로 1을 내, loop가 `product_defect`로 고친다. 존재하지 않는 패키지처럼 제품 파일을 가리키지
  않는 build 실패는 전처럼 2다. 컴파일 에러와 대소문자 버그를 함께 심은 wordtop은 1회차 build 수정, 2회차 동작 수정,
  3회차 통과했다. (2) 시나리오 생성 결과가 하나도 쓸 수 없으면 한 번 다시 묻는다(agy가 가끔 YAML이 아닌 답을 낸다).
  (3) opencode는 생성 프롬프트의 예시 `./cmd/tool`을 그대로 따라 써 모든 case가 실행 전에 실패했다. build가 가리키는
  `./…` 경로가 프로젝트에 없으면 그 case를 거부하고, 예시를 `.`으로 바꿨다. (4) opencode가 `stdout_lines`가 요구하는 단어를
  `stdout_not_contains`로 금지한 case를 썼고, 수정 에이전트는 제품이 맞다며 멈췄다. 어떤 출력도 둘을 다 만족할 수 없는
  expect는 검증에서 거부한다. 이제 claude·codex·agy·opencode 모두 wordtop end-to-end를 통과한다.

- **intent 질문의 답을 기록하고, 시나리오 생성이 그 답을 따른다** (2026-11-08): `auto qa intent`가 낸 질문에 답할 방법이
  acceptance.md를 손으로 고치는 것뿐이었고, `auto qa go --auto`는 답 없는 질문을 말없이 지나쳤다. wordtop 검증에서는
  답하지 않은 "줄 형식" 질문의 권장안(`apple 5`)이 실제 출력(`5 apple`)과 달랐다. 이제 `auto qa intent answer <id> Q1=<n>`
  (또는 `--recommended`)이 답과 답한 주체(`user`/`recommended`)를 `questions.json`에 남기고, 시나리오 생성 프롬프트는
  답한 질문을 확정된 해석으로, 답 없는 질문을 "어느 쪽으로도 단언하지 말 것"으로 받는다. `auto qa go`는 답 없는 질문이
  있으면 에이전트를 부르기 전에 멈추고, `--auto`이면 권장안을 `recommended`로 기록하고 그 사실을 출력한 뒤 진행한다.
  에이전트 초안은 답을 미리 채울 수 없다.

- **codex로 돈 end-to-end 검증에서 나온 결함 셋을 고친다** (2026-11-08): (1) codex는 "에러로 끝난다"를 `exit_code: nonzero`로
  썼고, 그 한 필드 때문에 20개 case가 든 문서 전체가 버려졌다. 이제 문서가 통째로 실패하면 case를 하나씩 검사해 유효한
  case는 남기고 틀린 case만 id와 함께 거부한다. `expect`에 코드를 정하지 않은 실패용 `exit_nonzero: true`를 더했다.
  (2) 생성한 문서가 전부 거부되면 `auto qa go`가 compile에서 엉뚱한 이유(`no scenarios found`)로 멈췄다. 이제 생성 단계에서
  거부 사유와 함께 멈춘다. (3) `--agent agy`가 거부됐다. 설치된 바이너리 이름이라 `gemini`의 별칭으로 받는다.
  (4) codex는 build 없이 `argv: [./wordtop]`을 써서 17개 case가 모두 실행 전에 실패했고, loop는 분류할 수 없어 멈췄다.
  이제 생성 단계에서 build가 없고 프로젝트에 없는 파일을 실행하는 case는 그 case만 거부하고(`qa_generate_exec_program_missing`),
  build 없이 `$BIN/…`을 실행하는 case는 검증에서 거부한다(`$BIN`은 매번 빈 디렉터리다).
  (5) agy로 돈 loop는 "제품 수정 에이전트가 아무것도 바꾸지 않았다"로 멈췄다. 원인은 agy가 headless에서 승인받을 수
  없는 셸 명령을 쓰려다 거부되자 아무 출력 없이 exit 0으로 끝난 것이다. 이제 이 경우를 `qa_agent_permission_denied`
  오류로 보고, 수정 프롬프트는 명령을 실행하지 말고 파일만 고치라고 한다(검증은 하네스가 다시 돌린다). loop report는
  에이전트가 실패했거나 아무것도 바꾸지 않았을 때 stdout 끝 2KB(`output_tail`)를 남긴다.
  (6) loop가 멈춘 뒤 원래 브랜치에서 `auto qa go`를 다시 돌리면, 생성한 시나리오가 loop 브랜치에만 있어 `no scenarios
  found`로 멈춘다. 이제 그 메시지가 시나리오가 있는 `autopus/qa-loop/<run-id>` 브랜치를 안내한다.

- **git identity가 없는 머신에서도 `auto qa loop`가 커밋한다** (2026-11-08): `git var`로 identity를 확인할 수 없을 때만
  loop branch 커밋을 `Autopus QA loop <noreply@autopus.co>`로 남긴다. 전에는 시나리오 커밋에서 `Author identity unknown`으로
  run 전체가 멈췄다. 사용자의 git 설정은 쓰지 않는다.

- **`auto qa go`가 CLI 제품에서 돌고, exec case가 순서·개수·부재를 검사한다** (2026-11-08): 작은 Go CLI에 대소문자를
  구분하는 버그를 심고 `auto qa intent` → `auto qa go`를 처음부터 돌린 검증에서 두 결함이 나왔다. 첫째, 웹 UI가 없는
  프로젝트는 브라우저 시나리오가 없어 compile 단계가 `no scenarios found`로 항상 멈췄다. 이제 test-scenarios 파일이 있으면
  compile을 건너뛰고 loop로 간다. 둘째, `stdout_contains`만으로는 `3 cat / 2 The / 2 the` 같은 틀린 출력도 통과해, 버그를
  잡을 case가 `manual`로 빠졌다. `expect`에 `stdout_lines`(비어 있지 않은 줄 수가 같고 i번째 줄이 i번째 항목을 포함)와
  `stdout_not_contains`를 더했고, 시나리오 생성 프롬프트가 줄 형식을 모를 때 이것을 쓰게 한다.

- **QA가 CLI 제품을 직접 돌려 기대값을 검사한다 (`exec` case)** (2026-11-07): command case는 테스트 러너의 종료 코드만
  알아, CLI·도구 제품의 기대값은 구현자가 쓴 테스트 안에만 있었다. 새 `exec` automation은 제품을 빌드하고(`build`, 선택)
  case의 `files`만 든 새 디렉터리에서 `argv`를 실행한 뒤 종료 코드·stdout·stderr·파일을 `expect`와 비교한다. `argv[0]`은
  `$BIN/<이름>`, 프로젝트 안 경로, 허용된 러너만 된다. `auto qa exec --file --case`가 한 case를 돌리고, 어긋나면
  `Expected:`/`Received:`를 내고 1로 끝나 `auto qa loop`가 `product_defect`로 분류한다. `auto qa run`은 exec case를 지금
  실행 중인 auto 바이너리로 journey에 넣는다. 시나리오 생성 프롬프트는 제품 실행으로 관찰되는 기준에 exec case를 쓰게 한다.

- **QA 에이전트 실행마다 비용 상한을 둔다** (2026-11-07): `auto qa intent`·`scenario generate`·`loop`가 부르는 headless
  claude에 `--max-budget-usd`(기본 $5, `AUTOPUS_QA_AGENT_BUDGET_USD`)를 붙인다. Pilot C에서 상한 없는 세션 하나가 $42를
  썼다. codex·agy·opencode에는 같은 flag가 없어 기존 시간 상한만 적용된다.

- **`auto qa intent`: SPEC 없이 사용자 요청에서 수락 기준을 만든다** (2026-11-07): 구현한 세션이 쓴 테스트는 구현과
  같은 해석을 공유해, 요청을 다르게 읽으면 테스트도 같이 틀린다. `auto qa intent --request-file <file>`은 요청 원문만 빈
  디렉터리의 에이전트에 넘겨 `.autopus/specs/<id>/acceptance.md`(AC-n, Given/When/Then), 원문 `request.md`, 해석이 갈리는
  지점의 객관식 질문 `questions.json`을 쓴다. 답을 반영한 뒤 `auto qa go <id>`가 기존 시나리오 생성·실행·분류·diff guard를
  그대로 쓴다. spec.md가 없어 SPEC 목록에는 나오지 않는다. `/auto qa`와 qa-autopilot 스킬이 이 흐름을 안내하고, 큰 변경은
  구현 전에 먼저 돌리게 한다.

- **Stop hook의 후속 리뷰·QA 라운드는 opt-in이 되고 세션당 한 번만 돈다** (2026-11-07): 빌드·테스트 게이트는 그대로
  기본으로 켜져 있다. 후속 라운드는 `AUTOPUS_FOLLOWUP=on`이나 `auto verify stop --followup`으로 켜고, 켜도 세션당 한
  번이다(전에는 기본 켜짐, 최대 두 번). Pilot C에서 기본 Claude Code가 이미 푸는 업스트림 Go PR 4개는 통과율 변화 없이
  비용만 약 14배가 들었고, 두 번째 라운드는 첫 라운드가 고치지 않은 것을 고치지 않았다. 리뷰와 QA hunt는 `/auto review`와
  `/auto qa`로 직접 부를 수 있다. `AUTOPUS_FOLLOWUP=off`는 그대로 강제로 끈다.

- **구현 하네스 CLI 명령을 help에서 숨긴다** (2026-11-07): 생성되는 스킬·규칙·hook이 부르지 않는 16개(`arch`, `delivery`,
  `effort`, `eval`, `experiment`, `fix`, `hash`, `learn`, `lsp`, `map`, `mem`, `permission`, `pipeline`, `search`, `setup`,
  `telemetry`)가 `auto --help`에서 빠진다. 명령은 그대로 동작한다. deprecated 경고는 실행마다 stderr에 찍혀 그 출력을
  읽는 호출자를 깨뜨릴 수 있어 쓰지 않는다. 생성 표면이 아직 부르는 `spec`, `orchestra`, `workflow`, `terminal`, `react`와
  Desktop이 부르는 `status`는 그대로 보인다.

- **CI lint가 darwin 전용 파일도 검사한다** (2026-11-07): lint는 ubuntu에서 linux 기준으로만 type-check해 Darwin 실행
  게이트 같은 `//go:build darwin` 파일이 한 번도 검사되지 않았다. 같은 job에 `GOOS=darwin CGO_ENABLED=0` 실행을 더한다.

- **TUIUX golden writer가 단언하지 않는 stdout을 쓰지 않는다** (2026-11-07): writer가 `init-in.stdout`까지 기계 의존
  출력으로 다시 써서 재기록마다 손으로 되돌려야 했다. 읽는 테스트가 없는 그 파일은 지운다.

- **REA MCP는 opt-in이 된다** (2026-11-07): 설치되는 에이전트 중 REA MCP를 쓰는 것이 없으므로, 새 `auto init`은
  `--rea`나 wizard의 Yes가 있을 때만 rea-agents를 등록한다. wizard와 대화형 `auto update`의 질문 기본값은 No(`[y/N]`)다.
  이미 managed 항목이 있거나 `features.rea.enabled: true`를 저장한 프로젝트는 그대로 켜져 있다.

- **`auto status`가 SPEC 계획 대신 검증을 안내한다** (2026-11-07): SPEC이 없는 프로젝트의 첫 줄이 "새 기능은 SPEC
  계획부터"에서 리뷰·QA 안내로 바뀌고, 명령 설명은 "Show harness status and next verification steps"가 된다.

- **Darwin 실행 게이트가 막 끝난 자식을 거부하지 않는다** (2026-11-07): 커널은 자식의 주소 공간을 내린 뒤에야 그 자식을
  waitid로 보이게 한다. 그 사이에 live image를 다시 읽으면 "Darwin live executable path mismatch"로 실패했고, 부하가 걸린
  Mac에서 `TestPipelineOMPVerifiedExecCommand_DarwinGateProbeExitsCleanly`가 30번 중 20번 깨졌다. 이제 image가 사라진
  자식은 최대 500ms 동안 종료를 기다려 본 뒤 판정한다. 살아 있는 자식의 불일치는 여전히 실패한다(늦게 실패할 뿐이다).
  같은 부하에서 0/30.

- **구성 화면의 역할 그룹이 생성되는 네 에이전트만 담는다** (2026-11-07): `auto init`·`auto quality`·`auto update`의
  역할 그룹(g)과 구성 표가 이제 구현(frontend-specialist)과 검증·리뷰(reviewer, qa-explorer, ux-validator) 두 그룹,
  네 행이다. 전에는 생성하지 않는 레거시 역할 14개가 표에 남고, 설계·판단·탐색·보조 그룹 등급이 빈 칸으로 보였으며, 그룹을
  고르면 그 역할이 `quality.presets.custom`에 저장되었다. OMP 마이그레이션 안내는 에이전트 수를 생성 에이전트에서 센다.
  OMP 탭의 task 선택지 "planner를 따름"은 "OMP 세션 모델 그대로"가 된다. planner는 pin을 받지 않으므로 실제로 가는 곳이
  OMP 세션 모델이다. OMP 탭 저장은 task의 시작 route를 pin으로 남겨, 프로필 변환이나 손으로 쓴 planner pin이 있는 편집에서
  task가 조용히 세션 모델로 내려가지 않는다.

- **하네스를 리뷰·QA·검증 표면으로 줄인다** (2026-11-07): frontier 모델은 계획과 구현을 혼자서도 잘 하므로,
  다섯 플랫폼 모두 검증 표면만 설치한다.
  - 라우트는 `review`, `qa`, `verify`, `test`, `sync`, `update`, `doctor`(그리고 `browse` 별칭)만 남는다. `setup`,
    `status`, `goal`, `plan`, `go`, `fix`, `idea`, `map`, `why`, `secure`, `dev`, `canary`, `reverse`, `spec review`·`stale`
    별칭, Claude `.claude/workflows/*.js`는 더 이상 설치하지 않는다.
  - 에이전트는 reviewer, qa-explorer, frontend-specialist, ux-validator 넷, 규칙은 language-policy, lore-commit,
    file-size-limit, autonomy 넷이다. 스킬은 review, verification, frontend-verify, qa-autopilot, qa-hunt,
    browser-automation, playwright-cli, lore-commit, testing-strategy 아홉 개(모두 core)다. agy의 rea-mcp-guard 규칙은
    그대로 둔다.
  - `auto update`는 manifest에 기록된 삭제 표면을 지운다. codex `.codex/agents`, opencode agents·commands·rules도
    이제 prune 대상이다. 업데이트하지 않은 설치도 `auto platform remove`로 정리할 수 있다.
  - balanced·ultra 프리셋은 남은 에이전트만 쓴다. v0.50.133과 그 뒤 main의 17개 배치는 HB8·HU4로 등록해 갱신 대상으로 보고,
    예전 에이전트의 efforts 키는 값만 검사하고 받아들인다. planner·executor 같은 역할은 `auto pipeline`과 OMP
    task가 아직 쓰므로 세 에이전트 형식 프리셋에서도 이전 티어를 유지한다.
  - 새 설정의 `methodology.mode`는 `none`이다. tdd 등을 쓰던 설정은 `auto doctor`·`auto check`에서 실패 대신 안내로
    보고된다. `auto spec review` 체크리스트는 설치하지 않는 `content/checklists/`에서 읽는다.
  - `auto spec`, `auto orchestra`, `auto workflow`, `auto pipeline` 같은 CLI 명령은 바이너리에 그대로 있다.

- **AI가 제품을 직접 돌려 버그를 찾는 QA hunt를 들인다** (2026-11-07): `/auto qa`의 기본 동작이 "Bug Hunt"가 된다.
  qa-explorer 에이전트가 바뀐 제품을 실제로 실행해 경계값·오류 경로·상태 전이를 공격하고, 찾은 버그마다
  `.autopus/qa/hunt/<id>/finding.json`과 `repro.sh`(버그가 있으면 exit 1, 고쳐지면 exit 0)를 남긴다. qa-explorer는
  그 디렉터리 밖에는 쓰지 않는다. `auto qa hunt verify`가 모든 repro를 다시 돌려 confirmed·flaky·not_reproduced·
  broken_repro로 가르고 결과 보고서를 남긴다. 심어 둔 버그 세 개로 시험했을 때 셋 다 찾았고, 같은
  실행에서 원래 있던 버그 세 개를 더 찾았다.

- **검증 hook이 큰 변경에는 리뷰와 QA hunt까지 이어서 돈다** (2026-11-07): `auto verify stop`이 빌드·테스트를
  통과한 뒤 바뀐 source가 40줄 이상이면, 사용자 입력 없이 후속 라운드를 요청한다. 라운드에서는 reviewer가
  `git diff HEAD`를 보고, qa-explorer가 hunt를 돌리고, `auto qa hunt verify`로 확인된 버그를 고친다. 라운드는 세션당
  최대 두 번이다. 하네스 경로(`.autopus/`, `.claude/` 등)와 문서는 줄 수에 세지 않는다. `--followup=false`로 끈다.

- **알아서 진행하고 물을 때는 객관식으로 묻는다** (2026-11-07): 새 `autonomy` 규칙(alwaysApply)과 root 문서 지침이,
  되돌릴 수 있는 결정은 묻지 않고 진행하게 한다. 사용자 결정이 꼭 필요할 때는 Claude Code에서 `AskUserQuestion`
  (deferred면 `ToolSearch`로 먼저 불러온다)으로, 그 도구가 없는 플랫폼에서는 번호 붙은 선택지로 묻는다. 자유 서술
  질문은 하지 않는다.

- **`/auto sync`가 SPEC 없이 변경에서 낡은 문서만 갱신한다** (2026-11-07): sync는 `git diff HEAD`를 읽고 변경이
  낡게 만든 README·CHANGELOG·docs만 고친 뒤, 문서가 이름을 대는 명령과 flag를 `--help`로 확인한다. SPEC 상태
  게이트와 @AX 태그 처리는 없어졌다. `/auto review`의 게이트도 SPEC 없이 변경 기준으로 돈다.

- **세션이 끝나기 전에 바뀐 코드를 빌드하고 테스트한다** (2026-11-07): Claude Code에 `Stop` hook `auto verify stop`을
  등록한다. 작업 트리가 HEAD와 다르면 바뀐 파일이 속한 toolchain만 돌린다: Go는 `go build ./...`와 바뀐 패키지의
  `go test`, Node는 lockfile이 가리키는 package manager로 `typecheck`·`test` script, Python은 pytest, Rust는
  `cargo test`. 실패하면 마지막 60줄과 함께 종료를 막고, 같은 세션에서 세 번 막은 뒤에는 경고만 남기고 끝낸다.
  통과한 트리가 그대로면 다음 stop에서 다시 돌리지 않는다. 문서만 바뀐 트리, 설치되지 않은 도구는 건너뛴다.
  `hooks.verify_stop: false`로 등록을 끄고, `AUTOPUS_VERIFY_STOP=off`로 한 세션만 끈다.

- **리뷰 provider 출력 형식 migration과 claude json 해석의 경계 사례를 고친다** (2026-11-06, #271):
  - `--`가 있는 claude·agy args에서 migration이 `--output-format` 쌍을 `--` 뒤에 붙였다. 그 뒤의 flag는 positional이라
    다음 실행에서 쌍을 찾지 못하고 또 붙였고, claude는 그 토큰을 prompt 인자로 받았다. 이제 쌍은 `--` 앞에 한 번만 들어간다.
  - `--print`가 맨 끝에 있고 `""` 슬롯이 없는 agy args에서는 쌍이 `--print`와 그 뒤에 붙는 prompt 사이에 끼었다. 이제
    쌍은 `--print` 앞에 들어간다.
  - claude args에 `--verbose`가 있으면 `--output-format json`이 모든 message를 한 줄 배열로 출력해, 정상 답도 "no result
    envelope"로 실패했다. 이제 배열의 result 원소에서 답과 usage를 읽는다.

- **balanced 최상위와 claude 리뷰 기본 모델이 Fable에서 Opus로 바뀐다** (2026-11-06): Fable은 이제 Ultra에만 쓴다.
  - balanced 최상위 rung(planner, architect, spec-writer, reviewer, security-auditor, debugger, deep-worker)이
    Claude Code와 OMP anthropic family에서 `claude-fable-5-1`/max 대신 `claude-opus-5-5`/max로 돈다. 새 autopus.yaml의
    balanced 프리셋은 이 일곱 에이전트를 `opus`로 쓴다. Codex·OpenAI family(`gpt-6-astra`/max)와 다른 rung, Ultra는
    그대로다.
  - 리뷰·plan·secure에 쓰는 claude orchestra provider 기본값이 `--print --model claude-opus-5-5 --effort max
    --output-format json`이 된다.
  - 손대지 않은 balanced 기본값은 YAML을 고치지 않아도 따라온다. v0.50.126-v0.50.133이 쓴 17개 에이전트 배치를 출하
    배치 HB7로 등록했고, HB2·HB5·HB6·HB7은 모두 새 표준 배치(Opus 최상위)로 돈다. 일부러 `fable`로 둔 에이전트는
    출하 배치와 다르므로 그대로 Fable(`fable`/max)이다.
  - 이전 Fable 기본값을 담은 리뷰 provider 설정(`--model claude-fable-5-1 --effort max`, `--output-format json` 유무와
    상관없이)은 다시 쓰지 않는다. 일부러 Fable을 고른 설정과 구별할 수 없기 때문이다. 대신 미리보기가 아닌
    `auto update`가 한 줄로 알린다: "참고: claude 리뷰 provider 모델이 이전 버전 기본값 claude-fable-5-1입니다. 현재
    기본값은 claude-opus-5-5이며 auto quality review model claude <model>로 바꿀 수 있습니다." 그보다 앞선 기본값
    `--model opus --effort high|max`는 현재 기본값과 같은 Opus라 더는 알리지 않는다.
  - 표준 배치를 벗어나도(custom 프리셋, 그룹·에이전트 편집, 에이전트별 effort) 최상위 rung 에이전트(planner, architect,
    spec-writer, reviewer, security-auditor, debugger, deep-worker)가 `opus` 등급이면 balanced 최상위 rung 모델을
    그대로 쓴다: Claude `claude-opus-5-5`, Codex `gpt-6-astra`, effort는 max이고 에이전트별 effort가 있으면 그 값이다.
    그래서 최상위 등급 이름이 `opus`라는 이유로 custom 프리셋에서 opus/high나 Sol로 내려가지 않는다. reverse-engineer와
    다른 에이전트의 `opus`, 그리고 Ultra는 지금의 tier ladder(Claude opus/high, Codex Sol/xhigh)를 그대로 쓴다.
    balanced 프리셋에 `opus`로 적힌 HB1·HB4 배치의 최상위 에이전트는 표준 배치(`claude-opus-5-5`/max, `gpt-6-astra`/max)를
    받는다.

- **이전 기본값 리뷰 model을 마이그레이션이 바꾸지 않는다** (2026-11-06, #269): claude 리뷰 provider argv의 model 꼬리가
  이전 기본값이면 orchestra 마이그레이션이 그 model을 새 기본값으로 바꿔 썼다. 일부러 같은 값을 고른 설정과 구별할 수
  없어서, 이제 update·init 재실행·platform 추가·spec review 어느 경로도 model을 바꾸지 않는다. 빠진 timeout 같은 나머지
  마이그레이션과 출력 형식 마이그레이션은 그대로다. 구성 표 아래(`auto update`·`auto quality`)와 `auto quality show`에
  "리뷰 provider claude 모델" 줄이 생겨 Claude Code 프리셋과 별개 설정임을 보이고, 프리셋의 최상위 Claude 등급과 다르면
  "주의:" 줄이 된다. model 값은 autopus.yaml 원문의 `--model`에서만 읽어 `${NAME}` 값은 보이지 않는다.

- **agy·claude 리뷰 provider가 machine-readable 출력으로 돌고 usage를 남긴다** (2026-11-06, #267):
  - agy는 `--output-format stream-json`으로 돈다. 마지막 result event를 읽은 뒤 5초 안에 끝나지 않으면 프로세스 그룹을
    정리하고 받은 응답을 성공으로 쓴다. agy 1.5.0이 답한 뒤 끝나지 않아 리뷰가 provider timeout까지 묶이고 답을 버리던
    문제다. 응답이 비어 있고 거부된 도구(`denied_actions`)가 있으면 빈 출력 대신 그 이름을 담아 실패한다.
  - claude 기본값은 `--print ... --output-format json`이고, 응답 텍스트는 json envelope의 result, usage는 `modelUsage`
    합계(subagent 포함)다. 그래서 `auto spec review`가 claude usage를 `unknown`이 아니라 실제 값으로 기록한다.
  - 기존 autopus.yaml은 출력 형식이 없거나 `text`인 agy·claude 항목만 옮긴다. claude는 print 플래그가 있는 항목만이고,
    `--model`·`--effort`와 다른 인자, 명시한 `json`·`stream-json`, backend 항목과 wrapper 바이너리는 그대로다.

- **비활성 `auto disk trim`이 캐시를 훑지 않는다** (2026-11-03): `start_below_gb` 덕분에 아무 규칙도 돌지 않는 trim도
  Go build cache와 work dir 전체를 먼저 훑었다. launchd에서 10분마다 도는 trim은 I/O가 throttle돼 한 번에 23초에서 1분
  40초가 걸렸다. 이제 trim과 lease의 공간 부족 회수는 비활성일 때 두 root를 훑지 않는다. 출력은 같다. `auto disk status`는
  consumer 크기를 보여야 해서 여전히 훑는다.

- **SPEC 리뷰 judge가 자기 model로 돈다** (2026-11-02, SPEC-JUDGEMODEL-001): `spec.review_gate.judge`는 provider
  이름뿐이라 judge는 늘 그 provider의 리뷰어 model로 돌았다. claude 리뷰어는 sonnet, claude judge는 opus처럼 나눌 수
  없었다.
  - 새 key `spec.review_gate.judge_model`·`judge_effort`(선택). 설정된 judge에만 쓰이고, judge 호출은 그 provider 항목에서
    model·effort 값만 리뷰 탭과 같은 방식(claude `--model`·`--effort`, codex `-m`·`model_reasoning_effort`와 pinned,
    agy `--model`, OMP selector)으로 바꿔 돈다. 리뷰어 호출은 그대로다. key가 없으면 리뷰 호출·계획 블록·receipt와
    `auto quality review show` 출력이 지금과 같다(리뷰 탭의 새 선택지와 도움말은 key와 상관없이 바뀐다).
  - backend가 실을 수 없는 값(CLI judge에 OMP selector, OMP judge에 다른 family, agy에 effort 등)은 readiness probe와
    model 호출 전에 `spec review: spec.review_gate.judge_model ...`로 거절한다. 계획 블록은 `judge model: ...` 줄을,
    `review-receipt.json`은 `judge.model`·`judge.effort`를 남긴다. OMP judge는 thinking을 selector에 붙여 쓰든
    `judge_effort`로 쓰든 계획에 한 번만 보이고 receipt에는 base selector와 thinking으로 남는다.
  - judge model은 리뷰 재사용(SPEC-REVIEWREUSE-001) fingerprint의 judge 항목에 들어가, 바꾸면 이전 결과를 쓰지 않고
    다시 리뷰한다. 조건부 judge가 건너뛴 라운드의 receipt에는 judge model을 남기지 않는다.
  - `auto quality review judge <provider|none> [--model <model>|default] [--effort <effort>] [--dry-run]`이 탭과 같은
    목록과 줄 writer로 judge model을 쓰고, `default`나 다른 judge·none은 두 key 줄을 지운다. `show`·`--json`이 judge
    model을 보인다.
  - 멀티프로바이더 리뷰 탭: judge Select 끝의 `<judge> — judge model 고르기`나 새 judge가 judge model Select(`그대로`,
    `리뷰어 model과 같음`, 그 provider의 model 목록)와 thinking·effort를 묻는다. 미리보기 judge 칸과 메뉴 요약 줄이 judge
    model을 보인다.
  - 이 key를 모르는 이전 auto는 judge model을 둔 autopus.yaml을 읽지 못한다(strict loader). 그래서 judge model을 고를
    때만 key를 쓰고, 되돌리면 지운다.

- **SPEC 리뷰에 조건부 judge, 결과 재사용, delta verify를 들인다** (2026-11-02, SPEC-REVIEWREUSE-001):
  `spec.review_gate.judge_mode`·`--judge-mode`가 `always`(기본, 기존과 같음)·`on_disagreement`·`on_escalation`을 고르고,
  조건부 모드는 필요할 때만 같은 예산 안에서 judge를 부르며 부르지 않은 이유를 receipt에 남긴다. 다수결 merge는 모든
  모드에서 소수 reviewer의 critical·security·data_loss·escape-hatch 지적을 버리지 않는다. 입력 지문
  (`spec_review_fingerprint.v1`)이 같고 168시간 안의 재사용 가능한 결과(고정 model의 PASS·REJECT, 수정을 기다리는 REVISE)는
  모델 호출 없이 돌려주고, 재사용하지 않으면 이유를 출력한다(`--force-review`로 새로 리뷰). 고정 model은 날짜가 붙은
  snapshot이나 `spec.review_gate.pinned_models`에 둔 것만이다. delta verify는 opt-in(`verify_input`·`--verify-input`)이고
  조건이 맞지 않으면 이유를 남기고 full로 돌아간다. receipt가 `spec_fingerprint`를 남겨 `auto status`가 리뷰 신선도를
  fresh로 판정할 수 있다.
- **`auto status`가 문서 상태와 실행 근거를 나누고 다음 명령을 안내한다** (2026-11-02, SPEC-STATUSEVIDENCE-001):
  SPEC마다 선언 상태 옆에 근거 label(unfinished·failed·verified·stale·unverified·documented_only·none)과 실행 근거(run·attempt,
  종료 상태, 중단 사유, 재개 가능 여부)를 보인다. 문서에 done만 적힌 SPEC은 `documented_only`다. 다음 명령은 실행 위치·
  provider·외부 호출·쓰기 대상을 적어 보이기만 한다. pipeline 완료 줄은 복원한 단계를 실행한 단계로 세지 않고, `auto init`의
  Desktop 연결 안내는 맨 끝의 선택 안내로 옮긴다.
- **SPEC 리뷰 정책을 하나로 묶고 profile과 provider를 나누며 세션 예산을 둔다** (2026-11-02, SPEC-REVIEWPOLICY-001):
  validator, reviewer·judge 프롬프트, runtime이 compact·lean·full 정책 하나(`docs/spec-review-policy.md`)를 읽는다.
  `--providers`를 줘도 lean의 reviewer 하나·judge 없음은 그대로이고(`--profile`·`--judge`로 바꾼다), 실행 전에 실행 계획을
  출력한다. 한 리뷰 세션의 모든 호출이 시간·호출 수 예산을 나눠 쓰고 receipt의 호출 ledger에 남는다(`--max-calls`,
  `--max-minutes`, `--extend-budget`, `--new-session`; 기본은 제한 없이 기록만). 세션 파일은 managed `.gitignore` 패턴으로 빠진다.
  - 동작 변경: REJECT는 재설계가 필요할 때만 쓰고, critical 보안 finding은 REVISE가 된다(critical_veto는 그대로). PASS를 낸
    reviewer라도 면제되지 않은 체크리스트 FAIL이 있으면 REVISE다. `pass_criteria`는 정식 규칙을 대체하지 않고 그 뒤에 더해진다.
- **pipeline이 재개 산출물을 복원하고 실패 원인을 수정 단계에 넘긴다** (2026-11-02, SPEC-PIPELINE-RESUME-001): 모든 runner가
  verdict를 읽기 전에 응답 계약(error, nil, timeout, 비정상 종료, 빈 출력)을 검사해 출력의 PASS가 실행 실패를 덮지 못한다. 테스트
  실패와 리뷰 반려는 원인을 수정 단계에 넘긴 뒤 다시 검증하고, 완료 단계의 출력은 체크포인트에 남아 재개 때 검증 후 복원된다.
  - 동작 변경: 진전이 없으면 `circuit_break_no_progress`, 예산을 다 쓰면 `failed_budget`으로 끝난다(이전에는 `blocked`).
    verdict가 없거나 형식이 틀리면 다시 묻지 않고 멈춘다. 체크포인트가 `pipeline_checkpoint.v2`가 되어 이전 바이너리는 읽지
    못하며, v1 체크포인트는 legacy로 감지해 안내한다.
- **worker 완료 판정이 명시적 결과 계약과 원격 SHA 대조를 쓴다** (2026-11-02, SPEC-WORKERPOST-001): 작업 입력의
  `completion_contract`가 있으면 프롬프트를 읽지 않고, push는 실행 전에 고정한 remote에서 정확한 ref의 SHA를 기대 커밋과
  대조한다. 계약이 없으면 예전처럼 프롬프트에서 추론하되 "do not push" 같은 부정은 요구에서 뺀다.
  - 동작 변경: 후조건은 `satisfied`·`unsatisfied`·`not_required`·`unknown`이고, 조회 실패나 애매한 기대인 `unknown`은 성공이
    아니라 실패다. backend가 아직 계약을 보내지 않으므로 애매한 프롬프트의 작업이 예전과 달리 실패할 수 있다.
    `postconditions.json`은 report version 2다.
- **공유 머신 디스크를 관리하는 `auto disk`를 들인다** (2026-11-02, SPEC-DISK-001·002): `disk:` 설정(여유 공간 하한, 예약량,
  정리 규칙)과 `auto disk check|status|trim|reclaim|lease|register|release|registry|log`를 더한다. `check`는 무거운 단계 전에
  공간을 점검하고(부족하면 exit 3), `trim`은 go-build 캐시와 버려진 작업 디렉터리만, `reclaim`은 끝난 worktree와 오래된 세션
  scratchpad만 지운다(둘 다 기본 dry-run). `lease --need N -- <cmd>`는 다른 lease의 예약을 뺀 공간이 하한 이상일 때만 명령을
  시작한다. `auto doctor`에 권고용 Disk 행이, Claude Code 세션에는 공간이 하한 아래인 동안 경보가 붙고, 위임·검증·worktree
  안내가 무거운 단계 전에 이를 쓰게 한다. lease 해제는 다른 goroutine의 fork 순간 때문에 파일을 남기지 않는다.
- **매 턴 붙는 language-policy에 설정된 언어 값을 함께 싣는다** (2026-10-31): sticky 본문은 "설정된 언어를 따르라"고만 해서
  긴 세션에서 응답 언어가 영어로 흘렀다. 이제 `auto rules sticky`가 `autopus.yaml`의 `language.*` 값(짧은 언어 태그일 때만)을
  붙이고, 응답 언어가 영어가 아니면 영어 출력 직후에도 그 언어를 유지하라는 줄을 더한다. 생성 파일은 바뀌지 않는다.
- **저위험 신규 SPEC에 lean profile을 두고 리뷰 소요 시간을 기록한다** (2026-10-31): `profile: lean`과 저위험 `change_class`를
  선언한 SPEC은 축소된 필수 절만 요구하고, 고위험이거나 class가 없으면 `auto spec validate --strict`가 거절한다. lean SPEC
  리뷰는 reviewer 하나로 judge 없이 돈다. 라운드·provider별 소요 시간을 receipt에 남기고 `auto spec timing <SPEC-ID>`가 요약한다.

- **터미널 없이 멀티프로바이더 리뷰 model을 보고 바꾼다** (2026-10-31): 리뷰 provider의 model은 `auto quality` 구성
  폼의 멀티프로바이더 리뷰 탭에서만 바꿀 수 있었고, 그 폼은 터미널이 있어야 열렸다. Claude Code 안에서 `! auto update`나
  `auto quality`를 실행하면 탭에 닿을 수 없었고, 탭에서 바꾼 뒤에도 요약 줄에는 provider 이름만 보였다.
  - `auto quality review [show] [--json]`은 provider마다 리뷰 참여, backend, autopus.yaml 원문의 model·effort와
    judge를 보인다.
  - `auto quality review model <provider> <model> [--effort <effort>]`, `on|off <provider>...`,
    `judge <provider|none>`은 탭과 같은 검사(provider의 catalog가 증명한 model만, 참여 둘 이상, judge 참여)와 줄
    splice writer를 쓴다. 바뀌는 설정 줄을 먼저 보이고, 바뀐 것이 없거나 `--dry-run`이면 쓰지 않는다. 받지 않는 값은
    가능한 값을 적어 exit 1로 거절한다. CLI provider의 OMP backend 전환은 탭에만 있다.
  - 구성 표 아래 요약 줄이 provider마다 model·effort를 보인다(예: `멀티프로바이더 리뷰: claude claude-opus-5-5 · max ·
    codex gpt-6-astra · max · gemini agy gemini-3.8-flash-high · judge claude`). 리뷰 탭의 적용·취소·변경 없음 줄은
    다시 그린 표의 요약 줄 아래에 한 번 더 나온다.
  - 리뷰 설정이 있으면 비대화형 `auto init`·`auto update`와 터미널 없는 `auto quality`가 리뷰 model을 바꾸는 곳을
    한 줄로 알린다.

- **보안 감사에 자율 공격 대비 점검을 더한다** (2026-10-30): `security-audit` 스킬의 OWASP Top 10 점검은 사람이
  한 번씩 시도하는 공격을 기준으로 해서, 자율 AI 에이전트가 요청을 기계 속도로 대량 반복할 때 드러나는 약점을 따로
  묻지 않았다. 이제 스킬에 "자율 공격 대비 점검" 절이 있고, `security-auditor` 감사 범위와 출력이 이를 따른다.
  - 점검 항목: 인증 경로 일관성, 자격 증명 스터핑(IP 외 계정·디바이스 단위 레이트 리밋, 유출 비밀번호 대조), 노출면과
    알려진 취약점(CISA KEV 우선), 오류·응답으로 새는 정보(계정 존재 추론 포함), 대량 열거와 객체 접근.
  - 서비스에 LLM·에이전트 기능이 있을 때만 프롬프트 인젝션, 도구 권한, 모델 출력 이스케이프, 설정 속 자격 증명을 본다.
  - 로그 보존·탐지·미끼 자격 증명·자동 차단은 코드로 판정할 수 없으므로 발견 사항이 아니라 "운영 설계 질문"으로 낸다.
  - 이 절은 OWASP Top 10 점검에 더하는 것이다. 발견 수를 제한할 때도 이 절의 항목 때문에 OWASP 점검의 발견을 빼지 않는다.
  - 근거는 OWASP ASVS 5.0.0 요구사항 ID와 MITRE ATLAS v2026.10 항목 ID로 적었다. 항목 선정은 공개된 자율 공격
    방어 가이드를 참고했지만 문장은 새로 썼다. Claude Code·Codex·Gemini 사본에 같은 내용이 들어간다.

- **OpenCode 2.x가 shell로 발동하는 규칙을 조건에 맞을 때만 싣는다** (2026-10-29): `lore-commit`·`shell-portability`·
  `worktree-safety`는 Claude Code에서 `condition`에 맞는 shell 명령이 올 때만 dispatcher가 붙이지만, OpenCode에서는
  `opencode.json` `instructions`에 들어 매 세션 약 7KB를 늘 실었다. 이제 V2에서는 세 규칙을 instructions에서 빼고, 생성
  hook plugin이 `execute.before`에서 shell 명령을 규칙의 `condition`과 맞춘 뒤 `ctx.session.hook("context")`로 그 세션의
  이후 generation마다 규칙 본문을 system prompt에 넣는다. 본문 크기 상한과 넘친 규칙의 이름을 남기는 방식은 Claude
  dispatcher(`rulecond.MaxContextBytes`)와 같다. JavaScript에서 컴파일되지 않는 condition은 그 규칙을 늘 싣는 쪽으로 닫힌다.
  - tool:bash 외 scope, inline flag·`\A`·`\z`·POSIX class처럼 RE2와 JavaScript가 다르게 읽는 condition을 쓰는 규칙은
    지금처럼 instructions에 남는다. V1 OpenCode는 바뀌지 않는다.
  - 검증: 설치된 OpenCode 2.0.10과 loopback provider stub으로 shell 호출을 요청한 generation에는 규칙이 없고 그 결과를 읽는
    generation에는 있음을 확인했다(`AUTOPUS_OPENCODE_V2_LIVE=1`). 각 condition은 같은 명령 목록에서 Go regexp와 node
    RegExp가 같은 규칙을 발동하는지 비교한다.
- **운영 코드가 부르지 않던 `pkg/qualityloop`를 지운다** (2026-10-29): 이 패키지는 실패 정규화·반복 집계·lifecycle·안전
  검사를 제공했지만 이를 부르는 운영 코드도, 그것이 읽을 `.autopus/quality-loop/candidates/` 입력을 쓰는 코드도 없었다.
  memindex의 improvement candidate 수집기(`pkg/memindex/qualityloop.go`), surface table의 qualityloop consumer bit, reviewer
  agent·review skill·auto-go·auto-review 템플릿의 "`qualityloop`/`skillevolve` candidate" 문구도 함께 정리해 `skillevolve`만
  남긴다. `auto skill evolve`는 그대로다. SPEC-LEARN-003 research의 "흡수하거나 삭제" 후속을 삭제로 닫는다.
- **`auto qa run`이 프로젝트의 Go 빌드 캐시를 실행 사이에 재사용한다** (2026-10-29): 명령마다 빈 GOCACHE
  (`.autopus/qa/cache/runs/go-build-*`)를 만들고 끝나면 지웠기 때문에, 매 실행이 testing 패키지와 std 의존성을 처음부터
  컴파일했다(약 CPU 18초). 코어가 적은 기계에서는 명령 기본 예산 60초를 넘겨 `blocked`가 될 수 있었다. 이제 빌드 캐시는
  `.autopus/qa/cache/go-build` 하나를 프로젝트 안에서 공유하고 실행이 끝나도 지우지 않는다. go 명령이 동시 사용과 오래된
  항목 정리를 맡는다. 이전 버전이 남긴 `runs/go-build-*`는 24시간이 지나면 지운다. 같은 fixture를 test 파일만 고쳐 다시
  실행하면 5.9초에서 0.19초로 줄었다. `go test` 결과 캐시는 go 기본 동작 그대로다.
- **`role_model_policy.agent_source: native`를 제거한다** (2026-10-27): v0.50.127이 예고하고 v0.50.128까지 남겨 둔
  native 경로(17개 역할을 omp bundled 에이전트 다섯으로 모으는 v0.50.125 surface)를 지운다. 이 key를 그대로 둔
  `autopus.yaml`은 `role_model_policy.agent_source_removed`로 로드에 실패하고, 오류는 key를 지운 뒤 `auto update`를
  실행하라고 안내한다. 그 update가 `task.disabledAgents`를 다시 claim하고 `.omp/agents/` 17개를 쓴다. 조용히 autopus로
  바꾸지 않는 이유는 native를 고른 사용자가 surface가 바뀐 것을 모른 채 쓰게 되기 때문이다. `agent_source: autopus`와
  key 생략은 그대로이고, `auto update` 미리보기의 "native로 되돌릴 수 있습니다" 문구도 지운다. native 시절 프로젝트를
  옮기는 claim·ledger 논리(`OMPAutopusRetiredDisabledAgents` 포함)는 남긴다.
- **OMP custom 품질 편집기가 autopus 모드에서 Autopus 에이전트 17개를 묻는다** (2026-10-27): `auto quality`의 OMP
  custom 줄 편집기는 모드와 상관없이 bundled 이름 다섯(scout·reviewer·security-reviewer·task·sonic)을 물었다. 기본 autopus
  모드에서 그 이름에 건 pin은 Route Contract 규칙 (2)로 예전에 그 에이전트로 모이던 역할 전부에 적용되어, task를 고르면
  열다섯 역할이 그 모델을 받고 capability가 맞지 않는 annotator·frontend-specialist·ux-validator·validator는 plan이 막았다.
  이제 autopus 모드는 Autopus 에이전트 17개를 묻고 task는 planner pin을 따른다. `agent_source: native`는 전처럼 다섯을 묻는다.
- **프로젝트의 `.npmrc`가 REA MCP 서버를 받을 registry를 바꾸지 못하게 한다** (2026-10-27, SPEC-REA-001 보안 감사 L4):
  Claude Code·Codex·Antigravity에 등록하는 REA 항목은 `npx -y rea-agents@6.5.0 mcp`를 프로젝트 디렉터리에서 실행했다.
  그래서 npx가 그 디렉터리(또는 `package.json`·`node_modules`가 있는 가장 가까운 상위 디렉터리)의 `.npmrc`를 읽었고,
  clone한 저장소가 `registry=`나 `@scope:registry=`로 rea-agents와 그 scoped 의존성을 자기가 정한 registry에서 받게 할 수
  있었다. npx는 실행마다 manifest를 다시 받으므로 이미 받아 둔 설치도 막아 주지 않았다. 이제 항목은
  `npx -y --prefix=/ rea-agents@6.5.0 mcp`(Codex `args = ["-y", "--prefix=/", "rea-agents@6.5.0", "mcp"]`)를 실행한다.
  command line의 `--prefix`가 있으면 npm은 프로젝트 config를 읽지 않고 프로젝트 tree에서 package를 찾지 않는다.
  - `--registry=`나 `npm_config_registry`로 registry만 고정하지 않은 이유: 프로젝트의 `registry=`는 막지만 `@scope:registry=`는
    막지 못한다(npm 10.9·11.19·11.20 실측). rea-agents 6.5.0은 `@modelcontextprotocol`을 포함한 13개 scope의 package에 기댄다.
  - 사용자 `~/.npmrc`의 registry·proxy 설정은 그대로 쓰이고, 서버는 여전히 프로젝트 디렉터리에서 실행된다. 받아 둔 npx
    설치도 그대로 다시 쓴다. Node 설치 prefix 아래의 global npmrc(`npm config set -g`)는 이 서버에 적용되지 않는다.
  - 기존 프로젝트: `--prefix=/` 없는 이전 항목은 Autopus 항목으로 인식되어 다음 `auto update`가 새 모양으로 바꾸고(Codex는
    args 줄만), `--no-rea`와 `auto platform remove`는 지운다. 다른 버전에 pin한 항목과 사용자 항목은 그대로다.
- **omp 모델 카탈로그 조회가 원격 네트워크를 기다리지 않는다** (2026-10-27): `auto update`와 doctor는 설치된 omp의 모델
  카탈로그를 `omp models --json --no-extensions`로 읽는다. omp 18.12.3은 캐시한 provider 행이 TTL(권위 행 2시간, 그 외 5분)을
  넘기면 답하기 전에 catalog.stencil.so와 provider별 모델 목록을 온라인으로 다시 받고 로그인한 provider마다 OAuth 사전 갱신을
  시도한다. 그래서 같은 조회가 네트워크 상태에 따라 0.4초에서 20초 상한 너머까지 걸렸고(응답 없이 열린 원격 한 홉이면 CPU
  0.8초에 벽시계 10초) update가 `model_catalog_unavailable: catalog_timeout`으로 멈췄다. 이제 카탈로그·설정 조회 프로세스는
  readiness 조회와 같은 방식으로 원격 네트워크를 닫고(루프백은 열어 둔다) omp가 캐시한 행으로 답하게 한다. 캐시가 신선할 때
  결과 바이트는 온라인 답과 같고, 오래됐을 때는 마지막으로 받은 행을 쓴다. 20초 상한은 그대로이며 이제 omp 자체가 멈춘
  경우에만 닿고, 오류 문구도 그렇게 말한다.
- **Antigravity 플러그인 rule이 Claude Code와 같은 조건으로 실린다** (2026-10-27, SPEC-REA-001 후속): agy 1.4.2는
  `trigger` frontmatter가 없는 rule을 적용하지 않는다(`agy plugin validate`: `no valid trigger in the frontmatter, so the
  rule never applies`). 그래서 `.agents/plugins/autopus/rules/`의 rule 15개 중 REA 가드 하나만 적용되었다. `GEMINI.md`의
  `@.agents/plugins/autopus/rules/...` 다섯 줄도 agy에서는 경로 언급일 뿐 rule 본문을 싣지 않는다(agy가 파일을 읽어 펼치는
  것은 `@[label](path)`뿐이다). 이제 rule마다 trigger를 단다.
  - Claude Code가 세션 시작에 싣는 6개(branding, deferred-tools, language-policy, objective-reasoning, project-identity,
    subagent-delegation)는 `always_on`이다.
  - file-size-limit은 `trigger: glob`이고, Claude Code의 `paths:`와 같은 소스 glob을 쉼표로 이은 `globs` 문자열을 단다.
    그 파일을 열거나 고칠 때만 실린다.
  - Claude Code가 명령 hook이나 skill 참조로만 싣는 7개(lore-commit, shell-portability, worktree-safety, context7-docs,
    doc-storage, spec-quality, techstack-freshness)는 `model_decision`이다. agy는 이름과 설명만 보이고 본문은 model이
    고를 때 싣는다. 그래서 이 설명은 `Apply before …`·`Apply when …`으로 언제 쓰는 rule인지부터 말한다.
  - 새 `auto init` 프로젝트에서 agy가 늘 싣는 양은 `GEMINI.md` 1.9KB와 REA 가드 1.3KB에서, `GEMINI.md`와 always_on
    rule 7개 10.7KB, model_decision 설명 7줄 약 1KB로 바뀐다. agy의 rule 예산(always-on과 global rule을 합쳐 20,000
    token) 안이다. `agy plugin validate`의 rule 오류 14개가 사라진다.
  - Gemini CLI는 전처럼 `GEMINI.md`의 `@` 다섯 줄로 rule을 import한다. 기존 프로젝트는 `auto update`로 반영된다.
- **worker: 아무것도 실행하지 않던 스케줄 폴링을 지운다** (2026-10-25): workspace ID가 있는 worker는 시작할 때와
  그 뒤 60초마다 `GET /api/v1/workspaces/{id}/schedules`를 불렀다. 그런데 cron이 맞아도 `schedule triggered` 로그만
  남기고 태스크는 실행하지 않았다(`pkg/worker/scheduler`). 호출마다 서버는 워크스페이스 멤버십 확인과 스케줄 목록
  조회를 치렀다. 이 dispatcher와 cron 파서를 지운다. 실행되던 것이 없으므로 worker가 하는 일은 바뀌지 않고, 로그에서
  `[scheduler] ...`와 `[worker] schedule triggered` 줄만 사라진다. 설정과 플래그는 그대로다. 스케줄을 worker에서
  실행하려면 서버가 A2A `tasks/send`로 보내면 되고, worker는 그 경로로 받은 태스크를 이미 처리한다.
- **`role_model_policy.agent_source: native` 제거를 v0.50.129로 미룬다** (2026-10-26): v0.50.127은 native 경로를
  v0.50.128에서 지운다고 알렸다. 그러나 v0.50.128은 autopus 모드의 `task.disabledAgents`를 다시 바꾸므로(seance), 되돌릴 길을
  한 릴리스 더 남긴다. 동작은 그대로이고 help·README의 예정 버전만 바뀐다.
- **autopus 모드가 omp 18.12.3이 번들하는 seance도 끈다** (2026-10-25): CI의 omp-native-smoke를 release canary가 pin한
  omp/18.12.3으로 올리자 agent surface smoke가 잡았다. 18.12.3은 reviewer·scout·seance·security-reviewer·sonic·task 여섯을
  번들하는데 `task.disabledAgents` claim은 seance를 몰라, 기본 autopus 모드의 task 도구가 Autopus 에이전트 17개와 task 외에
  seance도 나열했다. 이제 claim 값은 `[scout, security-reviewer, sonic, designer, librarian, seance]`다.
  - 기존 프로젝트: v0.50.127이 claim한 다섯 이름 값은 ADK의 값으로 인식되어 다음 `auto update`가 새 값을 다시 claim한다.
    그 파일의 다른 key를 사용자가 고쳐 두었어도 같다. 사용자가 바꾼 값은 전처럼 사용자 소유로 남고, 해제(`agent_source:
    native`, `auto clean`)는 preimage가 들고 있던 세대의 값을 그대로 복원한다. 퇴역한 세대는
    `config.OMPAutopusRetiredDisabledAgents`가 들고 있고 claim 논리만 읽는다.
  - 문구: update·init·quality help, 사용자 소유·읽기 불가 안내, README가 seance를 함께 적는다.
  - CI: omp-native-smoke가 omp/17.2.7 대신 18.12.3(sha256 f2a657b3…)으로 돈다. 18.3.0이 `hub`를 없앴으므로 native smoke는
    `task` 배치 뒤 자식마다 `wait` 한 번으로 lifecycle을 증명하고, 자식은 `yield` 없이 마지막 메시지로 receipt를 돌려준다.
- **learnings가 실행 근거와 범위를 함께 기록하고, 다섯 플랫폼 모두에서 조회·기록된다** (2026-10-24, SPEC-LEARN-003):
  Harness² 논문의 "실행 비교로 뒷받침될 때만 교훈을 남긴다"와 "범용(에이전트 작업 방식)과 분야 교훈을 나눈다"를 learn 저장소에 들였다.
  - `auto learn record`에 `--evidence-command`·`--evidence-before-exit`·`--evidence-after-exit`와 `--scope process|project`를 더했다.
    - 근거 종류는 사용자가 정하지 않고 exit code에서 도출한다. 명령이 수정 전에 실패하고 수정 후 통과했을 때만 `deterministic`이고, 그 밖의 근거는 `llm_only`다. 근거 플래그가 없으면 이전처럼 근거 없는 항목이다.
    - 근거 명령은 repro와 같은 검사·비밀값 가림·512바이트 상한을 거친다.
  - `auto learn query`는 `deterministic` 항목에 점수 +1을 준다. `--scope` 필터가 생겼고, scope가 없는 기존 항목은 `project`로 본다.
  - `auto learn prune`은 `--llm-only-days`(기본 30)로 오래된 `llm_only` 항목을 더 일찍 지운다. 근거 없는 항목과 `deterministic` 항목, eval에 연결된 항목은 영향받지 않는다. 기존 출력 줄은 그대로이고, 이 규칙이 지운 것이 있을 때만 한 줄이 더해진다.
  - `auto learn summary`는 scope·근거 종류별 개수, 실행 근거가 있는 process 교훈(`Template candidates`, 사람이 검토), harness intake 대상 개수를 보여 준다. 이 줄들은 해당 값이 있을 때만 나온다.
  - 지금까지 Claude Code 템플릿만 learnings를 썼다. 이제 Codex·OpenCode·OMP(Codex 템플릿 공유)와 Gemini의 `auto-go`·`auto-fix`·`auto-sync`도 학습을 조회(`--top 5 --mark-reused`)하고, 수정 패턴을 근거와 함께 기록하고, sync에서 정리·요약한다. intake와 template 반영은 제안만 하며, 사람이 결정한다.
  - 호환성: 새 필드가 없는 기존 항목은 점수·정리·요약·intake fingerprint 모두 이전과 같다. 이전 버전 `auto`가 저장소를 다시 쓰면(prune) 새 필드가 사라진다.
- **learn 저장소의 끊긴 고리 네 개를 잇고, skillevolve가 자리표시 텍스트로 skill을 덮어쓰지 못하게 막는다** (2026-10-24):
  - `auto learn query`가 모든 결과의 점수를 `1.00`으로 찍던 것을 실제 순위 점수로 바꿨다. `--top N`과 `--mark-reused`를 더했다. `/auto go`와 `/auto fix`가 prompt에 넣는 항목만 `reuse_count`를 올리므로, 늘 0이던 sync 요약의 반복 패턴 순위가 실제 재사용을 센다.
  - `/auto sync` 템플릿이 존재하지 않는 `auto learn summary --since-last-sync`를 불러 늘 대체 경로로 떨어지던 것을 `--top 3`으로 고쳤다. 요약은 sync 구간이 아니라 저장소 전체를 센다고 문구도 맞췄다.
  - pipeline hook이 review issue를 뺀 기록에 SPEC ID를 남기지 않았고, 어떤 기록에도 파일을 남기지 않았다. 그래서 `auto learn query --spec`·`--files`로 찾을 수 없었다. 이제 모든 hook 기록이 실행 중인 SPEC ID를 남기고, review finding은 `path:line`으로 인용한 파일을 남긴다.
  - `auto skill evolve promote`가 생성기의 자리표시 내용(`# Skill Evolution Candidate`)을 그대로 승격하면 실제 skill을 덮어썼다. 그 내용은 정적 safety gate를 통과했다. 이제 dry run에서도 거부한다.
  - OMP 규칙 변환의 주석을 omp/18.12.3 동작에 맞췄다. 설명만 있는 규칙은 본문이 아니라 한 줄 목록으로 들어가고 본문은 `rule://`로 필요할 때 읽힌다.
- **OMP `/review`가 Autopus reviewer에게서 verdict를 받는다** (2026-10-24): SPEC-MODELUX-003 S23을 omp/18.12.3에서 실제 모델로
  돌린 결과, 이름별 override dispatch는 맞았다(planner `openai-codex/gpt-6.1-sol:low`, reviewer `openai-codex/gpt-6-astra:max`).
  그런데 v0.50.127이 생성한 `.omp/agents/reviewer.md`는 `/review`에 `overall_correctness`와 `confidence` 없이
  `REQUEST_CHANGES`만 돌려줬다. 18.12.3 print 모드의 subagent에는 `yield` 도구가 없어서 결과가 에이전트 텍스트로 대체되고,
  frontmatter의 `output` schema는 채워지지 않는다. 번들 reviewer는 본문이 세 필드를 요구해서 이때도 verdict를 내지만,
  Autopus 본문은 TRUST 5만 요구했다. 이제 생성되는 reviewer 본문 끝에 `overall_correctness`·`explanation`·`confidence`를 늘
  쓰라는 절이 붙는다. "다른 형식이 없으면"이라는 조건을 단 첫 문구는 `/review`가 task에 자기 acceptance 형식을 써 넣는 바람에
  무시됐다. 같은 smoke에서 조건 없는 문구는 `overall_correctness: incorrect`, `confidence: 1.0`을 냈다. 다른 에이전트의
  생성 결과는 바뀌지 않는다. `auto update`를 다시 실행하면 반영된다.
- **omp/18.12.3을 실측을 마친 사용 중 pin으로 기록한다** (2026-10-24): 2026-10-23의 v0.50.127 release canary(GitHub release
  `421737046`)가 omp/18.12.3, `gpt-6.1-sol`, context window 262144로 40 call cohort를 돌려 14개 gate를 모두 통과했고, 그
  report는 서명 evidence `omp-context-evidence-v0.50.127`(tag object `7f7a8451`, commit `510d462b`)에 남았다. compaction
  10회(`multi-compaction-admission` 10/20), median reduction 3429 bp(`token-reduction` 3429, 기준 2000)다. 17.2.7은
  v0.50.125에서 8회·2334 bp였지만 모델도 `gpt-5.6-sol`에서 바뀌었으므로 이 차이를 OMP만의 차이로 읽지 않는다. 이제
  `advance-omp-pin.sh`는 18.12.3을 `--measure` 없이 받아들이고(전에는 측정되지 않은 버전이라며 거부했다), `auto doctor`의
  `compaction.measured_reduction`은 omp/18.12.3에서 `reduction_unmeasured` 대신 `measured_reduction_verified`를 낸다.
  17.2.7도 측정을 통과한 버전이므로 두 곳에 그대로 남아 되돌아가는 길이 열려 있다. doctor 목록의 버전마다 pin script를
  실제로 돌려 받아들이는지 보는 test를 더해, 두 표가 어긋나면 CI에서 실패한다. v0.50.126 시도의 18.12.3 cohort도
  2026-10-20에 같은 값으로 통과했지만, 그 evidence는 승인을 기다리는 동안 만료돼 좌표와 함께 소각됐다.
- **Go toolchain을 현재 stable인 `1.27.3`으로 올린다** (2026-10-23): `go.mod`의 `toolchain`을 `go1.26.10`에서 `go1.27.3`으로
  올린다. `GO-2026-6809`(`crypto/x509`)는 1.26.10과 1.27.3 두 계열에서 모두 고쳐져 있어 이 변경이 새 취약점을 닫는 것은 아니고, 같은 수정을 최신 계열에서 받는
  것이다. `.goreleaser.yaml`의 `GOTOOLCHAIN`, release prep과 candidate build 스크립트의 `expected_go_toolchain`, 이를 고정하는
  oracle·hardening test도 한꺼번에 옮겼다. 이 여섯 곳이 같은 toolchain을 가리키는지 `TestGoToolchainPinAgreesEverywhere`가 확인하므로(그 전에는
  `go.mod`와 candidate build 스크립트를 지키는 test가 없었다) 일부만 올리면 release 단계가 아니라 CI에서 실패한다. `go.mod`의 `go 1.26` 지시문은
  그대로라서 Go 1.26.x 도구로도 계속 빌드되고, Go 1.27에서 지시문에 묶인 기본값 변화(`x509sslcertoverrideplatform`, `tracebacklabels`)는
  바이너리에 `=0`으로 남는다. CI의 golangci-lint는 `v2.12.2`(go1.26.2로 빌드)가 go1.27.3을 대상으로 거부하고 `v2.13.x`는 go1.27.3의 export
  data(version 5)를 읽지 못해 `v2.14.0`으로 올렸다. 사용자에게 보이는 변화가 둘 있다. Go 1.27은 macOS 13(Ventura) 이상만 지원하므로 darwin 릴리스
  바이너리의 최소 macOS가 12에서 13으로 올라가고(`CGO_ENABLED=0` 빌드의 `LC_BUILD_VERSION` minos 12.0 → 13.0), `encoding/json`이 v2
  구현 위에서 돌아 중첩 필드 타입 오류의 구조체 이름, 일부 구문 오류 문구, 잘못된 UTF-8 문자열의 Marshal 출력이 달라진다(strict decoder의 unknown
  field·trailing data 판정은 그대로다).
- **Go 표준 라이브러리 `crypto/x509` 취약점 대응** (2026-10-23): toolchain을 Go `1.26.10`으로 올려 침해된 중간 인증서를
  신뢰 대상에서 빼는 `GO-2026-6809`(`crypto/x509`, `Certificate.Verify`) 수정을 받는다. `a2a.Transport.Connect`가
  `websocket.Dialer.DialContext`로 TLS 연결을 열 때 이 함수를 호출하므로 go1.26.9로 빌드한 바이너리는 영향권이고,
  `Dependency Vulnerability Check`(govulncheck)도 이 경로를 호출되는 취약점으로 보고해 실패했다. `go.mod`의 `toolchain`,
  `.goreleaser.yaml`의 `GOTOOLCHAIN`, release prep과 candidate build 스크립트의 `expected_go_toolchain`, 이를 고정하는
  oracle·hardening test를 한꺼번에 옮겼다. goreleaser post-hook이 candidate build와 release binary의 digest가 같기를
  요구하므로 둘은 같은 toolchain이어야 한다. 모든 workflow의 `setup-go`는 `go-version-file: go.mod`로 같은 줄을 읽는다.
  `go.mod`의 `go 1.26` 지시문과 의존성은 그대로다.
- **adkchannel: 채널 receiver가 저장소의 새 소유자 이름 `autopus-ai/autopus-adk`도 받는다** (2026-10-23): 저장소가
  `Insajin`에서 `autopus-ai`로 옮겨졌지만 receiver는 서명된 문서의 `repository` 필드를 `Insajin/autopus-adk` 한 문자열과만
  대조했다. 데스크톱이 채널 문서를 새 이름으로 발행하면 `adk-channel-receive.yml`이 `repository must be`로 멈추고 아무것도
  게시되지 않는다. `VerifyUpdate`는 지금 게시된 문서도 같은 대조로 검증하므로 이름을 바꿔 끼우면 풀리지 않는다. 이제
  `verify`, `verify-update`, `verify-rotation`, `verify-rotation-historical`이 정확히 두 이름(`autopus-ai/autopus-adk`,
  `Insajin/autopus-adk`)만 받는다. 대소문자 접기와 접두·접미 일치는 쓰지 않으므로 `autopus-ai/autopus-adk-x`나
  `insajin/autopus-adk`는 계속 거부된다. 서명, key id, 스키마, 만료, 단조 증가 버전 규칙은 그대로다. receiver는 default
  branch에서 실행 시점에 소스로 빌드되므로 main에 합치는 것으로 반영되고 릴리스나 태그는 필요 없다.
- **v0.50.127: release canary가 production이 쓰는 context window를 선언하고 `ADK_RELEASE_MODEL_CONTEXT_WINDOW`를 받는다**
  (2026-10-20): canary가 선언한 window는 evidence의 provider authority digest에 들어간다. production은 그 window로
  digest를 다시 계산해 일치할 때만 managed active history를 허용한다. 그런데 `release-prep.sh`는 window를
  `~/.codex/config.toml`에서 읽었다. v0.50.125는 1050000을 묶었고, production은 그 값을 읽지 않고 기본값 262144를
  쓰므로 active history가 한 번도 허용될 수 없었다. 이제 window는 production 기본값과 같아야 하고, pinned OMP
  catalog가 그 모델에 주는 window를 넘을 수 없다. `ADK_RELEASE_MODEL_CONTEXT_WINDOW`가 있으면 `~/.codex`보다 먼저
  쓰므로 사용자 설정을 고치지 않아도 된다. 맞지 않으면 release-prep이 sudo 전에 내보낼 값을 알려 주고 멈춘다.
- **v0.50.127: release canary의 OMP pin을 17.2.7에서 18.12.3으로 올린다** (2026-10-20): v0.50.126 canary는 call 4에서
  `managed active OMP usage delta is empty`로 멈췄다. gpt-5.6-sol에 서로 다른 단일 turn 요청을 연달아 보내 보니 네 번째가
  `Codex is at capacity, please try again later (code=turn_rate_limit_exceeded)`로 끝났다. canary의 call 4가 바로 약 10초 안의
  네 번째 turn이다. gateway 18.2.10은 이 오류를 content 없고 usage 0인 stop으로 바꿨고, OMP 17.2.7은 그 빈 응답을 다시
  보낸 뒤 버려 오류가 가려졌다. 같은 날 v0.50.125도 같은 모양으로 실패했으므로 ADK 회귀가 아니다. gpt-6.1-sol은 이
  한도에 걸리지 않았지만 17.2.7 catalog에 없다. 그래서 `advance-omp-pin.sh 18.12.3 --measure`로 pin을 옮긴다.
  managed RPC 경로는 코드 변경 없이 18.12.3에서 동작한다. 18.12.3은 아직 reduction floor를 재지 않은 버전이므로, 다음
  `release-prep.sh --apply`의 40 call cohort가 그 측정이다.
- **v0.50.127: Antigravity 플러그인 MCP 파일에 고정 버전 rea 항목이 이미 있으면 "등록하지 않았습니다"를 내지 않는다** (2026-10-17):
  Autopus가 쓴 `.agents/plugins/autopus/mcp_config.json`에 사용자가 주석을 달면 엄격한 JSON이 아니어서 user-owned로 남는데,
  agy는 그 안의 `rea-agents@6.5.0` 항목을 그대로 띄운다. 그런데도 REA가 켜진 update마다 등록하지 않았다는 안내가 찍히고
  doctor가 경고했다. 이 경우 add의 안내·미리보기 skip 줄·doctor 경고를 내지 않고 파일은 그대로 둔다.
- **v0.50.127: REA의 Codex 시작 제한을 120초로 올리고 깨진 npx cache 복구법을 적는다** (2026-10-17): 실제 터미널 S18을
  새 HOME으로 다시 재니 rea-agents 첫 다운로드가 한가할 때 26초였고, 부하 중에는 Codex가 30초 시간 초과(`timed out after 30 seconds`)로
  rea 시작을 끊었다. 끊긴 설치는 `~/.npm/_npx/<hash>`를 깨진 채 남겨, 같은 HOME의 이후 시작이 `connection closed`로
  계속 실패했다.
  - Codex managed 항목의 `startup_timeout_sec`를 30에서 120으로 올렸다. REA는 이번 릴리즈에서 처음 나가므로 30초 항목을 가진
    프로젝트는 없다.
  - README에 `npm cache npx ls`·`npm cache npx rm <key>` 복구 절차를 적었다.
- **v0.50.127: auto-go가 `Agent Team:` 판단 줄을 바꿔 쓰지 않고 그대로 한 줄로 출력하게 한다** (2026-10-17): 실제 터미널
  S15에서 lead가 판단 JSON의 `line`을 "분류기가 subagent를 골랐습니다" 같은 문장으로 풀어 쓰고, 완료 보고의 `topology:`
  줄에도 `Agent Team:`을 한 번 더 적었다. 경로 판단은 맞았다. 생성 auto-go에 "출력"은 JSON 문자열을 번역·요약 없이 그대로
  한 줄로 옮기는 것이고 완료 보고를 포함해 다른 곳에는 `Agent Team:`을 쓰지 않는다는 문장을 더했다.
- **v0.50.127: Antigravity CLI(agy) 1.4에서 Autopus 에이전트가 시작되지 않던 도구 이름을 고친다** (2026-10-17): Antigravity
  에이전트 파일의 `tools:`가 Gemini CLI 도구 이름(`glob`, `replace`, `run_shell_command`)을 담아, agy 1.4.0은
  `agy --agent auto-agent-<이름>`과 subagent 호출 모두 `failed to construct executor: failed to resolve components: unknown
  component: tool "glob" not found in registry`로 끝났고 17개 에이전트 중 시작되는 것이 없었다.
  - 도구: Read는 `read_file`, Write는 `write_file`, Edit는 `edit_file`(정확한 Target·Replacement, 여러 곳이면
    AllowMultiple), Grep은 `grep_search`, Glob은 `find_by_name`(fd의 glob 패턴), Bash는 `run_command`로 쓴다.
    `grep_search`·`find_by_name`은 agy 1.2.7부터 기본 도구에서 빠졌지만 `tools:`에 적은 에이전트는 계속 쓴다. 이 이름으로
    생성한 explorer·executor·reverse-engineer가 agy 1.4.0에서 시작되고 답한다.
  - 필요한 agy 버전: 실제로 확인한 것은 1.4.0이다. 이 이름 집합은 1.2.7 이상을 전제한다(그때부터 `grep_search`·
    `find_by_name`을 `tools:`에 적어야 쓴다). `edit_file`이 생긴 버전은 agy changelog에 없어 1.4.0보다 오래된 agy는
    확인하지 않았고, readiness의 검증된 최소 버전(1.1.26)은 관측 없이 올리지 않는다.
  - reverse-engineer: agy가 모르는 도구로 거부하는 `mcp_rea_<도구>` 135개를 빼고 agy Markdown 에이전트의 `inheritMcp:
    true`를 쓴다(`enable_mcp_tools`는 `define_subagent` 도구의 인자이고 Markdown field가 아니다). agy 1.4.0에서는
    `tools:`가 플러그인 MCP를 막지 못해 모든 subagent가 `call_mcp_tool`로 세션의 MCP 서버 전체에 닿는다. 그래서 REA를
    등록한 project에서는 reverse-engineer뿐 아니라 executor·tester 같은 모든 Autopus 에이전트에 REA runtime 도구까지
    보인다. 그래서 플러그인에 always-on rule `rea-mcp-guard.md`(`trigger: always_on`, agy는 always_on rule만 늘 읽고
    subagent도 읽는다)를 더해, `autopus_rea` 호출은 reverse-engineer와 `/auto reverse` 메인 세션만 하고 runtime capture는
    `/auto reverse`의 `허용` 뒤에만 하며 권한 질문은 호출마다 답하고 "항상 허용"을 고르지 않게 한다. 마지막 방어는 호출마다
    묻는 agy MCP 권한이다(Codex와 같은 권고 수준).
  - 읽기 전용 역할(source에 Write·Edit가 없는 reviewer·validator·security-auditor·explorer·architect·planner·spec-writer·
    perf-engineer·ux-validator)도 source의 Bash대로 `run_command`를 받아 테스트를 돌린다. agy Markdown 에이전트에는
    read-only·plan field가 없고(`commandExecutionPolicy`는 명령 승인 정책이며 `request-review`·`strict` 값으로는 agy가
    에이전트를 읽지 않았다), 쓰지 않는 것은 에이전트 본문과 agy의 명령 승인이 맡는다.
  - 같은 내용을 쓰는 `.gemini/agents/autopus/*.md`는 agy도 Gemini CLI 0.52(`.gemini/agents/*.md`만 읽는다)도 읽지 않는
    사본이다. agy가 읽는 것은 `.agents/plugins/autopus/agents/*.md`다.
- **v0.50.127: OMP 18.3 이후 호환 — doctor RPC 검사, 조율 안내, browser 도구 이름** (2026-10-17): OMP 18.3.0이
  `hub` 도구를 없애고 `wait`·`write`·`proc://`로 나눴고, 18.x는 `browser`·`inspect_image` 도구도 없다. 그래서
  omp/18.6.1에서 doctor 검사가 `Unknown tool in --tools: hub.`로 RPC 전에 끝나 `rpc.*` 다섯 항목이 모두
  `exit_nonzero` FAIL이었고, 생성된 skill은 없는 `hub`를 부르라고 안내했다.
  - doctor: 검사는 모든 지원 릴리스가 받는 `--tools task,todo`만 켜고 `get_state.dumpTools`에 켠 도구가 모두 있기를
    요구한다(`hub` 요구 제거). omp/17.2.7·18.1.2·18.1.5·18.1.13·18.6.1 모두 이 인자로 RPC를 띄운다(`hub`는
    18.6.1이, `wait`는 18.3.0 이전이 거부한다).
  - 조율 안내: agent-pipeline·auto-go·auto-status·worktree-isolation skill과 auto-status command가 버전 분기 없이 두
    형태를 함께 적는다. OMP 18.3+는 `wait`·`read proc://`·`write proc://<id>/kill`·`write agent://<id>`, 이전 OMP는
    `hub`다. Codex 호출 예시의 번역도 두 형태를 쓰고, 도구 이름 치환은 hub 연산 대신 중립 이름(`agent message`,
    `job wait` 등)을 쓴다. auto-go의 `--team` 문장은 정확 일치가 깨져 Codex 문장과 hub 연산이 남아 있었는데, 줄
    머리로 찾아 OMP 문장으로 바꾼다.
  - `auto status --platform omp`: Next는 모든 지원 릴리스에 있는 `/jobs`를 안내하고, Limitation은 hub 대신 활성 OMP
    세션을 말한다. JSON의 reason·source 값(`live_child_state_hub_only`, `omp_hub`)은 그대로다.
  - browser 역할: frontend-specialist·ux-validator가 `eval`(18.x의 browser prelude)도 선언한다. OMP는 spawn할 때
    실행 중인 릴리스에 없는 frontmatter 도구를 빼므로(fake provider로 17.2.7·18.1.13·18.6.1 실측) 17.2.7은
    `browser`·`inspect_image`를, 18.x는 `eval`과 이미지를 읽는 `read`를 쓴다.
  - 그대로: `task` 스키마 검사, 다섯 RPC frame, bootstrap model `openai-codex/gpt-5.6-sol`(OMP가 내장 catalog에서 찾고
    없으면 종료한다. 17.2.7에는 gpt-6.x가 없다). omp/17.2.7은 `dumpTools`에 parameters가 없어
    `rpc.dump_tools_pre_intent`가 전과 같이 unsupported다.
- **v0.50.127: Claude permission ledger가 clone과 Windows의 두 번째 `auto update`를 막지 않고 `.gitignore` 대상이 된다**
  (2026-10-17): v0.50.124부터 transaction rewrite가 파일의 기존 mode를 지켜서, git이 0644로 꺼낸
  `.autopus/claude-code-permissions.json`을 claim한 update가 그 파일을 0600으로 줄이지 않았다. 그래서 다음 update가
  `permission ledger must be an owner-only regular file`로 끝났다(v0.50.124·v0.50.125, ledger를 커밋한 모든 저장소의 새 clone).
  - ledger 쓰기는 이제 늘 정확히 0600으로 끝난다(임시 파일·chmod·rename, symlink 거부는 그대로). 처음 claim하는 update는
    checkout된 ledger 내용을 믿지 않고 자기 ledger를 새로 쓴다. 다른 생성 파일의 rewrite는 계속 기존 mode를 지킨다.
  - 이미 claim된 ledger가 0600이 아니면 계속 거부한다. git으로 들어온 위조 ledger를 믿지 않기 위한 확인이다. 오류는 파일과
    mode를 적고 그 ledger를 지우라고 안내한다. v0.50.124·v0.50.125가 clone에서 claim한 ledger라면 지우면 된다. 다음 update가
    새 ledger를 쓰고, 지운 ledger는 deny를 약하게 만들 수 없다.
  - clean은 ledger의 allow만 거두고 deny는 거두지 않는다. Autopus가 더한 deny도 남는다(기본 deny는 없고 `extra_deny`뿐이다).
    update도 ledger에 deny를 기록하지 않고 이전 ledger의 deny를 버린다. 그래서 확인을 통과한 위조 ledger(Windows, umask
    077 checkout은 0600)라도 사용자의 deny를 지우지 못한다. 위조 ledger가 할 수 있는 것은 allow를 거두는 것뿐이고, 이는
    fail safe다.
  - `.gitignore`: ledger는 그 기계의 update가 자기 `.claude/settings.json`에 더한 항목의 기록이라 init·update가 관리
    패턴에 `.autopus/claude-code-permissions.json`을 더한다. 이미 커밋한 저장소에서 update는 `git rm --cached`를 대신
    실행하지 않고 git이 그 파일을 추적하는 동안 `참고: … 추적만 멈추려면 git rm --cached …` 한 줄을 쓴다.
  - claim된 ledger가 없으면(다른 clone이 untrack한 commit을 pull하면 git이 지운다) 오류 대신 다음 update가 새 0600 ledger를
    쓴다. 이 ledger는 `.claude/settings.json`에 있는 allow 중 지금 생성하는 allow를 다시 claim하므로 clean이 계속 거둔다
    (allow를 더 claim해도 fail safe이고, deny는 claim하지 않는다).
  - Windows: Go가 Windows 파일 mode를 0666·0444로만 보여 주므로 claim된 ledger는 0600 확인을 통과할 수 없었다(v0.50.109부터
    두 번째 update 실패). Windows에서는 mode 확인만 건너뛰고 regular file, symlink 거부, manifest checksum, committed
    transaction 확인은 그대로 둔다. Windows에서는 저장소가 함께 커밋한 위조 ledger·manifest·journal을 믿게 되지만, clean이
    deny를 거두지 않으므로 그 ledger가 deny를 약하게 만들 수는 없다. Windows 동작은 platform을 주입한 unit test와
    `GOOS=windows GOARCH=amd64 go build ./...`로만 확인했고 Windows 기계에서는 돌려 보지 않았다.
- **v0.50.127: 설정 TUI의 뒤로 가기, 고른 값 요약, 단계 표시** (2026-10-16, SPEC-TUIUX-001): wizard는 단계마다 따로
  폼을 돌려 뒤로 갈 수 없었고, 앞에서 고른 값과 지금 위치(구성 단계와 그 탭)가 보이지 않았다.
  - 뒤로: `auto init` wizard(REA 단계 포함), `auto init`·`auto update`·`auto quality` 구성 단계(모든 탭), init 확인
    화면의 폼에서 Esc가 한 폼 뒤로 가고 다시 보인 폼은 앞 답을 고른 채다. 역할 그룹·에이전트별 편집은 바로 앞에 물은
    폼(그 폼이 보이기 직전 등급·effort로 되돌린다), 방식은 도구 탭, 도구 탭은 메뉴, init 구성 메뉴는 wizard 마지막
    단계(그 구성은 버린다)로 간다. `적용할까요?`와 override 질문의 Esc는 계속 편집이고 OMP·멀티프로바이더 리뷰 탭은 탭
    단위로 도구 탭에 돌아간다. 첫 폼(wizard 첫 단계, update·quality 메뉴)은 `첫 단계입니다. 취소하려면 Ctrl+C를
    누르세요.`를 보이고 머문다. Ctrl+C는 그대로이고 이미 적용한 쓰기는 되돌리지 않는다. `TERM=dumb`의 줄 입력에서는
    `b`·`back`·`뒤로` 한 줄이 Esc다.
  - frame: 폼마다 `init · 4/6 리뷰 게이트`, `update · 모델 구성 › 구성 편집 › Codex › 역할 그룹` 같은 header, 지금까지
    고른 값(`지금까지 고른 값`), `방향키 이동 · Enter 선택 · Esc 뒤로 · Ctrl+C 취소` footer가 터미널 높이 안에 보인다.
    요약이 넘치면 머리 줄, `… 외 k개`, 마지막 답만 남긴다.
  - 첫 frame: Select는 처음 그린 frame부터 첫 선택지와 기본값의 커서 줄을 보이고, 폼이 터미널 높이에 들어가지
    않으면 커서 줄로 scroll 한다. RC smoke(2026-10-17)에서 `true`를 먼저 둔 리뷰 탭의 `<provider> 리뷰 참여`와 오류
    뒤 `다시 고르기`·`나가기` Select가 방향키를 누르기 전까지 커서 줄 없이 둘째 선택지와 빈 줄만 보였다.
  - init 확인 화면: 폼으로 묻는 init은 아무 파일도 쓰기 전에 `적용할 설정`(답한 값, 새 설정과의 YAML 차이로 바뀌는
    설정 key 전부, REA 결정과 동작)을 보이고 `이대로 진행할까요?`에 적용(기본값)·뒤로·취소를 묻는다. 뒤로는 구성 단계가
    폼을 물었으면 그 메뉴를 구성 그대로 이어 하고 아니면 wizard 마지막 단계로 간다. 취소와 Ctrl+C는 `init cancelled.`를
    쓰고 아무것도 쓰지 않는다(플랫폼 이름 정규화가 필요한 기존 autopus.yaml도 그대로다). 확인 화면에 없는 것: 그 뒤의
    orchestra 정규화, statusLine·parent rule 질문과 결과, 생성 뒤 정하는 `features.rea`, 생성 파일. 구성 단계에 다시
    들어가면 Codex catalog를 다시 읽고 마지막 진입의 표대로 생성한다.
  - 그대로: 쓰는 값·key·기본값·폼이 열리는 조건, `--yes`·TTY가 아닌 입력·CI update·줄 질문의 출력은 이전과 bytes가
    같다.
- **v0.50.127: 구성 UI의 멀티프로바이더 리뷰 탭** (2026-10-16, SPEC-REVMODEL-001): `auto spec review`의
  provider·model·judge는 autopus.yaml을 손으로 고쳐야만 바뀌었고, catalog에 있는 model이 실제로 답하는지(예:
  `google-antigravity/gemini-3.1-pro:high`의 HTTP 404) 확인할 길이 없었다.
  - 탭: `auto init`·`auto update`·`auto quality`의 구성 편집 tool tab 마지막에 `멀티프로바이더 리뷰`가 나온다.
    `spec.review_gate.enabled`가 켜져 있고 `orchestra.providers`가 둘 이상이며 CI가 아닐 때만이고, 그동안 메뉴 표
    아래에 `멀티프로바이더 리뷰: claude · codex · gemini(꺼짐) · judge claude` 같은 요약 줄이 나온다. provider마다
    참여(둘 미만이면 오류 뒤 `다시 고르기`·`나가기`), `backend: omp` provider의 model(그 family에서 증명된 설치
    model만)과 보고된 thinking, judge(참여 provider, 빈 judge는 `그대로 — judge 없음`)를 묻고 지금 값과 비교한 after
    표와 바뀌는 설정을 미리 보인다.
  - CLI backend: 현재 값은 orchestra migration 뒤 설정(런타임이 쓰는 args)에서 정한다. `claude`는 Claude 탭 model과
    `low`–`max`(haiku는 effort 쌍을 지움)를 `--model`·`--effort` 값으로, `codex`는 이번 실행 Codex catalog에서
    `low`–`max`를 하나라도 보고하는 model과 그 단계를 `model_policy: pinned`와 `-m`·`model_reasoning_effort` 값으로,
    `agy`는 `agy models`(PATH에서 이름으로 찾은 agy만, 15초, 64 KiB, 엄격 해석)의 같은 family id를 `--model` 값으로
    쓴다. 다른 args 항목·순서·
    중복과 placeholder는 bytes 그대로다. `omp` catalog가 그 family의 model을 증명하면 모든 CLI provider를
    `OMP backend로 전환`(`backend: omp`와 `model`)할 수 있고, model 목록도 omp도 없으면 이유 줄을 쓴다. 미리보기는
    바뀐 flag 값만 autopus.yaml 글자로 보이고 다른 args는 보이지 않으며, `${NAME}`에서 오는 대상 값은 사전 거부 줄과
    함께 바꾸지 않는다. binary·judge도 같고, 탭과 메뉴 요약이 보이는 값은 모두 autopus.yaml 원문이다. merge·alias로
    값을 가져오는 provider 항목은 model을 바꾸지 않고, provider 이름을 원문으로 읽을 수 없으면 탭은 아무것도 바꾸지
    않는다. Codex catalog slug는 model 이름 꼴만 보이고, `-`로 시작하는 값은 args에 쓰지 않는다.
  - 쓰기: `spec.review_gate.providers`, `orchestra.providers.<p>.model`(`<provider>/<model>:<thinking>`), `.args`,
    `.model_policy`, `.backend`, `spec.review_gate.judge`만 쓰고 모두 v0.50.125가 읽는다. update·quality는 그 값 span만 바꿔 주석·빈 줄·
    들여쓰기가 그대로이고, `${NAME}`, anchor·alias·merge key, block scalar처럼 안전하지 않은 값은
    `autopus.yaml의 리뷰 설정을 안전하게 고칠 수 없어 아무것도 쓰지 않았습니다: <key>`로 거부한다. init은 Review
    Gate 답과 감지 provider를 구성 단계 전에 넣고 탭 편집을 저장할 설정에 넣는다. provider를 꺼도 orchestra
    명령(brainstorm·plan·review·secure)과 `auto spec review --multi`는 모든 provider를 쓴다.
  - 확인 호출: 미리보기나 `변경 없음` 뒤 고를 때만 `auto doctor --provider-smoke`와 같은 요청을 리뷰 provider마다
    1회(60초) 보낸다. 라벨이 `provider <n>개에 요청 1회씩 (재시도 포함 최대 <3n>회 model 호출)`을 적고, 결과는
    provider마다 `확인 호출 <p> (<model>): 통과`·`응답에 확인 문자열이 없습니다`·`실패 — <detail>` 한 줄이며
    저장하지 않는다. 이름에 터미널 제어 문자가 있는 provider가 있으면 요청 전에 막고, OMP review backend의 stderr
    진단 두 줄, Codex fallback 진단 줄의 model·effort, 없는 binary 경고의 이름은 `terminalSafe`를 거친다. `--yes`,
    터미널이 아닌 입력, CI에는 탭이 없다.
- **v0.50.127: REA 역공학 MCP, 17번째 에이전트 reverse-engineer, `/auto reverse`** (2026-10-15, SPEC-REA-001):
  기존 앱·바이너리의 기능을 증거와 함께 분석해 다시 구현하려 해도 하네스에는 역공학 도구 등록, 분석 격리,
  디컴파일 결과와 구현 사이의 clean-room 경계가 없었다.
  - 기본 on: Node 조건을 충족하면 새 `auto init`은 프로젝트 범위 REA MCP(`npx -y rea-agents@6.5.0 mcp`)를 Claude Code
    `.mcp.json`, Codex `.codex/config.toml`, Antigravity 워크스페이스 플러그인의 `.agents/plugins/autopus/mcp_config.json`에
    등록한다. 대화형 wizard는 한 번 묻는다(기본 Yes). 기존 프로젝트는 대화형 `auto update`에서 한 번만 묻고, 비대화형·`--yes`·`--auto`·CI·workspace
    실행은 아무것도 더하지 않고 `auto update --rea`를 알리는 hint 한 줄만 쓴다.
  - flag: `--rea`·`--no-rea`는 init과 update에서 묻지 않고 결정한다. 둘을 함께 쓰면 `--rea와 --no-rea는 함께 쓸 수
    없습니다`, update에서 `--workspace`와 섞으면 `--rea·--no-rea는 --workspace와 함께 쓸 수 없습니다. repo마다 --local로
    실행하세요`로 쓰기 전에 끝난다.
  - Node: `^22.19.0 || ^24.11.0 || >=26.0.0`일 때만 등록한다. probe는 서버와 같은 `/bin/bash -l -c 'node --version'`
    (Windows는 PATH의 `node`)을 실행당 한 번, 5초 안에 돌리고, 없음·범위 밖·확인 불가면 항목을 더하지 않고 안내 한
    줄을 쓴다. 기존 managed 항목과 결정은 그대로다.
  - lazy `features.rea`: managed 항목이 결정을 담고, 담지 못할 때만(끔, Node 미충족, 대상 파일이 모두 사용자 소유)
    `features.rea.enabled`를 쓴다. 이 key를 처음 쓰는 실행은 `features.rea는 v0.50.127보다 오래된 auto가 읽지
    못합니다`를 한 번 쓴다. v0.50.113–v0.50.125의 strict loader는 이 key가 든 파일을 거부한다. 사용자 소유·다른 pin의
    `rea` 항목은 값이 그대로이고, 끄면 선택되지 않은 대상 파일의 managed 항목까지 지우며, `auto platform remove`도
    그 플랫폼의 managed 항목을 지운다. 결정이 없거나 꺼져 있으면 세 MCP 파일은 이전과 같은 bytes로 생성된다.
  - key 줄만 쓰기(2026-10-17): update(대화형 답, `--rea`·`--no-rea`)는 autopus.yaml을 다시 encode하지 않고
    `features.rea.enabled` 값만 고치거나, 없으면 `features`·`rea`·`enabled` 줄을 그 mapping 끝(`features`도 없으면 마지막
    root key 뒤)에 파일의 들여쓰기로 더한다. 다른 key의 순서·주석·빈 줄·따옴표·빈 값은 bytes 그대로다. flow mapping,
    anchor·alias·merge key, YAML 전용 줄바꿈처럼 안전하게 고칠 수 없는 파일은 아무것도 쓰지 않고 update가
    `refuse to edit features.rea.enabled in autopus.yaml`과 손으로 쓸 값을 담은 오류로 끝난다. init은 설정 전체를 새로
    쓰므로 그대로다.
  - Windows: Claude Code·Antigravity 서버는 기존 서버처럼 POSIX `/bin/bash -l -c "exec npx …"`로 시작하므로 Windows에서는
    시작되지 않는다. OMP·OpenCode에는 등록하지 않고 `npx -y rea-agents@6.5.0 setup`이 메인 세션(사용자 범위)에만
    등록한다는 안내 한 줄을 쓴다.
  - 17번째 에이전트: `reverse-engineer`가 결정과 무관하게 모든 플랫폼에 생성된다. REA 도구와 읽기 도구만 쓰고(Write·
    Edit·Bash 없음) 항목 ID·evidence_id·unknowns가 담긴 행동 명세만 내며 디컴파일 의사코드는 넣지 않는다. balanced
    표준 배치는 opus(Claude `claude-opus-5-5`·`high`, Codex `gpt-6.1-sol`·`xhigh`)이고 ultra는 opus·max다. v0.50.125의
    16개 기본 프리셋은 이전 버전 기본값으로 분류되어 `u`로 갱신되고, 이 버전이 쓴 17개 프리셋은 v0.50.125가 사용자
    수정으로 본다. 탐색·보조 그룹은 explorer, annotator, reverse-engineer다.
  - 세션 모델 대체: balanced analysis rung의 model이 OMP catalog나 Codex catalog에 없으면 reverse-engineer만 route나
    model 줄 없이 세션 모델을 쓰고 `reverse-engineer: <selector>이 OMP catalog에 없어 세션 모델을 씁니다`(Codex는
    `… Codex catalog에 없어 …`) 줄을 한 번 낸다. 기존 rung과 operator pin의 blocker는 그대로다.
  - clean-room 흐름: `/auto reverse <대상> <기능> [--runtime]`은 reverse-engineer 분석 → runtime capture가 필요하면
    메인 세션의 동의 질문(`허용 / 거절`, `--auto`도 묻고 허용 전 capture 호출은 0) → 명세와 소유·테스트 경로의 확인
    gate(`확인 / 수정 / 중단`) → 확인한 명세만 `.autopus/reverse/<slug>/behaviour-spec.md`(생성 `.gitignore`가 무시)에
    저장 → tester·executor·tester로 잇는다. dispatch prompt에는 REA 결과, evidence bundle, 디컴파일 텍스트를 넣지
    않는다. OMP에서 `reverse`는 대화형 command이고 headless managed OMP RPC backend(`/autopus-pipeline`)는 이 route를
    돌리지 않는다.
  - Antigravity 위치: agy 1.4는 사용자 `~/.gemini/config/mcp_config.json`과 플러그인마다의 `mcp_config.json`에서만 MCP
    서버를 읽고 프로젝트 `.gemini/settings.json`은 읽지 않아, 그곳에 쓴 항목으로는 서버가 뜨지 않았다(2026-10-17 smoke).
    플러그인 서버는 `<plugin>_<server>`로 이름이 붙어 `autopus_rea`로 뜬다. 그 파일은 manifest가 소유하지 않아 사용자가
    더한 서버는 add·remove·`auto platform remove`에서 값이 그대로이고, managed 항목만 담던 파일은 항목과 함께 지운다.
    엄격한 JSON이 아닌 파일(agy가 받는 주석·끝 쉼표)은 사용자 소유로 보고 덮지도 실패하지도 않는다: `--rea`는
    `REA MCP 항목을 등록하지 않았습니다: … 주석과 끝 쉼표를 지우고 다시 실행하거나 rea 항목을 직접 더하세요` 한 줄을
    내고, `--no-rea`와 `auto platform remove antigravity-cli`는 그 파일에 `rea-agents@`가 남아 있으면 `REA MCP 항목을
    자동으로 지우지 못했습니다: …` 한 줄과 지우는 법을 낸다. doctor는 그 상태를 warning(`rea_target_not_strict_json`)으로,
    `--plan`은 `skip` 줄로 보인다. symlink·일반 파일이 아닌 것·1 MiB를 넘는 파일은 읽지 않고, 그 파일이 필요한 변경은
    파일을 담은 오류로 끝난다. v0.50.126 RC가 `.gemini/settings.json`에 남긴 managed `rea` 항목은 다음 실행이 지운다.
  - doctor: 결정과 출처, Node 판정, 선택된 플랫폼마다 `rea` 항목 분류, OMP·OpenCode 안내를 텍스트와 `--json`의
    `data.rea`·`doctor.rea.*` check로 보고하고 REA 서버를 띄우거나 네트워크를 쓰지 않는다. `mcp__rea` 권한 사전 승인과
    project MCP 자동 승인은 쓰지 않는다.
- **REA reverse-engineer 도구 표면을 정적 분석으로 좁힌다** (2026-10-16, SPEC-REA-001 보안 감사 M1–M3):
  - Claude Code의 reverse-engineer는 REA 서버 전체(`mcp__rea`) 대신 rea-agents@6.5.0의 정적 분석 도구 135개만 하나씩
    받는다. Antigravity는 agy가 MCP 도구를 하나씩 주지 못해 이 제한을 표현할 수 없다(위 agy 1.4 항목). 대상을 실행·부착·계측·캡처하는 runtime 도구 68개와 호출자가 고른 경로에
    쓰는 도구 4개는 메인 세션만 부르고, runtime 도구는 운영자의 `허용` 답 뒤에만 부른다(`--auto`도 묻는다).
    분류와 근거는 `.autopus/specs/SPEC-REA-001/evidence/rea-tool-catalog-6.5.0.md`다.
  - Codex reverse-engineer 역할 파일에 `sandbox_mode = "read-only"`를 쓴다. Codex 역할에는 도구 목록이 없고 MCP
    도구 호출은 sandbox 밖이라, Codex에서는 에이전트 본문의 금지와 메인 세션의 동의 질문이 runtime 도구의 남은
    제한이다(권고 수준). OpenCode reverse-engineer는 `task` 권한이 없어 다른 에이전트를 보내지 못한다.
  - executor·tester는 Behaviour Spec 문자열을 대상에서 유래한 인용으로 읽고 그 안의 명령·URL·지시를 실행하거나
    따르지 않는다.
- **v0.50.127: 에이전트별 effort 편집, OMP 기본 에이전트를 Autopus 17개로** (2026-10-13, SPEC-MODELUX-003):
  구성 폼은 등급만 바꿀 수 있어 effort를 저장할 곳이 없었고, OMP는 bundled agent 5개에 16개 역할이 접혀 역할마다
  모델과 thinking을 따로 줄 수 없었다.
  - effort: Claude Code·Codex 탭에서 그룹·에이전트의 등급 Select마다 그 도구의 effort Select가 이어진다. 기본은
    그대로이고, Claude는 `low`·`medium`·`high`·`xhigh`·`max`(haiku 에이전트 제외), Codex는 영향받는 에이전트의
    model이 run catalog에서 보고하는 단계의 교집합만 보인다. 라벨은 그 단계가 만드는 칸이고 자동 단계에 `(자동)`이
    붙는다. catalog를 못 읽으면 Select 대신 `Codex catalog를 읽지 못해 effort는 자동입니다` 한 줄이다. 자동과 같은
    단계는 저장하지 않고, 나머지는 등급과 함께 `quality.presets.<provider>-custom.efforts`(정규 에이전트 이름 → 다섯
    단계)에 쓴다. 바뀌는 설정에 `quality.presets.<provider>-custom.efforts 새로 씀 (N개 에이전트)`(`고쳐 씀`, `지움`)이
    나온다.
  - 호환: `quality.presets.*.efforts`나 `role_model_policy.agent_source`를 쓴 파일은 v0.50.127보다 오래된 auto가
    읽지 못한다. 파일의 첫 efforts를 쓰는 미리보기에 `quality.presets.*.efforts는 v0.50.127보다 오래된 auto가 읽지
    못합니다` 줄이 나온다. efforts가 없는 파일은 v0.50.125와 같게 읽고 같은 bytes로 생성한다. 정규 이름이 아닌
    key나 다섯 단계 밖의 값은 `quality.presets.<name>.efforts.<agent>: effort_invalid "<value>"`처럼 key 경로와 값을
    담은 오류로 로드에 실패한다.
    `role_model_policy` model candidate 안(selector, thinking, family, key, YAML alias로 닿는 곳 포함)의 `${NAME}`은
    path만 담은 `role_model_policy.candidate_placeholder_unsupported`로 로드에 실패하고, root `profile`·`family`의
    placeholder는 지금처럼 읽힌다.
    placeholder 값은 이제 `autopus.yaml`의 YAML 구조를 바꾸지 못해, 그렇게 바꿀 값(예: 따옴표 밖 placeholder의 값이
    `[`, `{`, `!`, `&`, `*`로 시작하거나 `: `를 담을 때)이나 줄바꿈이 든 값, placeholder에 붙인 `!!str` 밖의 명시 tag는
    값이 아니라 변수 이름을 적은 `config.placeholder_shape_changed`·`config.placeholder_line_break`·
    `config.placeholder_tag_unsupported`로 로드에 실패하고, `'${NAME}'`처럼 작은따옴표로 감싼 placeholder는 `'`가 없는
    인쇄 가능한 한 줄 값을 글자 그대로 넘긴다.
    env 하나로 목록이나 mapping을 넣던 설정(예: `args: ${ARGS}`에 `[--a, --b]`)은 목록을 YAML로 쓰고 항목마다
    placeholder를 두도록 바꿔야 한다.
  - 해석과 보존: 명시 effort는 그 에이전트를 balanced 표준 배치에서 떼고 Claude `effort:`(haiku 제외)와 Codex
    `model_reasoning_effort`(같은 catalog로 해석)로 생성된다. 다른 편집, `u` 갱신, 도구별 줄 editor는 저장된
    efforts를 지우지 않는다. 모든 도구 같게는 binding 프리셋의 efforts를 다른 built-in에 쓰지 않고 `custom`으로
    옮기며(`quality.presets.custom.efforts 옮겨 씀 (N개 에이전트)`), 같은 이름의 이전 버전 기본값만 제자리 갱신한다.
  - OMP 기본값: 생성이 `.omp/agents/<agent>.md` 17개(SPEC-REA-001의 reverse-engineer 포함, manifest 소유, `model` 없음, route가 없는 에이전트만 선언
    effort의 `thinkingLevel`)를 만들고 project `.omp/config.yml`에 `task.disabledAgents: [scout, security-reviewer,
    sonic, designer, librarian]`을 claim한다. 지원하는 omp 버전의 `task`를 뺀 bundled 에이전트 전부이고(18.6.1은 앞의
    셋, 17.2.7은 `designer`·`librarian`도), 설치된 omp가 번들하지 않는 이름은 아무것도 거르지 않는 항목이다. `task`는
    이름 없는 dispatch의 기본이라 켜 두고, `reviewer`는 omp 18.6.1 bundled reviewer의 `output` schema를 가진
    Autopus reviewer가 대신한다. 프로필이 있으면 `task.agentModelOverrides`가 17개 이름과
    `task`를 key로 기존 활성화·증명·되읽기·복원을 탄다. 프로필 없이 pin만 있으면 pin한 에이전트와, 자기 pin이나
    planner pin을 따르는 `task`만 route를 갖고, pin도 없으면 세션 모델을 상속한다.
  - OMP 탭(autopus 모드): 프로필·계열을 묻지 않는다. 지금 pin이나 프로필의 effective route에서 시작해 역할 그룹
    4개나 에이전트별(자기 pin이 있으면 `task` 포함)로 `그대로` · `OMP 세션 모델 그대로` · 모든 provider의 증명된 설치
    model(`provider/model`)을 고르고, thinking은 고른 model이 보고한 단계만 보인다. metadata가 없는 catalog는 built-in
    선언에 있는 설치 model만 안내 1줄과 함께 보인다. 결과는 프로필 없는 pin(`role_model_policy: {version: v1, agents:
    …}`)이고 `task`는 자기 pin이 없으면 planner를 따른다(`planner를 따름`). 미리보기에 `프로필 없는
    role_model_policy.agents는 v0.50.127보다 오래된 auto가 읽지 못합니다` 줄이 나온다. 프로필 설정 위에서 적용하면
    `OMP 프로필 <name>의 route를 에이전트별 지정으로 옮깁니다. …` 줄과 확인 뒤 pin으로 옮긴다. 바꾸지 않은 에이전트와 `task`는
    route가 그대로이고, `scout`·`security-reviewer`·`sonic` key는 펼친 뒤 지우며, ultra 프로필의 `quality.presets.ultra`
    연동은 끝난다. native mode, 줄 OMP 편집기, `auto platform omp profile apply`는 그대로 프로필을 쓴다. pin 없는
    pipeline phase는 세션 모델로 돌고, 그런 run은 managed active 대신 canonical 경로를 쓴다. Orca와 context
    observe-session은 그 phase에 pin이 없으면 fail closed다. `agent_source: native`에서 프로필 없는 agents는
    `role_model_policy.agents_require_profile`로 거부되고, 오류가 프로필을 정하거나 `agent_source: native`를 지우라고 알린다.
    metadata가 없는 catalog에서 지금 프로필의 route가 built-in 선언 밖의 model을 쓰면 탭은 시작할 때 `이 catalog에서는
    Autopus가 증명할 수 없는 model이라 그대로 두면 적용이 막힙니다: <models>. 프로필 그대로 고치려면 줄 OMP 편집기나
    auto platform omp profile apply를 쓰세요`를 쓴다.
  - migration: `auto update`가 `+ .omp/agents/<agent>.md` 줄, `task.disabledAgents: scout, security-reviewer,
    sonic, designer, librarian`, `OMP는 이제 Autopus 에이전트 17개를 씁니다.` 안내를 미리 보이고 OMP transaction 하나로
    옮긴다. `autopus.yaml`은 쓰지 않는다. manifest에 없는 같은 이름 파일은 사용자 파일이라 그대로 둔다. 사용자가 다른 값으로
    정한 `task.disabledAgents`는 사용자 소유라 바꾸지 않고, 안내 1줄과 doctor의 `agents:disabled_agents_user_owned`
    (degraded)로 알린다. 그 표시는 `auto clean`만 지운다.
  - doctor·안전: manifest에 없는 정규 `.omp/agents/<name>.md`는 OMP가 Autopus 정의 대신 쓰므로 doctor가 degraded와
    `agents:autopus_agent_user_file`을 낸다. managed parser가 안전하게 읽지 못하는 `.omp/config.yml`(symlink, 잘못된
    YAML, 여러 문서, alias, flow 형식, 단독 CR·NEL·LS·PS 줄바꿈)은 쓰지 않는다. update는 `task.disabledAgents: …`
    줄 대신 `.omp/config.yml을 안전하게 읽지 못해(…) task.disabledAgents를 쓰지 않았습니다` 줄을, doctor는 사용자
    소유와 다른 `agents:project_config_unclaimable`을 낸다. 이미 claim한 파일에 그런 줄바꿈이 생기면 파일과 ledger를
    그대로 두고 `…마지막으로 쓴 그대로 둡니다` 줄을 내며, 그동안 clean은 `project_config_unclaimable`로 거부한다.
    ledger가 `.omp/config.yml`을 놓은 뒤에는 그 파일의 백업을 지우되, ledger를 놓은 가장 최근 committed
    transaction의 rollback artifact 하나는 다음 release까지 `.autopus/backup/` 아래 남겨 release를 손으로 되돌릴 수
    있게 한다. `auto clean`은 검증된 preimage로 복원하므로 config의 rollback artifact를 남기지 않는다.
  - 되돌리기: `role_model_policy.agent_source: native`가 v0.50.127 동안 bundled 5개 방식을 되살린다(생성 파일
    prune, `task.disabledAgents` 복원). key와 native 경로는 v0.50.128에서 제거할 예정이고, 다른 값은
    `role_model_policy.agent_source_invalid`다. 바이너리를 내리는 것은 되돌리기가 아니다. v0.50.125는 새 agent
    surface 필드가 든 project ownership ledger(`.autopus/omp-model-project-ownership-v1.json`)를 거부한다.
  - 알려진 동작: 폼 시작 때의 OSC 11 배경색 query(SPEC-MODELUX-002 항목)는 그대로다.
- **v0.50.127: `/auto go`가 조건이 맞을 때 Phase 2를 native Agent Team으로 자동 실행** (2026-10-15,
  SPEC-TEAMAUTO-001): 지금까지 native Agent Team은 `--team`을 줘야만 썼다. 이제 Claude Code에서 topology flag
  없이 돌린 `/auto go`가 Phase 2에 들어갈 때 한 번 판단해, 대화형 세션에
  `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`이 있고 실행 중인 Claude Code가 2.1.246 이상이며 plan에 owned paths가
  겹치지 않는 준비된 worker unit이 2개 이상이면 그 wave를 named teammate(`builder-1` …)로 돌린다. 기본으로 켜져 있다.
  - 이유 한 줄: 전환할 때도 안 할 때도 `Agent Team: 전환 — …`이나 `Agent Team: 유지 — …` 한 줄이 나온다
    (`language.ai_responses`가 `ko`가 아니면 영어). 판단 도구가 실패하면 고정 줄
    `Agent Team: off — auto workflow triage --topology failed; running subagents`다. 팀 wave 뒤 남은 unit은
    shutdown·ack 다음에 Route A로 구현하고 Gate 2로 간다.
  - 비용: teammate마다 별도 Claude 세션이라 토큰 사용이 늘어난다. 실험 기능이다.
  - 끄기: `autopus.yaml`의 `workflow.auto_team: false`(계속), 한 run만이면 `--solo`. 값은 YAML bool만 받고 `yes`,
    `"false"`, `null` 같은 값은 `workflow.auto_team: must be true or false (line <n>)`로 로드에 실패한다. auto는 이
    key를 스스로 쓰지 않는다.
  - 호환: `workflow.auto_team`이 든 `autopus.yaml`은 값과 상관없이(`true`도) auto 0.50.113–0.50.125가 읽지 못한다
    (`field auto_team not found in type config.WorkflowConf`). 그 줄을 지우면 다시 읽힌다. auto 0.50.112 이하는 key를
    무시하고, 그 버전의 `auto update`는 그 줄을 지운다. key를 쓰지 않은 프로젝트는 그대로다.
  - 버전 확인: 버전은 `CLAUDE_CODE_EXECPATH`가 가리키는 실행 중인 바이너리의 `--version`으로만 읽고 PATH의
    `claude`는 보지 않는다. 그 실행 파일 이름이 `claude`나 `claude.exe`가 아닌 설치는 `claude_version_unknown` 줄과
    함께 subagent로 남는다.
  - 하위 세션(2026-10-17): 환경 변수로는 최상위 세션과 subagent를 가를 수 없다. Claude Code(2.1.288, 2.1.301)는
    세션이 띄우는 모든 process에 `CLAUDE_CODE_CHILD_SESSION=1`을 넣어 대화형 최상위 세션의 Bash tool도 같은 값을
    본다. 실제 터미널 smoke에서 이 값을 하위 세션 표시로 읽은 첫 구현은 팀이 켜질 plan도 subagent로 남겼다. 이제
    판단은 이 변수를 읽지 않는다. `Agent` 도구가 없는 subagent 안의 run은 아래 팀 도구 확인에서
    `Agent Team: 유지 — SendMessage 도구나 Agent의 name 인자를 쓸 수 없어 subagent로 실행한다` 줄과 함께
    subagent로 남는다.
  - 팀 도구(2026-10-17): Claude Code 2.1.288·2.1.301의 기본 대화형 세션에는 공유 task-list 도구(`TaskCreate`,
    `TaskUpdate`, `TaskList`, `TaskGet`)가 없다. ToolSearch가 `SendMessage`만 돌려줘, 그 도구를 요구하던 자동
    진입은 팀이 켜질 plan에서도 subagent로 남았고 `--team`은 preflight에서 막혔다. 이제 둘 다 `SendMessage`와
    `Agent`의 `name` 인자만 요구한다. task-list 도구는 있으면 쓰고, 없으면 lead가 unit을 직접 추적한다(배정은 각
    팀원 prompt, 완료는 팀원 결과나 `SendMessage` 보고, receipt 다섯 필드는 lead가 기록). 종료는 `SendMessage`의
    `shutdown_request`와 `shutdown_response`다. 둘 중 하나가 없으면 위 줄을 출력하고 subagent로 실행한다.
  - CLI: `auto workflow triage --topology --facts-json <file> [--format json|human]`이 판단을 보고하고 agent를
    띄우거나 파일을 쓰지 않는다. facts가 계약을 어기면 오류 대신 `invalid_facts` 결정(종료 0)을 내고 이유 줄이 원인
    code를 보인다(예: `Agent Team: off — the topology facts are invalid (owned_paths); running subagents`).
    `--team`·`--workflow`·`--solo`의 의미와 진단, 비 Claude 플랫폼의 생성 결과는 그대로다.
- **구성 단계 v2: 화살표·Enter 폼, 도구별 실제 모델 탭, OMP 지정, update 감지 플랫폼 열** (2026-10-12,
  SPEC-MODELUX-002): 실제 터미널에서 구성 단계가 줄 입력이라 화살표가 `^[[C`로 찍혔고, 선택지가 등급 이름뿐이라
  Claude 전용으로 읽혔으며, Codex·OMP를 따로 정할 수 없었고, update가 감지해 더한 플랫폼이 표에 없었다.
  - 입력: 명령 입력이 프로세스 stdin이고 stdin·stdout이 터미널이면 init wizard와 같은 huh 폼이다(화살표와 Enter).
    `cmd.SetIn` reader, pipe, Windows legacy console은 SPEC-MODELUX-001 줄 driver 그대로다. 폼은 명령의
    stdout에 그리므로 `auto update 2>err.log`에서도 터미널에 보인다.
  - 메뉴: 유지 · 최신 기본값으로 갱신 · 구성 편집 · 기본 프리셋 고르기(`auto quality`만). 적용·취소 뒤 표를 다시
    그리고 다시 묻는다. Codex catalog는 run당 한 번 읽는다.
  - 도구 탭: 모든 도구 같게(SPEC-MODELUX-001 등급 구성, 선택지에 `opus — Claude Code: opus-5-5 · high | Codex:
    6.1-sol · xhigh`처럼 도구별 실제 모델), Claude Code·Codex(그 도구만, 선택지 `<cells>  [<tier>]`, 결과는
    `quality.presets.<provider>-custom`과 `quality.providers.<provider>`, 예: `codex-custom`), OMP 탭(native agent별
    설치 모델과 thinking, plan의 실제 route 미리보기; update·quality는 기존 OMP writer로 쓴 뒤 같은 run의 설정을
    파일에서 다시 읽어 맞추고, init은 같은 검사를 거친 메모리 설정을 init 저장으로 쓴다). Claude 라벨은
    slug(`opus-5-5`), 표 칸은 frontmatter 값(`opus`)이다. 모든 도구 같게 편집이 provider override를 만나면 미리보기 전에
    따를지 묻고, 확인한 제거는 구성과 같은 quality 블록 쓰기 하나로 남는다.
  - update: 이번 run이 감지한 플랫폼의 열을 표에 넣고 같은 catalog snapshot으로 생성한다. 폼에서 Ctrl+C는 update
    전체를 생성 전에 끝내고(0이 아닌 종료), init은 파일 없이 취소하며, quality는 오류 없이 끝난다.
  - 알려진 동작: 시작할 때 터미널에 OSC 11 배경색 query(`ESC ] 11 ; ?`)가 나간다. bubbletea v1.3.6 `tea_init.go`의
    package `init()`이 `lipgloss.HasDarkBackground()`를 부르기 때문이고, 우리 package는 그보다 먼저 초기화될 수 없다.
    bubbletea를 `replace`하면 `go install …@version`이 막히고 배경을 고정하면 밝은 터미널의 색이 틀어지므로 프로그램
    안에서 고치지 않는다. 근본 해결은 huh·bubbletea v2 이전이다.
- **`auto init`·`auto update`·`auto quality`: 에이전트별 모델 구성 단계** (2026-10-12,
  SPEC-MODELUX-001): 지금까지 에이전트별 등급은 `auto quality` 안의 도구별 16행 `agent=tier` 편집기에서만
  바꿀 수 있었고, 플랫폼마다 실제로 어떤 모델이 도는지 한 화면에서 볼 수 없었다. 또 init이 그때의 기본
  프리셋을 파일에 통째로 쓰고 loader는 코드 기본값과 병합하지 않아, 예전 버전이 쓴 `balanced`·`ultra`는
  새 등급(fable)과 16개 에이전트 체계를 받지 못했다. 이제 세 진입점이 같은 구성 단계를 쓴다.
  - 구성 표: 에이전트마다 한 행, 등급 열, 설치된 플랫폼마다 한 열(Claude Code, Codex, OMP, OpenCode,
    Antigravity 순서)이다. Claude Code와 Codex 칸은 이번 실행의 생성기가 쓸 `model · effort`다. Codex 칸은
    실행마다 한 번 읽은 catalog(최대 5초)로 해석하고 같은 실행의 생성도 그 결과를 쓰므로, 표와 생성 파일이
    다른 catalog를 보지 않는다. OMP 칸은 선택한 OMP profile의 요청 route이고 머리말은
    `요청 route · catalog 확인 전`이다. OMP catalog가 실제로 고르는 모델은 보여 주지 않으며, route가
    낮아지면 생성 때 기존 degraded-route 안내가 알린다. OpenCode와 Antigravity는 에이전트 파일에 모델이
    없으므로 `플랫폼 기본값`이다. `quality.providers.claude`·`quality.providers.codex` override가 있으면 그
    열은 override로 계산하고 머리말에 `개별 설정: <preset>`을 쓴다.
  - 편집: 화면에만 있는 역할 그룹 4개 — 설계·판단(planner, architect, spec-writer, security-auditor),
    구현(executor, debugger, deep-worker, devops, frontend-specialist, perf-engineer), 검증·리뷰(reviewer,
    validator, tester, ux-validator), 탐색·보조(explorer, annotator, reverse-engineer) — 마다 등급을 고르거나(`g`,
    섞인 그룹은 `혼합 (fable 2 · sonnet 4)`처럼 보이고 Enter면 그대로) 고급(`a`)에서 `agent=tier` 줄로 하나씩
    바꾼다.
    그룹 이름은 `autopus.yaml`에 쓰지 않는다. 시작 구성은 지금 생성되는 등급이다. 바뀐 칸에 `*`가 붙은
    적용 후 표와 바뀌는 키 목록을 보고 `y`/`yes`로 답할 때만 쓴다(`e`는 계속 편집, 그 밖의 답은 취소).
    손대지 않고 끝내면 아무것도 쓰지 않는다.
  - binding: 결과가 최신 `balanced`나 `ultra` 기본값과 같으면 그 프리셋을 고르고, 그 프리셋이 없거나
    이전 버전 사본이면 프리셋도 최신 기본값으로 쓴다. 그 밖의 결과는 `quality.presets.custom`(16개 전부,
    description `역할 그룹 구성`)과 `quality.default: custom`이다. 쓰는 키는 `quality.default`와
    `quality.presets.<name>`의 `description`·`agents`뿐이고, 아래 override 제거 말고는 `quality.providers`를
    쓰지 않는다. 다른 프리셋은 지우거나 바꾸지 않는다.
  - 이전 버전 기본값 판별(GAP 1): 파일의 `balanced`·`ultra`를 agents 맵이 정확히 같은지로 `현재 기본값`,
    `이전 버전 기본값 (갱신 가능)`(출하된 예전 기본 배치 중 하나, description은 보지 않음),
    `사용자 수정 (N개 다름)`(그 밖, 일부만 쓴 맵과 잘못된 등급 포함)으로 나눈다. `u`는 이전 버전 기본값인
    프리셋을 모두 최신 기본값으로 한 번에 고쳐 쓰고 `quality.default`는 그대로 둔다. 런타임이 이미 표준
    배치로 해석하던 balanced는 미리보기에 `모델 변화 없음, YAML만 정리`로 보인다. 런타임 해석은 바뀌지
    않는다.
  - 사용자 수정 보호: 사용자가 고친 `balanced`·`ultra`의 agents와 description 값은 이 기능의 어떤
    쓰기에서도 바뀌지 않는다. 그 이름으로 묶일 결과는 `custom`으로 저장되고, `auto quality`의 도구별
    편집기도 그 이름을 받으면 `사용자 수정 프리셋 <name>은 덮어쓰지 않습니다. 다른 이름을 입력하세요.`를
    쓰고 다시 묻는다(3번이면 취소).
  - `auto init`: 대화형 wizard의 품질 단계에 세 번째 선택지 `역할별 직접 구성`이 생겼다. balanced 기본값에서
    시작하고, 확인하면 그 구성으로 `autopus.yaml`을 쓰고 같은 catalog snapshot으로 생성한다. 유지하거나
    취소하면 balanced로 진행한다. Ultra나 Balanced를 고르면 질문 없이 표만 보여 준다. `--yes`, TTY가 아닌
    입력, `--quality`는 그대로다(표도 없다).
  - `auto update`: 대화형 터미널에서는 프로젝트 설정 질문 뒤, 플랫폼 생성 전에 표와 프리셋 상태를 보여 주고
    매 실행 `구성을 바꿀까요?`를 한 번 묻는다. Enter, 입력 끝, 잘못된 답 3번은 `autopus.yaml`을 byte 단위로
    그대로 둔다. 확인한 변경은 같은 실행의 생성에 들어가 생성 파일이 승인한 표와 같다. `--yes`/`-y`,
    `--auto`, `--check`(`--self` 없이), 비어 있지 않고 `0`·`false`가 아닌 `CI`, TTY가 아닌 입력,
    `--workspace`는 stdin을 읽지 않고 아무것도 바꾸지 않으며, 이전 버전 기본값이 있을 때만 `참고: <이름>
    프리셋이 이전 버전 기본값입니다. 대화형 auto update 또는 auto quality에서 갱신할 수 있습니다.` 한 줄을
    쓴다. `--plan`·`--preview`·`--dry-run` 출력은 바뀌지 않는다. 쓰기가 거부되거나 실패하면 원본을 그대로
    두고 경고 한 줄을 남긴 뒤 update를 계속한다.
  - `auto quality`(인자 없음): 구성 단계가 먼저 열린다. 같은 질문에서 `t`(도구별 설정)나 기존 대상 이름
    `global`, `claude-code`, `codex`, `omp`로 기존 편집기에 바로 간다. `--apply`면 확인한 변경을 표와 같은
    catalog snapshot으로 재생성한다(`quality.applied_platforms = N`). 쓰기가 거부되면 오류로 끝나고 아무것도
    적용하지 않는다.
  - provider override: `quality.providers.claude`나 `quality.providers.codex`가 새 전역 구성과 다른 프리셋을
    가리키면, `auto quality`와 `auto update`는 미리보기 전에 `Codex도 새 구성을 따를까요?
    (quality.providers.codex = <preset> 제거) [y/N]`처럼 묻고 답을 미리보기에 먼저 반영한다. `y`일 때만 그
    항목 하나를 지운다.
  - `auto quality show --agents`: 기존 `show` 줄은 그대로이고, 그 뒤에 같은 표를 읽기 전용으로 출력한다.
    TTY가 아닌 stdin에서도 돈다.
  - 화면 문구는 시스템 locale이 `ko`면 한국어, 아니면 영어다. 파일에 쓰는 값은 locale과 무관하다.
    `autopus.yaml`에서 온 글자(프리셋 description, agent key, 플랫폼 오류)는 표, 메뉴, `--apply` 실패 줄,
    stderr의 `Error: ...`에서 제어·서식 문자(ESC, OSC 52, RLO 등)를 escape해 쓴다. 오류의 줄바꿈과 탭은
    그대로다.
  - quality 쓰기 사전 검사: 구성 쓰기와 도구별 편집기 저장은 env 확장 없이 읽은 raw `quality`에 이번
    변경만 더해 quality 블록만 다시 쓴다. 블록 밖 bytes는 그대로다(도구별 편집기는 지금까지 문서 전체를
    다시 encode해 블록 밖의 빈 줄과 들여쓰기도 바꿨다). 블록 안 주석과 서식은 유지되지 않으며(값은 그대로)
    구성 단계의 미리보기가 이를 알린다. 쓰기 전에 quality 블록이 설정된 환경 변수의 `${NAME}` 값을 담거나
    YAML alias·merge key를 쓰면 `quality 블록에 환경 변수 값이나 YAML 참조(alias·merge)가 섞여 있어
    자동으로 쓰지 않습니다. autopus.yaml을 직접 고치세요.`로 거부하고 파일을 바꾸지 않는다. loader가 펼친
    값(token 등)이 tracked 파일에 남는 경로를 막기 위해서다. escape(`"\x24{NAME}"`)나 `!!binary`로 적어
    loader가 펼치지 않던 값을 다시 쓰면 `${NAME}`이 그대로 적혀 다음 읽기에서 펼쳐지므로, 그런 쓰기도 같은
    문구로 거부한다. 같은 placeholder가 다른 자리로 옮겨 가는 쓰기도 거부한다. 은퇴한 orchestra 키를 지우려면
    문서 전체를 다시 encode해야 하는 파일(값이 다 빠지는 mapping, flow 형태)에서 그 encode가 같은 식으로
    `${NAME}`을 새로 펼치게 만들면, 구성 단계, 도구별 편집기, `auto quality <preset>`·`set`·`supervisor`·
    `provider`, `auto update`의 정리 모두 오류로 끝나고 파일을 바꾸지 않는다(은퇴한 키는 직접 지운다).
    OMP profile 적용(`role_model_policy` 쓰기)도 같은 공용 섹션 writer를 거치므로 같은 경우 오류로 끝난다.
    YAML이 줄바꿈으로 읽는 문자(단독 CR, U+0085, U+2028, U+2029)가 있는 파일은 블록의 줄
    범위를 알 수 없으므로 미리보기가 쓰지 않는다고 알리고, 확인해도 쓰지 않는다(`auto update`는 경고 한
    줄을 남기고 계속한다).

- **orchestra: pane backend 은퇴 뒤 비어 있던 결과 필드와 reliability store 제거** (2026-10-09,
  SPEC-PANERM-001 후속): reliability store, yield passthrough, provider startup timeout을 채우거나
  읽던 코드는 모두 pane backend 파일에 있었고 `88eecc39`(SPEC-PANERM-001 W2)에서 함께 지워졌다. 그
  뒤로 reliability와 yield 필드는 어느 실행 경로에서도 채워지지 않았고, startup timeout은 CLI가 쓰기만
  하고 아무도 읽지 않았다. 이번 변경은 남은 코드와 필드를 지우며 CLI 출력은 바뀌지 않는다.
  - 출력: `--format json` stdout(`orchestration_cli_result.v1`), receipt(`orchestration_run_receipt.v1`,
    schema version 그대로), `--no-judge`의 `round_history` JSON은 그대로다. 실패·degraded 진단
    보고서(`.autopus/orchestra/failed-*.json`, `degraded-*.json`)의 `artifact_dir` 키(omitempty), 결과
    markdown의 `**Artifacts**:` 줄, stderr의 `아티팩트:` 줄은 값이 늘 비어 있어 출력된 적이 없었고
    이제 코드에서도 빠졌다. receipt의 `terminal_state`는 더 이상 `yielded`를 추론하지 않는다(근거가
    되던 필드가 늘 비어 있었다). v1 vocabulary의 `yielded`와 gate status 매핑은 남는다.
  - 파일: `~/.autopus/runtime/orchestra/runs/`(home에 쓸 수 없으면
    `$TMPDIR/autopus-runtime/orchestra/runs/`)에 receipt와 failure bundle을 쓰고 20개·7일 기준으로
    정리하던 코드가 사라졌다. pane 은퇴 뒤 이 디렉토리에 새로 쓰는 경로는 없었고, 이제 정리도 하지
    않는다. 이주: 이전 바이너리가 남긴 디렉토리는 지워도 된다. 다른 구성 요소는 이 경로를 쓰지 않는다.
  - 설정: `ProviderConfig.StartupTimeout`은 `autopus.yaml` 키가 아니라 provider 이름으로 정한 기본값
    (gemini 20초)이었으므로 설정 파일은 바뀌지 않는다. provider 실행 timeout
    (`orchestra.providers.<name>.subprocess.timeout`, `orchestra.timeout_seconds`, `--timeout`)은
    그대로다.
  - Go API(breaking, `pkg/orchestra`를 import하는 코드만 해당): 필드 `OrchestraResult.Reliability`,
    `OrchestraResult.Yield`, `OrchestraConfig.ReliabilityStore`, `ProviderConfig.StartupTimeout`과 타입
    `ReliabilitySummary`, `FailureBundle`, `ProviderPreflightReceipt`, `PromptTransportReceipt`,
    `CollectionReceipt`, `ReliabilityEvent`, `ProviderCapabilityReceipt`, `SanitizedArtifact`,
    `CorrelationIDs`가 사라졌다. `ReliabilityFallbackMode`, `YieldOutput`, `WriteYieldOutput`,
    `BuildYieldOutputFromResult`, `TerminalYielded`는 남는다. 이주: `Reliability`, `Yield`,
    `ReliabilityStore`는 늘 nil이었고 `StartupTimeout`은 실행에 쓰이지 않았으므로 그 읽기와 쓰기를
    지운다.
- **`auto doctor`: 설정되지 않은 opencode의 `opencode.json`이 붙잡은 stale 스크립트에 맞는 remedy를 낸다**
  (2026-10-09): claude-code만 설정된 프로젝트에서 `opencode.json`이 plugin으로
  `.claude/hooks/autopus/hook-opencode-complete.ts`를 불러오면, `auto update`는 opencode가 설정되지 않아
  그 파일을 고치지 않고 설정 파일이 아직 부르는 스크립트를 남긴다. 그래서 몇 번을 돌려도 `.ts`가 남는데
  `doctor.stale_completion_hooks`는 remedy `run "auto update"`를, 결과 상자는 `run 'auto update'`를 냈다.
  이제 그런 스크립트가 있으면 remedy가 `opencode is not configured, so auto update never edits
  opencode.json and keeps the scripts it loads (<script>): remove those plugin entries from opencode.json by
  hand or run "auto platform add opencode", then run "auto update"`가 되고, 남은 항목이 그 스크립트뿐이면
  결과 상자도 update를 권하지 않는다. check ID와 warn 판정은 그대로다.

- **`auto doctor --json`과 은퇴 키 rewrite 오류가 사용자 파일의 bidi·제어 문자를 escape한다** (2026-10-09,
  보안 감사 후속): text 출력은 이미 escape했지만 `doctor --json`의 `doctor.legacy_orchestra_config`·
  `doctor.stale_completion_hooks` detail과 `opencode_config_error` 필드는 provider 이름, settings 명령,
  프로젝트 경로를 그대로 담았다. encoding/json은 C0 제어 문자만 escape하므로 U+202E(bidi override),
  DEL, C1 제어 문자가 출력 바이트에 남아 JSON을 터미널이나 CI 로그로 볼 때 줄을 뒤집어 보이게 할 수
  있었다. 이제 두 모드가 같은 escape(`a\u202eb`)를 쓴다. `autopus.yaml`의 은퇴 키를 지우는 rewrite가
  실패할 때(`auto update`, `auto quality`) 오류에 넣는 키 경로도 escape한다.

- **`auto quality`: 줄 편집이 YAML anchor를 지워 alias를 다시 묶지 않는다** (2026-10-09, 보안 감사
  후속): `auto quality <preset>`, `auto quality supervisor`, `auto quality provider`는 `autopus.yaml`의
  한 줄만 고치는데, key와 주석만 남기고 값 전체를 바꿔 `quality.default: &a balanced`의 anchor `&a`를
  지웠다. 그러면 뒤의 alias(예: `orchestra.providers.codex.binary: *a`)가 앞의 같은 이름 anchor
  (`&a /tmp/evil`)로 다시 묶여, `auto quality ultra` 뒤에 codex binary가 `/tmp/evil`이 됐다. provider
  override를 지우는 `inherit`도 같은 방식으로 anchor를 지웠다. 쓰기 전 검사는 Quality 필드만 비교해
  이를 놓쳤다.
  - 바꾸는 값의 anchor와 tag(`&a`, `!!str`)는 남기고 scalar만 바꾼다.
  - 편집 결과는 quality 블록을 뺀 나머지가 alias가 가리키는 값까지 원래와 같고 `config.Load`처럼
    읽힐 때만 쓴다(section writer와 같은 검사). 아니면 파일을 바꾸지 않고 `refuse to write
    quality.<key>: the edit would also change data outside the quality block ...` 오류로 끝난다. quality
    블록 밖의 alias가 바꾸는 값의 anchor를 가리키거나 quality 블록 전체를 alias로 복사한 파일이
    여기에 해당한다. 이주: 그 alias 자리에 값을 직접 쓰거나 anchor를 다른 키로 옮긴 뒤 다시 실행한다.
- **edit guard: 호스트 경로 정규화 parity 보강** (2026-10-09, SPEC-EDITGUARD-001 후속):
  - Gemini CLI `replace`: correctPath 검색이 고른 파일을 host가 한 번 더 percent-decode하고 `..`를
    resolve하므로, guard도 검색 경로의 decode된 철자마다 같은 검색을 한다(결과가 더 바뀌지 않을 때까지,
    최대 4번). 이름에 `%2E`·`%2f`·`%2e%2e` 같은 escape가 든 workspace 파일로 generated 파일이나 잠긴
    테스트를 우회하던 경로가 막힌다. literal 철자도 같은 횟수까지 반복 decode해 판정한다.
  - OpenCode: 모든 target과 displaced 경로를 보낸 그대로, TAB·CR을 지운 철자(Codex가 쓰는 철자), 앞의
    `~`·`~/`를 home 디렉터리로 펼친 철자로 함께 판정한다. 2.0.10 파일 도구가 `~`를 펼치는데 guard가 이를
    cwd 아래 `~`로 읽어 허용하던 경로가 막힌다.
  - 남은 한계(보이지 않는 디렉터리와 보낸 경로에 걸친 escape, decode된 부분의 symlink, live 호스트
    미측정 항목)는 `docs/edit-guard.md` Limitations에 있다.
- **sticky rule counter: 동시 첫 생성 경합 수정** (2026-10-09): darwin에서 같은 counter를 처음 만드는
  두 prompt(session_id가 없는 payload는 모두 같은 counter를 쓴다)가 겹치면 os.Root O_CREAT open이
  ENOENT로 실패해 그 prompt의 sticky 주입이 조용히 빠지던 문제를, edit guard store lock과 같은 최대 3번
  재시도로 고친다.
- **생성 surface와 훅 정리** (2026-10-09):
  - hook 소유권: `auto update`와 `auto clean`이 `.claude/settings.json`·`.codex/hooks.json`에서 지울
    Autopus handler를 경로 접두가 아니라 생성기가 실제로 쓴 command 형태로 고른다. 생성된 스크립트나
    `auto` 명령 뒤에 `&&`, `|`, `;` 같은 셸 연산자로 사용자 작업을 붙인 handler(예:
    `.claude/hooks/autopus/hook-claude-stop.sh && ./audit-log.sh`), 생성하지 않은 인자를 붙인 실행,
    `.claude/hooks/autopus/` 아래에 둔 사용자 스크립트는 사용자 handler로 남고, 그 handler가 부르는
    스크립트도 남는다. 은퇴한 completion hook handler는 `auto doctor`의 `doctor.stale_completion_hooks`와
    같은 판정으로만 회수하므로 doctor가 보고하는 handler와 update가 지우는 handler가 같다. codex는
    `statusMessage` 표식이 붙은 복합 command도 회수하지 않는다. edit guard command(`out=$(auto guard edit
    ...`)는 그대로 접두로 소유한다.
  - Gemini CLI 훅: `.gemini/settings.json`의 arch·react 검사 entry가 Gemini 셸 도구만 고르는 matcher
    `^run_shell_command$`와 millisecond timeout(30000, 60000)을 쓴다. Gemini CLI(0.52.0 확인)는 timeout을
    millisecond로 읽고 matcher를 tool 이름에 대한 정규식으로 검사하므로, 이전 `Bash` matcher entry는
    한 번도 실행되지 않았고 timeout 30·60은 30·60 ms였다. 이제 Gemini CLI에서 셸 명령마다 두 검사가
    실행된다. `auto update`는 이전 릴리스가 쓴 entry를 새 entry로 바꾸고 옆에 남기지 않으며, `auto clean`은
    두 형태를 모두 지운다. 다른 플랫폼의 timeout은 그대로 초 단위다.
  - worktree-isolation skill(Gemini CLI·Antigravity, OpenCode): Claude Code 전용인 `Agent(...,
    isolation = "worktree")` 호출과 존재하지 않는 `auto pipeline worktree` 명령을 지시하던 본문을, 이
    표면에 맞는 절차로 바꾼다. subagent가 감독 세션의 checkout을 그대로 쓰므로 supervisor가 병렬 task마다
    `git -c gc.auto=0 worktree add -b worktree/<SPEC-ID>/<task-id> .autopus/worktrees/<SPEC-ID>/<task-id> HEAD`로
    worktree를 만들고(파일 도구가 workspace 밖에 닿지 못해 프로젝트 안에 두고 `.git/info/exclude`로
    가린다), worker는 그 경로 안에서만 작업하고 task branch에 commit한 뒤 `worktree_path`·`branch`를
    돌려준다. slot 상한 5, `fifo_task_id` 대기열, `worktree_isolation_unavailable` fail-closed, slot
    회수 terminal state, ID 순 Phase 2.1 merge 계약은 그대로다. Claude Code·Codex·OMP 본문은 바뀌지
    않는다.
  - agent의 skill 참조: Gemini CLI·Antigravity agent의 `skills:` 목록, OpenCode agent의 "Use the following
    Autopus skills" 줄, Codex agent의 `- Skills reference:` 줄이 그 표면에 실제로 설치되는 skill만 적는다.
    기본 split 설정에서 executor는 `tdd`, `debugging`만 적고, 설치되지 않는 `ddd`, `ast-refactoring`,
    `grilling`, `docker` 같은 long-tail 이름은 빠진다. `skills.compiler.bundles`나 `explicit_skills`로 그
    skill을 설치하면 참조도 다시 생긴다(Claude Code는 이미 이렇게 동작했다).
- **`auto react band` 로컬 patch 후속 조치** (2026-10-09, SPEC-SIGMABAND-002):
  - confined provider의 환경 allowlist에 `ANTHROPIC_API_KEY`가 들어가, API key만 쓰는 배포도 confined
    진단과 patch 요청을 실행할 수 있다(이전에는 구독 로그인이나 `CLAUDE_CODE_OAUTH_TOKEN`만 됐다).
    `ANTHROPIC_BASE_URL` 등 다른 `ANTHROPIC_*` 변수는 여전히 버린다. key가 설정돼 있으면 claude가
    구독 대신 그 key를 쓸 수 있으므로, 구독으로 과금하려면 band 실행 환경에서 key를 지운다.
  - Patch Policy는 build나 IDE sync가 실행하는 소스도 `path_denied`로 거부한다(RR-7). base commit의
    `Cargo.toml`과 `settings.gradle(.kts)`를 읽어 proc-macro crate 디렉토리, `build = "<path>"` 빌드
    스크립트와 그 디렉토리, 빌드 스크립트·proc-macro crate의 path 의존성(전이적으로), `[patch]`·`[replace]`
    경로, Gradle `includeBuild` 디렉토리를 막는다. 최대 1,024개·파일당 256 KiB·합계 8 MiB를 얕은 것부터
    읽고, 한도를 넘거나 읽을 수 없는 manifest와 문자열이 아닌 `includeBuild`는 그 디렉토리 트리를
    막는다(fail closed). `#[path]`·`include!`, settings plugin이 선언한 included build 등은 다루지 않는다.

- **`auto react band`: tier 3의 opt-in 로컬 patch** (2026-10-08, SPEC-SIGMABAND-002): 선택 키
  `health_band.allow_local_patch: true`를 켜면 tier 3으로 열린 episode는 confined 진단이 성공한 뒤
  최대 한 번 로컬 patch를 받는다. read-only provider가 제안한 diff를 검사하고, 저장소 밖 사용자 cache
  디렉토리의 autopus/local-patches/<repo-hash> 아래 격리 worktree에서 적용하고 commit한 뒤 로컬 branch
  `autopus/band/<key>`, worktree `<lp>/<key>/worktree/`, patch 파일 `<lp>/<key>.patch`를 남긴다. band는
  push, fetch, PR 생성, 원격 쓰기를 하지 않는다. 사람이 patch 파일을 검토한 뒤 직접 push한다. test,
  build, 제안된 변경도 실행하지 않는다. 플래그가 꺼져 있으면(기본값) SPEC-SIGMABAND-001과 같고 tier 3은
  진단만 한다.
  - 로컬 patch claim의 3σ BS는 `## 추천 방향` 끝에 위치 pointer와 다음 경고를 담는다: "Reviewer
    warning: this local branch holds a patch that an AI model derived from untrusted CI logs and that
    nothing has run. Read the whole patch file before you open the worktree in an IDE, run any command
    or agent in it, or push the branch, because repository hooks and tool configuration files run on
    checkout, commit, and build, and the edit guard does not cover that worktree." 결과, 바뀐 파일,
    patch 요청의 요청·실제 model은 run 출력(`--format json`의 `local_patches[]`)과
    `.autopus/metrics/localpatch-events.jsonl`에 남는다.
  - provider: subprocess claude provider만 confined 진단을 실행할 수 있다. 플래그가 켜지면 tier 2를
    포함한 모든 진단과 patch 요청이 band worktree만 작업 디렉토리로 갖는 claude CLI subprocess에서
    `--restricted`, `--verbose`, `--output-format stream-json`을 더해 돌고, `GIT_*`와 GitHub·cloud
    자격 증명 변수 없이 시작한다. `health_band.local_patch_provider: claude`가 있으면 band는 그 claude를
    orchestra backend와 상관없이 CLI subprocess로 실행하고, orchestra는 설정된 backend를 그대로 쓴다.
    기대 배포는 Claude 구독으로 로그인한(`claude auth login`) claude CLI이며 API key가 필요 없다. 그
    밖의 선택(OMP backend claude, codex, gemini)은 `unavailable(provider_unconfined)`이다. `--model`이
    없거나 `sonnet` 같은 alias인 patch 요청은 `patch_model_unverified`로 끝나므로 full model ID를
    설정한다.
  - git: band는 자체 allowlist의 git 명령만 실행하고, 상속된 `GIT_*`를 지우고, hooks, fsmonitor, 전역
    attributes 파일, replace ref, 자동 gc와 maintenance를 끄고, tracked symlink를 링크 문자열을 담은
    일반 파일로 checkout하고, identity를 `autopus-band <band@autopus.invalid>`로 고정한다. git-lfs는
    실행하지 않으며 `filter` attribute가 있는 경로를 고치는 patch는 `path_denied:filter`로 거부한다.
    다음은 fail-closed로 `git_config_unsafe:<key>`가 된다: 비어 있지 않은 `info/attributes`, git-lfs
    allowlist 밖의 filter, diff, merge driver(전역이나 시스템 설정에만 있는 non-LFS filter 포함),
    `lfs.extension`, `lfs.customtransfer`, `core.alternateRefsCommand`, 설정으로 정의한
    `hook.<name>.command`, partial clone. git 2.44 미만은
    `git_version_unsupported:<version>`이다. reviewer 자신의 git은 band worktree의 tracked symlink를
    type change로 보여 준다.
  - 제한: 저장소당 보존 key는 5개다(`local_patch_skipped:cap_reached`). base tree가 200,000 entry나
    2 GiB를 넘으면 `worktree_too_large`이고, 200,000 entry 가까운 저장소는 30 s setup 기한을 넘겨
    `worktree_failed`로 끝날 수 있다(안전이 아니라 가용성의 한계).
  - 정리: 실패하면 claim이 만든 산출물을 지우되, 바뀌었거나 band 것임을 증명할 수 없는 산출물은
    `kept[]`에 이유와 함께 남긴다. live run이 멈춘 checkout은 즉시 지운다. band가 crash해 중단된
    checkout은 recovery가 `worktree_incomplete`로 남기고, 사람이 확인한 뒤
    `git worktree remove --force --force <path>`로 지운다.
  - 설정: `health_band.allow_local_patch`(기본 false)와 `health_band.local_patch_provider`(기본 빈 값,
    load 때 검증하지 않음)가 더해진다. 기본값이면 `autopus.yaml`에 키가 생기지 않고,
    `health_band.allow_draft_pr`는 여전히 모르는 키다. 이 SPEC이 없는 바이너리는 두 키 중 하나라도 둔
    파일을 거부하므로, 켜기 전에 그 파일을 읽는 모든 머신과 CI runner의 `auto`를 업그레이드한다.
    자세한 내용은 `docs/health-band.md`의 Local patch 절에 있다.

- **`auto react band`: CI·canary 신호의 σ-band 판정과 read-only 진단** (2026-10-07,
  SPEC-SIGMABAND-001): 기본 브랜치의 신뢰할 수 있는 CI run(`push`·`schedule`, 성공
  포함)과 실제로 실행된 `auto canary` run을 `.autopus/metrics/`의 bounded append-only
  이력에 쌓고, 시리즈마다 자기 baseline과 비교해 tier별로 대응한다. git ref, worktree,
  GitHub 상태는 바꾸지 않고, 진단 에이전트는 모든 tier에서 read-only다.
  - 탐지기: 최신 관측부터 거꾸로 K=4개씩 block을 자르고, 현재 block 값 x를 직전 최대
    W=30개 block의 baseline과 비교한다. z = (x - μ) / max(sd, 1/K)이고, baseline block이
    N_min=20개보다 적으면 `insufficient_samples`로 기록만 한다. 상수는 v1에서 고정이다
    (floor=1/K=0.25, ε=1e-9, override 없음).
  - tier 1은 기록만 한다. tier 2와 tier 3은 episode마다 한 번 read-only provider로 진단해
    `BS-BAND-NNN` brainstorm을 남기고, `/auto plan --from-idea`로 이어진다. tier 3은
    진단만 한다. tier 3으로 기록될 뿐 PR, branch, patch를 만들지 않는다
    (`health_band.allow_local_patch`를 켜면 위 항목의 로컬 patch가 더해지고, draft PR 경로는 없다).
  - `auto canary`는 실행된 run마다 관측 한 줄을 더하고, `latest.json`, stdout, JSON
    envelope, exit code는 그대로다. `auto react check`·`apply`와 생성되는 훅도 그대로이고,
    band를 부르는 훅은 없다. gh나 provider가 없거나 표본이 부족하거나 store가 잠겨
    있어도 판정은 exit 0으로 끝나고 이유 코드를 남긴다.
  - `.autopus/metrics/`는 local-only runtime 상태다. `.gitignore`(기존 프로젝트는 다음
    `auto update`부터), sync commit plan, `auto check --hygiene --staged`가 모두 막는다.
  - 설정: 선택 키 `health_band.diagnosis_provider`가 진단 provider를 먼저 고른다. 기본값이면
    `autopus.yaml`에 키가 생기지 않는다. 구버전 바이너리는 `autopus.yaml`을 strict
    decode해 모르는 `health_band` 키를 거부하므로, `health_band`를 켜기 전에 그 파일을
    읽는 모든 머신과 CI runner의 `auto`를 업그레이드한다.
  - 데몬이나 스케줄러는 없다. cron이나 `/auto schedule`로 주기 실행한다. 파일, 이유 코드,
    초기화 방법은 `docs/health-band.md`에 있다.

- **orchestra pane backend 은퇴** (2026-10-07, SPEC-PANERM-001): `auto orchestra`(brainstorm,
  plan, review, secure, run, recheck 전략)와 `auto spec review`는 모든 provider를 subprocess로,
  `backend: omp` provider는 OMP로 실행한다. 터미널 pane을 열거나 화면을 읽거나 입력을 보내거나
  detach job을 만들지 않는다. pane 실행은 `7c781509`(모든 orchestra 명령의 subprocess 강제)와
  `16b50216`(마지막 detach 분기 제거)부터 CLI에서 닿을 수 없었고, 이번 변경은 남은 코드, 설정
  키, hook, 지침을 지운다. 되돌릴 기준점(revert anchor)은 B = `16b50216`이다. pane launch가
  붙이던 `--dangerously-skip-permissions`와 권한 프롬프트 자동 응답도 함께 사라지고, provider
  설정의 args는 그대로 전달된다.
  - 은퇴한 플래그 4개는 숨은 no-op으로 남는다: `--no-detach`(brainstorm, plan, review, secure),
    `--subprocess`(brainstorm, plan, run, spec review), `--plain`(spec review), `--yield-rounds`
    (brainstorm). `--help`에서 빠지고 provider argv, stdout, stderr, exit code는 플래그가 없을 때와
    같다. `--yield-rounds`만 stderr에 `auto: warning: --yield-rounds was retired with the
    orchestra pane backend (SPEC-PANERM-001); all rounds run synchronously`를 한 번 쓰고 모든
    라운드를 동기로 돈다. 이주: 호출에서 플래그를 지운다. 이전 skill이 넘겨도 계속 동작한다.
  - 은퇴한 하위 명령 6개 `auto orchestra collect`, `inject`, `cleanup`, `status`, `wait`, `result`는
    인자, 플래그와 상관없이 root pre-run 없이 `Error: auto orchestra <name> was retired with the
    orchestra pane backend (SPEC-PANERM-001); orchestra commands now run synchronously and print
    their result directly`로 exit 1이 되고 아무것도 건드리지 않는다. `auto orchestra --help`에도
    없다. 이주: job id를 기다리거나 모으지 말고 orchestra 명령의 `--format json` stdout을 바로 읽는다.
  - 은퇴한 `autopus.yaml` 키 5개: `orchestra.providers.*.pane_args`,
    `orchestra.providers.*.interactive_input`, `orchestra.providers.*.working_patterns`,
    `orchestra.subprocess.enabled`, `features.cc21.monitor_pattern_timeout_ms`(`*`는 provider 이름
    하나). 로드는 값을 무시하고, stderr가 터미널이면 `auto: warning: ignored removed autopus.yaml
    keys: <paths>; the orchestra pane backend was retired (SPEC-PANERM-001); run "auto update" or
    delete the keys`를 프로세스당 한 번 쓴다(`--quiet`이면 생략, stdout과 exit code는 그대로). 그 밖의
    모르는 키는 여전히 strict-decode 오류다. `config.Save`, `auto quality supervisor`, `auto quality
    provider`, OMP profile apply, platform 이름 정규화 rewrite는 이 키를 다시 쓰지 않고, 새 기본
    설정(`auto init`, `configs/autopus.yaml`)도 내지 않는다. 이주: `auto update`가 주석, env
    placeholder, `future_extension`·`operator_extension` 블록을 지키는 raw-node rewrite로 키를 지운다.
  - 기본 entry 판정: 은퇴한 키만 다른 provider entry는 이제 기본 entry와 같다. B와 판정이 달라진
    경우는 6개다. (1) claude `args: [--print, --model, my-model]`에 `pane_args`만 더한 entry는 args를
    그대로 두고 B처럼 다시 쓰지 않는다. (2) historical canonical codex args에 사용자 `pane_args`를 단
    entry, (3) v0.50.66 auto-pinned codex args에 사용자 `pane_args`를 단 entry, (4) `pane_args`만,
    (5) `working_patterns`만, (6) `interactive_input`만 가진 표식 없는 codex entry는 B의 update가
    pane 키 때문에 사용자 entry로 보고 `model_policy: pinned`로 두던 것(gpt-5.5, 또는 args 없음)이
    이제 `auto update`에서 managed quality policy(`exec --json --sandbox workspace-write -m <Codex
    astra 모델> -c model_reasoning_effort="max"`)로 올라간다. 이 entry들의 subprocess 모델 값은
    사용자가 고른 것이 아니라 하네스가 쓴 기본값(historical canonical args, v0.50.66 auto-pin, 또는
    args 없음)이지만, update 뒤 codex 모델과 effort가 B와 달라지므로 비용도 달라진다. 사용자가 고른
    모델(사용자 args, 또는 `model_policy: pinned`와 사용자 args)은 B처럼 그대로다. B의 update를 이미
    거친 파일은 B가 써 둔 `model_policy: pinned` 때문에 (2), (4)~(6)이 바뀌지 않고, v0.50.66
    auto-pin 값이 그대로인 (3)만 올라간다. 이주: B처럼 gpt-5.5에 머물려면 update 전에 그 entry에
    `model_policy: pinned`를 쓰고, (3)은 args를 v0.50.66 값(`exec --sandbox workspace-write -m
    gpt-5.5`)과 다르게 바꾼다.
  - hook: orchestra completion·ready hook을 더 생성하지 않고 group H 자산 9개
    (`content/hooks/hook-claude-sessionstart.sh`, `hook-claude-stop.sh`, `hook-codex-sessionstart.sh`,
    `hook-codex-stop.sh`, `hook-gemini-sessionstart.sh`, `hook-gemini-stop.sh`,
    `hook-gemini-afteragent.sh`, `hook-opencode-complete.ts`, `templates/hooks/completion-hook.sh.tmpl`)를
    지운다. 이주: `auto update`가 각 플랫폼의 update transaction 안에서 설치된 사본과 그 handler만
    회수한다. claude-code는 `.claude/settings.json` Stop·SessionStart handler와
    `.claude/hooks/autopus/`의 스크립트 7개, 레거시 `hook-opencode-complete.ts`; codex는
    `.codex/hooks.json` handler와 `.codex/hooks/autopus/` 스크립트 2개; antigravity-cli는
    `.agents/hooks.json` Stop·`.gemini/settings.json` AfterAgent handler와 `.gemini/hooks/autopus/`
    스크립트 2개; opencode는 그 `.ts`를 부르는 `opencode.json` plugin entry다. 회수 단위는 handler라서
    같은 entry의 사용자 handler는 command, matcher, timeout, 순서를 지킨다. 다른 설정 파일이 아직
    부르는 스크립트는 남기고, `effectivePluginConfig`가 거부한 `opencode.json`은 다시 쓰지 않는다.
    user-level 설정(`~/.claude/settings.json` 등)과 `.claude/settings.local.json`은 고치지 않고,
    그 파일이 아직 부르는 스크립트도 남긴다. handler가 생성된 실행 형태 그대로이거나 경로 하나뿐일
    때만 회수하고, `;`, `&&`, `||`, `|`, `$(`, backtick 같은 셸 연산자나 인터프리터·인자가 붙은
    사용자 command는 스크립트와 함께 남긴다. 두 번째 update는 회수할 것이 없어 stale hook과 그
    handler를 더 바꾸지 않는다. transaction이 다시 쓰는 파일은 기존 권한(예: 0600 `opencode.json`)을
    유지한다.
  - `auto doctor`(text, `--json`)는 `doctor.legacy_orchestra_config`(`legacy orchestra keys:
    <paths>`)와 `doctor.stale_completion_hooks`(`stale completion hooks: <file> <event> <script>,
    ...` 뒤에 스크립트 경로)를 남은 멤버가 있으면 warn과 remedy `run "auto update"`로, 없으면 pass로
    보고한다. 로드와 update가 쓰는 판정 함수를 그대로 쓰고 설정된 플랫폼만 보므로 update가 지우는
    집합을 보여 준다. user-level 설정의 stale handler는 advisory
    `doctor.stale_completion_hooks.user_level`로, `.claude/settings.local.json`의 stale handler는
    advisory `doctor.stale_completion_hooks.local`로 따로 알린다. 사용자 파일에서 온 provider
    이름과 event 이름은 터미널 제어 문자를 escape해서 출력한다.
  - 은퇴한 키를 지우는 raw rewrite는 그 키 아래에 YAML anchor가 있으면 경로와 anchor를 밝힌
    오류로 거부한다(다시 파싱하면 뒤의 alias가 앞의 같은 이름 anchor로 다시 묶여, 버린 값 대신
    다른 argv가 살아날 수 있다). 이주: anchor를 남는 키로 옮기거나 그 키를 손으로 지운다. rewrite
    결과는 alias가 가리키는 값까지 원래와 같고 `config.Load`가 읽을 수 있을 때만 쓴다. inline merge
    (`<<: {pane_args: [...]}`) 안의 은퇴 키도 B처럼 로드되고 지워지며, 같은 은퇴 키가 한 mapping에
    두 번 있으면 B처럼 duplicate-key 오류다. 한계: 줄 단위로 지울 수 없는 entry(flow mapping 등)가
    있으면 문서 전체를 다시 encode해 blank line과 들여쓰기 폭이 바뀐다.
  - `auto spec review`가 pane을 띄울 수 있는 터미널에서 한 번 출력하던 `spec review: read-only
    review runs providers in subprocess mode` 안내는 은퇴했다. 이제 모든 터미널에서 같은 read-only
    subprocess 실행이라 알릴 차이가 없다.
  - 설치되는 지침(orchestration contract, idea, review, plan, go, monitor-patterns skill)에서 detach
    job handoff, `--no-detach`·`--subprocess` 호출, pane transport 재시도, Monitor 기반 pane 대기를
    지웠다. `auto update`가 새 지침을 설치한다.

- **`auto spec review`: 읽기 전용 리뷰어와 provider readiness preflight** (2026-10-06,
  SPEC-REVIEWRO-001): 리뷰어와 judge는 터미널, `orchestra.subprocess.enabled`,
  `--subprocess`/`--plain`과 관계없이 read-only subprocess로만 돈다(OMP provider는
  OMP review backend). pane을 띄울 수 있는 터미널이면 `spec review: read-only review
  runs providers in subprocess mode`를 한 번 출력한다. 모든 argv는 read-only 정책으로
  투영된다. claude는 `--permission-mode plan --safe-mode`에 `--strict-mcp-config
  --tools=Read,Grep,Glob`이 붙는다(plan, brainstorm도 같다). codex의 `-s <mode>`는
  `--sandbox read-only` 하나로 정리되고, `subprocess.schema_flag`는 codex
  `--output-schema`만 허용한다. 정책을 넓히는 설정은 바이너리가 하나도 실행되기 전에
  provider, 항목, config key, remedy를 담은 오류로 거부된다.
  - 첫 provider 실행 전에 모델 호출 없는 상태 명령(`claude auth status --json`,
    `codex login status`, `omp usage --json --redact`)이 동시에 돈다. 각각 최대 5초이고,
    상태 조회는 네트워크를 쓸 수 있다. judge가 `not_ready`면 remedy와 함께 바로
    실패한다. 리뷰어가 `not_ready`면 실행에서 빠지고 quorum 분모에는 남으며,
    degraded 사유 `provider_unready:<provider>:<state>`가 붙는다. `--allow-degraded`가
    이 사유도 덮는다. `unknown`은 리뷰를 막지 않는다. 오판된 상태는
    `--skip-provider-readiness`로 건너뛰고 receipt에 `skipped`로 남긴다.
  - `review-receipt.json`의 `provider_policy`(omitempty)가 리뷰어, 제외된 provider,
    judge마다 실행된 argv로 판정한 `sandbox_mode`와 readiness를 기록한다. 실행된
    argv에 우회 플래그가 있으면 정책 stamp보다 우선해 `unrestricted`가 된다. agy(gemini)는
    `--mode plan`이 `--disable-slash-commands`와 함께면 효과가 없고 쓰기 차단이 headless 자동 거부에
    기대므로 `unverified`로 기록한다(plan·brainstorm receipt도 같다). 실행 기록이 없는 provider는 빈 값이다.
  - OMP readiness는 비활성 계정의 `cause` 필드(이전 `reason`)를 읽어 만료 계정을 감지한다.
  - `auto doctor`는 기본으로 `doctor.provider_readiness.<provider>` 점검을 보고한다
    (text, `--json`). `--provider-smoke`는 spec review와 같은 조립·투영·routing으로
    돈다. 모델을 호출하는 경로는 여전히 `--provider-smoke`뿐이다.

- **`auto qa go`: 시나리오 생성부터 수정·재검증까지 한 명령** (2026-10-04,
  SPEC-QALOOP-001 REQ-20): `auto qa go SPEC-ID`가 생성 → 커버리지 확인 → 승격 →
  컴파일 → `auto qa loop`를 잇는다. `--auto`(또는 `--json`)면 확인 없이 끝까지
  돈다. `--agent`는 설치된 CLI 중 claude → codex → agy → opencode 순으로,
  `--lane`은 pack이 선언한 `browser-staging`을 우선으로 자동 선택한다. 생성된
  QA 파일은 루프 브랜치의 첫 커밋이 되고 수정 커밋이 그 뒤에 쌓인다. 그래서
  현재 브랜치는 그대로이고, 리뷰할 브랜치 하나에 의도와 수정이 함께 담긴다.
  SPEC-ID 없이 실행하면 기존 시나리오로 루프만 돈다.

- **Codex Sol 티어를 GPT-6.1 Sol로 올린다** (2026-10-04): 2026-09-29 DevDay에서
  나온 `gpt-6.1-sol`(API 입력 MTok당 $2, Codex 카탈로그 effort low~ultra)로 Sol
  사다리를 옮긴다. opus 티어 에이전트, worker 라우팅의 medium, 기본 코딩 모델,
  OpenCode 기본 모델(`openai/gpt-6.1-sol`)이 함께 바뀐다. 카탈로그에 6.1이 없으면
  Sol 단은 `gpt-6-sol`을 거쳐 `gpt-5.6-sol`로 내려가고, 이전 릴리스가 기록한
  `gpt-6-sol` supervisor 설정은 Autopus 관리 값으로 인식한다. 6.1 Sol은 Codex CLI
  0.159.0 이상에서만 동작한다. 그보다 낮은 CLI는 `codex debug models`에 6.1을
  내놓지 않으므로 하네스가 자동으로 `gpt-6-sol`을 쓴다. 0.156~0.158은 서버가
  `not supported`로 거부했다. 최상위 Astra는
  바꾸지 않는다. 6.1 Sol이 "Astra에 근접"한다는 발표는 있지만 Astra를 넘는다는
  근거는 없다.

- **의도 기반 자동 QA: 시나리오 생성, 녹화, 자가 수리 루프** (2026-10-03,
  SPEC-QALOOP-001): 수락 기준에서 시나리오를 만들고 실행·분류·수정·재검증까지
  사람 없이 돌린다. 기대값은 SPEC 수락 기준, 사람이 확인한 녹화, 표시된
  baseline에서만 온다. 코드에서 기대값을 지어내면 지금 동작(버그 포함)을 정답으로
  굳히기 때문이다(토스 FE 발표에서 이 방식이 실패한 사례를 근거로 삼았다).
  - `auto qa scenario generate --spec <ID> --agent <platform>`: 에이전트가
    acceptance.md로 테스트 시나리오(`qamesh.test-scenarios.v1`, happy/negative/
    edge)와 v2 사용자 시나리오 후보를 만든다. 하네스는 모든 `ac`가 실제 수락
    기준인지 검증하고 기준별 커버리지를 보고한다. `promote`가 검증된 후보만 활성화한다.
  - `qamesh.scenario.v2`: `intent_source`, 단계별 `ac`, click/fill/press/check/
    select/wait_url 조작을 지원한다. 조작이 있으면 `@journey`로 컴파일해
    gui-explore의 읽기 전용 보장을 유지하고, 자격 증명은 `value_env`로 실행 시
    읽는다. 컴파일마다 줄→단계 step map을 남긴다. v1 출력은 바이트 단위로 같다.
  - `auto qa loop --lane <lane> --agent <platform>`: 실행 → 실패 1회 재실행(flaky)
    → 분류(environment/flaky/test_drift/test_defect/product_defect/unknown) → 수정
    → diff guard → 커밋을 `autopus/qa-loop/<run-id>` 브랜치에서 반복한다. guard는
    분류별 허용 경로 밖의 수정과 기대값·`ac` 변경을 거부하고, 그 반복의 변경만
    되돌린다. repair prompt에는 실패 단계와 trace·스크린샷 경로를 담은 Replay 절이
    붙는다.
  - `auto qa record`(Playwright codegen)와 `auto qa record import`(codegen JS,
    에이전트 녹화 JSONL)는 녹화를 `recording` 후보로 바꾼다. `ac` 없는 에이전트
    assert는 확인 전까지 승격되지 않는다. `auto qa discover`는 읽기 전용 크롤로
    회귀 baseline 후보를 만든다.
  - `qa-autopilot` 스킬과 `auto qa init` README의 `@journey` Journey Pack 예시를
    추가했다. 샘플 로그인 앱에서 claude로 체인 전체를 실제로 돌려, 주입한 제품
    버그와 버튼 문구 변경을 각각 product_defect·test_drift로 분류하고 고쳤다.

- **Sonnet 티어를 Claude Sonnet 5.5로 올린다** (2026-10-03): `sonnet` 티어와
  balanced 프로필, worker 라우팅, effort 판정, route_team의 test_scaffold·testing
  고정 모델을 `claude-sonnet-5-5`로 옮긴다. 가격은 Sonnet 5와 같은 MTok당
  $2/$10이다. Claude Code는 2.1.284부터 이 모델을 인식하므로 route_team doctor의
  최소 버전을 `2.1.280`에서 `2.1.284`로 올린다. `claude-sonnet-5`는 가격표와
  허용 목록에 명시적 선택지로 남는다. 같은 시점에 확인한 다른 provider의 새
  모델은 일반 제공되지 않아 반영하지 않았다(Gemini 4 Argon은 보안 업체 한정,
  GPT-6 Terra는 미출시).

- **Codex 모델 사다리를 GPT-6 세 단으로 정리한다** (2026-09-26): 티어는
  Astra(`gpt-6-astra`) > Sol(`gpt-6-sol`) > Luna(`gpt-6-luna`) 세 단을 쓴다.
  GPT-6에 Terra가 없으므로 Terra를 빼고 sonnet 티어는 Luna `max`, haiku 티어는
  Luna와 선언된 effort를 쓴다. GPT-6 Sol·Luna가 없는 Codex 카탈로그에서는 각
  티어가 5.6 대응 모델로 먼저 내려간다. 최종 fallback은 2026-10-14에 ChatGPT
  로그인 Codex에서 퇴역하는 `gpt-5.5` 대신 모든 effort를 받는 `gpt-5.6-sol`이며,
  fallback 때 effort를 `xhigh`로 깎지 않는다. `gpt-5.5`는 이전 릴리스가 기록한
  설정을 알아보는 용도로만 남는다. 이전 릴리스가 기록한 `gpt-5.6-sol`
  supervisor 설정도 Autopus 관리 값으로 인식해 업데이트 때 사용자 설정으로
  잘못 보존되지 않는다. OpenCode 안내문의 기본 모델은 퇴역한 `gpt-5.4` 대신
  `gpt-6-sol`로 적는다.

- **Route A 최소 Claude Code 버전을 문서와 맞춘다** (2026-09-26):
  `auto workflow doctor --route route_a`의 최소 버전을 `2.1.154`에서 생성 표면의
  기준 버전인 `2.1.246`으로 올린다. 문서는 2026-08-26부터 `2.1.246`을 요구했지만
  doctor는 `2.1.154`를 통과시켜, 생성된 Workflow 호출 형식을 모르는 CLI에서
  실행이 시작될 수 있었다.

- **Opus 티어를 Claude Opus 5.5로 올린다** (2026-09-26): `opus` 티어,
  `effort detect` 기본 모델, 워커 라우팅, `route_team` 고정 모델이
  `claude-opus-5-5`로 바뀐다. Opus 5.5 가격(MTok당 입력 $4 / 출력 $20)을
  반영하고, `claude-opus-5`는 명시 선택용으로 가격표와 workflow 허용 목록에
  남긴다. Claude Code가 이 모델을 인식하는 첫 버전에 맞춰 `route_team`
  doctor 최소 버전을 `2.1.280`으로 올린다. Opus 5.5의 기본 effort가
  `medium`이므로 생성되는 Opus 역할이 effort를 계속 명시한다는 점을
  문서에 적는다.

- **작업 근거에 따라 실행 절차를 선택한다** (2026-09-20): `auto workflow triage`가
  범위·위험·불확실성·검증 방법을 바탕으로 inline/guided/planned를 제안한다.
  작은 저위험 수정에 기본 계획·위임 절차를 추가하지 않고, 민감 변경과 반복
  실패는 상향한다. 병렬 추천은 독립성·부모 범위·소유권·실행 가능성을 별도로
  확인하며 모델 설정과 필수 게이트를 유지한다. 판단은 호출자 선언 기반의
  조언이고 실행이나 검증 완료를 뜻하지 않는다.

- **OpenCode V1·V2 생성 규약을 분리한다** (2026-09-20): 설치된 버전에 따라
  플러그인과 위임 지침을 생성한다. V2는 SDK 설치가 필요 없는 네이티브
  플러그인 객체와 `subagent` 규약을
  사용하며, 기존 V1 지원을 유지한다. 플러그인 옵션·명시적 비활성화·마커 밖
  사용자 문구를 보존하고, 버전 조회 실패로 V2 플러그인을 V1으로 덮어쓰지
  않도록 막는다. 검증 범위와 모델 인증 한계는 `docs/opencode-v2-compatibility.md`에 기록한다.

- **네이티브 작업자 lifecycle과 팀 사용량을 분리해 확인한다** (2026-09-20):
  `doctor agents`의 기본 동작은 설치 정보 조회이며 모델을 호출하지 않는다.
  명시적 live 모드에서 Codex app-server의 실제 위임과 OpenCode의 연결된
  세션 API를 검사한다. 생성·결과·취소·정리의 ID와 관측 순서를 확인하고,
  취소 ACK나 호스트 종료만으로 성공을 판정하지 않는다. 가져온 trace는 실제
  실행 증명으로 승격하지 않는다. Codex 0.155.1 실제 검사에서 네 단계 PASS를
  확인했다. OpenCode 1.18.7은 외부 플러그인을 끈 모드의 403과 일반
  모드의 UnknownError를 구분해 기록했으며, 전체 lifecycle은 미검증이다.

- **협업 관측의 큐 과부하와 비용 이중 계산을 막는다** (2026-09-20): Codex V2
  `subAgentActivity`를 부모 출처와 대조하고, 무관한 본문·추론 델타는 lifecycle
  큐에 넣지 않는다. 300개 델타가 RPC 대기 중 큐를 넘치게 하던 경로를 재현해
  수정했으며 기존 제한은 유지한다. `telemetry team`은 self-call만 합산하고
  parent-inclusive rollup, 중복, 서로 다른 소유자의 같은 호출 주장을 구분한다.
  누락은 null로, 관측한 비용은 부분합으로 남긴다. OpenCode 단가 기반 금액은
  추정 비용이며 실제 청구액으로 취급하지 않는다.

- **멀티에이전트 실행의 의존성과 반환 범위를 검사한다** (2026-09-20):
  공개 `ParallelRunner`가 `Phase.DependsOn`을 지키도록 고쳤다. 잘못된 그래프는
  실행 전에 거부하고, 선행 단계가 성공한 작업만 슬롯 한도 안에서 시작 대상으로
  선택한다. 실패한 선행 작업의 후속 실행을 막고, 마지막 완료와 취소가 겹쳐도
  취소를 성공으로 표시하지 않는다. 슬롯 기록은 실제 시작 순서나 워크트리 생성
  증거와 구분한다. 작업자 receipt는 선언한 범위 밖의 변경 파일을 거부하며,
  별도 validator는 호출자가 제공한 담당 범위보다 넓은 선언도 거부한다.
  기본 CLI의 순차 실행 방식과 marker 없는 기존 출력의 호환성은 유지한다.

- **플랫폼별 팀 실행 안내를 최신 지원 범위에 맞춘다** (2026-09-20): OpenCode가
  명시적인 `--team`을 기본 task 실행으로 바꾸던 안내를 제거했다. Antigravity도
  자체 멀티에이전트 지원과 현재 세션에서 검증된 ADK 연결 경로를 구분하도록
  정정했다. 새로운 vendor workflow 자동 호출은 추가하지 않았으며, 요청한 팀
  실행 경로를 확인할 수 없으면 `unsupported-mode`로 알린다.

- **하네스 노출·선택·비교를 검증 가능한 명령으로 제공한다** (2026-09-19):
  `auto skill audit`가 설정상 노출과 로컬 파일을 구분하고, 선택 이유·중복·누락·
  크기 및 명시적인 토큰 추정치를 보여 준다. 실제 세션 로딩은 `UNKNOWN`으로
  남긴다. `skill select`와 `skill policy-check`는 명시적 작업 종류·파일 조건·
  버전 정책을 긍정·부정·비호환 사례로 검사하며 스킬을 실행하거나 설치하지
  않는다. `telemetry harness`는 native/current/reduced 관측값을 같은 과제·모델·
  환경·인수 기준에서 비교한다. 실패·재시도 지출은 포함하고 누락은 null로
  남기며, 일부만 확인된 지출은 별도 부분합으로 표시한다. 실측 없이 승자나
  성능 개선을 선언하지 않는다.

- **재검증 계획을 읽기 전용으로 확인하고 불확실한 재사용을 막는다** (2026-09-19):
  `auto spec gates --read-only`는 설정과 기존 근거 파일을 바꾸지 않는다.
  `--no-reuse`는 명령·도구·환경·외부 상태가 달라졌을 때 기존 성공 결과를
  재사용하지 않도록 한다. 검증 지침은 통합 후 공통 검증과 변경된 범위의
  재검사를 구분하며 필수 안전·인수 검사를 유지한다. 프롬프트 생성은 중복
  레이어 ID를 거부해 구성 요소 삭제가 변경 비교에서 숨겨지는 결함을 막는다.

- **macOS 샌드박스 테스트에서 자식 커버리지를 보존한다** (2026-09-19):
  전체 race·coverage 검사에서 기존 deny-default fixture 두 건이 보안 단언을
  통과한 뒤 Go coverage 파일 쓰기 거부로 실패했다. 테스트 helper가 부모 Go
  작업의 coverage 디렉터리만 쓰기 허용하고 자식의 flag·환경에 같은 경로를
  전달한다. 운영 sandbox 정책과 secret 제거 단언은 유지하며 자식 counter도
  최종 profile에 포함한다.

- **adk CI 커버리지 게이트를 83에서 85로 올린다** (2026-09-15): 두 라운드의 테스트 추가로 CI linux 실측이 83.7% → 84.9% → **85.6%** 가 됐고, 0.6pp 여유를 확인한 뒤 게이트를 옮겼다. `ci.yaml`의 `COVERAGE_THRESHOLD`와 기본값, 그리고 `internal/companionmanifest/release_ci_stability_test.go`의 핀을 함께 `85`로 옮겼다(핀이 따로 남으면 게이트가 조용히 되돌려질 수 있다). 이로써 하네스가 프로젝트에 부과하는 기본 하한 85와 adk 자체 CI 게이트가 같은 숫자가 됐지만, 둘은 여전히 별개 기계다 — 기본값은 파이프라인 Gate 3을 먹이고 CI 숫자는 이 저장소의 Go 문장을 재며, 프로젝트는 자기 하한을 낮추거나 `0`으로 끌 수 있다.

- **커버리지 게이트 승격 2라운드** (2026-09-15): CI 실측 84.9%에서 게이트 85%를 여유 있게 넘기려고 남은 미커버 결정 로직을 덮었다. `pkg/qa/project` 22.7%→100%, `pkg/worker/controlplane` 69.6%→97.3%, `pkg/worker/mcpserver` 84.7%→92.7%, `pkg/selfupdate` 81.8%→87.4%, `pkg/companionmanifest` 83.1%→86.6%, `pkg/adapter/codex` 88.4%→90.4%, `pkg/adapter/omp` 86.4%→88.3%, `pkg/design` 86.6%→89.8%, `pkg/content` 90.9%→93.1%, `pkg/qa/run` 87.6%→89.0%, 그리고 `auto experiment` 의 git 기반 init/commit/reset/metric/record 경로. 단정 대상은 signed pair 트랜잭션의 fault 지점별 복구(커밋 마커 이후에는 새 쌍 유지), zip/tar 릴리스 추출의 체크섬·구조 거절, OMP readiness 판정의 이유 우선순위와 probe 실패 fan-out, Figma/외부 fetch의 사설 IP·리다이렉트 거절, QA 시그널 탐지 경계다.

  플랫폼 의존 경로는 skip guard로 격리했다. managed OMP network sandbox는 darwin 전용 build tag라 observe 준비 테스트 3건이 linux에서 실패했고, sandbox가 있는 플랫폼에서만 실행하도록 고쳤다. launchd 설치 경로는 실제 사용자 세션을 건드리므로 darwin에서 skip하고 linux에서만 실패 분기를 덮는다.

- **커버리지 게이트 승격을 위해 미커버 결정 로직을 테스트로 덮는다** (2026-09-15): CI 실측 83.7%에서 85% 게이트로 올리기 위해 미커버 상위 블록을 동작 단정 테스트로 덮었다. 파일 소유권을 나눠 병렬로 작업했고, 프로덕션 코드는 아래 한 건을 빼고 건드리지 않았다. 대상과 결과: `pkg/adapter` 68.2%→83.5%(트랜잭션 rollback/journal, prune 자격, symlink 탈출 거절), `pkg/adapter/omp` 84.6%→86.5%(config marker span 병합 fail-closed), `pkg/orchestra` 90.5%→91.3%와 `pkg/promptlayer` 85.4%→87.6%(judge freshness fail-closed, OMP context evidence/attestation 검증), `pkg/worker` 81.6%→85.3%(서비스 lifecycle 전이), `pkg/qa/scenario` 76.8%→93.7%, `pkg/qa/report` 80.0%→89.2%, `internal/cli` 81.0%→82.7%(react/verify/lsp/prompts, worker setup wizard, workflow merge, runtime observe endpoint admission), 그리고 `pkg/spec`·`pkg/pipeline`·`pkg/skillevolve`의 findings 병합·SPEC status 재작성·checkpoint→dashboard 매핑·promotion rollback. 로컬 merged 프로파일 85.8%→87.0%.

  테스트 작성 중 실제 결함 1건을 함께 고쳤다. `pkg/spec`의 인용 소스 추출이 URL을 걸러내려고 `://` 를 검사했지만, 정규식이 스킴을 이미 잘라낸 뒤 실행돼 `https://example.com/docs/guide.go` 가 `/example.com/docs/guide.go` 라는 가짜 소스 경로로 수집됐다. 매치 앞부분으로 스킴을 판정하도록 바꿨다.

- **native 자식 계약을 bundled 에이전트 실측으로 고치고 셸 가정을 정정한다** (2026-09-14): `omp-native-smoke`가 cutover 이후 계속 실패했다. 원인 두 가지를 pinned omp/17.2.7로 실측해 확정했다. ① `omp agents unpack` 기준 bundled `scout`은 `read/grep/glob/web_search/yield`로 **셸이 없고**, `reviewer`는 `bash`와 함께 `spawns: [scout]`을 선언한다. smoke는 모든 자식에게 `bash` 필수·`task` 금지를 요구했는데, 이는 삭제된 프로젝트 정의(`.omp/agents/<role>.md`)의 툴셋이었다. 자식 계약을 에이전트별로 나눠 `scout`은 `{glob,grep,hub,read,web_search,yield}` 필수·`{bash,edit,task,write}` 금지, `reviewer`는 `{bash,glob,grep,hub,read,task,web_search,yield}` 필수·`{edit,write}` 금지로 고쳤다(`hub`는 background 자식에 런타임이 주입하며, `lsp`/`ast_grep`은 런타임 게이트라 필수에서 제외). ② provider의 부모/자식 판별이 "task 도구가 있으면 부모"였다. `reviewer`가 spawn 가능해지면서 자식 요청도 `task`를 싣게 되어 reviewer 자식이 부모 staging으로 오인되고 빈 tool 결과로 stage 1이 거절됐다. 판별을 smoke 프롬프트 토큰 보유 여부로 바꿨다. 실측: pinned 바이너리로 `--- PASS` (receipt loopback 10, hub ops 6, residual 0, external network 0), `TestOMPRules_LiveSessionReceivesEverySourceRule`도 통과.

  셸 가정도 함께 정정했다. `explorer`는 `scout`(bash 없음)으로, `security-auditor`는 `security-reviewer`(bash 없음)로 collapse되는데 두 프롬프트는 테스트 명령과 보안 스캐너 실행을 무조건 지시하고 있었다. 셸이 있는 런타임에서는 실행하고, 없으면 테스트 파일·CI 설정·기존 리포트를 읽어 보고하고 실행은 셸을 가진 에이전트에게 넘기도록 바꿨다.

- **후보 빌드가 자기 표면을 검증하도록 freshness gate를 고친다** (2026-09-14): `auto update`의 freshness gate가 `stableCurrentVersion`을 통해 버전 문자열을 첫 `-`에서 잘라, 소스에서 빌드한 후보 `0.50.109-canary`를 **릴리스 0.50.109로 취급**했다. 그 결과 gate는 "더 새로운 official release(0.50.117)가 있다"고 판정해 릴리스 바이너리를 설치하고 re-exec했고, upgrade canary는 후보가 아니라 **이미 배포된 표면**을 검증했다. 릴리스 표면은 아직 `.omp/agents/*.md` 16개를 생성하므로 native agent cutover 이후의 `assert_absent`가 실패했다. 이제 git-describe 접미사(`-dirty`, `-20-gffda591a`, `-20-gffda591a-dirty`)만 base release로 인정하고, 그 밖의 pre-release 라벨은 stable로 보지 않아 gate가 네트워크 조회 없이 통과한다. 배포되지 않은 빌드에 "최신 릴리스보다 뒤처졌다"는 주장을 할 근거가 없기 때문이다. 실측: 수정 전 canary는 `legacy path remains: .../.omp/agents/executor.md`로 실패, 수정 후 `upgrade-canary: PASS mode=fixture`. 버전 헬퍼는 `internal/cli/update_freshness_version.go`로 분리해 300줄 한도를 유지했다.

- **native cutover가 제거한 표면을 단정하던 live smoke를 정리한다** (2026-09-14): `TestOMPNativeTaskHubLiveSmoke`가 `assertOMPNativeGeneratedAgentsInheritParent`로 `.omp/agents/{explorer,reviewer}.md`의 존재와 parent model 상속을 요구했다. OMP는 이제 bundled agent registry를 쓰고 프로젝트 정의를 생성하지 않으므로(`.omp/agents` 부재는 `omp_native_registry_test.go`가 이미 단정) 이 기대는 삭제한다. 남은 smoke는 실제 native task/hub 왕복을 그대로 검증한다.

- **훅과 dev 설치 경로의 버전 스큐를 드러낸다** (2026-09-14): `make install`의 `$(GOPATH)`는 make 변수로 정의된 적이 없어 `/bin/auto`로 전개됐고, 문서가 안내하는 dev 설치가 SIP에서 `Operation not permitted`로 죽고 있었다. `GOPATH ?= $(shell go env GOPATH)`로 툴체인에 묻고 `INSTALL_DIR`로 대상 위치를 열었다. 설치 후 `PATH`가 다른 `auto`를 먼저 찾으면 그 사실과 `AUTOPUS_BIN` 사용법을 출력한다. 서명된 릴리스 설치본(`~/.local/bin`)은 덮어쓰지 않는다. 생성되는 git 훅은 `AUTO_BIN="${AUTOPUS_BIN:-auto}"`를 앞에 두어 self-hosting 체크아웃이 검증 대상 빌드로 hygiene·Lore 검사를 돌릴 수 있게 했다. 이전에는 훅이 PATH의 옛 릴리스 바이너리로 검사해, 커밋되는 소스가 아닌 바이너리에 대해 판정하고 있었다. 회귀 테스트는 문자열 비교가 아니라 stub 바이너리를 심어 실제로 어느 바이너리가 argv를 받았는지 확인한다. 실측: 설치본 0.50.117(commit 620e29a4)이 HEAD보다 20커밋 뒤처져 `auto sync verify`가 단일 저장소 분류(#188) 없이 실패했고, HEAD 빌드로는 `(no changes)` + blocked-path 경고 17건으로 정상 동작했다.

- **300줄 한도를 선언해 실제 게이트로 만들고 초과 파일 3개를 분할한다** (2026-09-14): `autopus.yaml`에 `architecture.max_file_lines: 300`이 없어 300줄 규칙이 문서 주장일 뿐 `auto check --arch`가 권고로만 보고했다. 한도를 선언하고 초과 파일을 concern 단위로 분할했다 — `internal/cli/pipeline_run.go`(322줄)에서 flag value 검증과 플랫폼 탐지를 `pipeline_run_flags.go`로, `pkg/config/schema.go`(305줄)에서 orchestra·subprocess·provider 타입을 `schema_orchestra.go`로, `pkg/content/hooks.go`(304줄)에서 git 훅 스크립트 생성을 `hooks_git.go`로 옮겼다. 실측: 선언 후 320줄 코드 파일을 심으면 `[ERROR] ... exceeds project limit 300`과 종료 코드 1, 제거하면 0. 주석 전용 줄은 한도 계산에서 제외된다(`countSourceLines`).

- **커버리지 기본 하한 85%를 복원하고 선언값을 실행 경로에 배선한다** (2026-09-14): `workflow.coverage_threshold` 기본값을 `0`(게이트 없음)에서 `85`로 되돌렸다. 기본값 상수는 `config.DefaultCoverageThreshold` 한 곳이 소유하고, `DefaultFullConfig`·`applyMissingDefaults`·CLI fallback이 모두 그 값을 읽는다. 백필은 섹션 단위에서 필드 단위로 바꿨다 — `workflow:` 섹션이 없거나 비었으면 전체 기본값을, 섹션은 있고 `coverage_threshold` 키만 없으면 그 필드만 채운다. 명시한 `0`은 프로젝트의 opt-out이므로 덮어쓰지 않는다. 선언값이 실제로 도달하지 않던 결함도 고쳤다: 비테스트 코드에서 `cfg.Workflow.CoverageThreshold`를 읽는 호출자가 없어 임계값이 runner의 coverage-gap 훅까지 가지 않았고, `internal/cli/pipeline_run_coverage.go`의 `pipelineCoverageThreshold`가 `LoadPreview`로 해석해 `pipeline.RunConfig.CoverageThreshold`에 전달한다(설정을 읽으며 파일을 다시 쓰지 않고, 읽을 수 없으면 기본 하한을 유지해 "판단 불가"를 "게이트 없음"과 구분한다). tdd·review·verification·testing-strategy·ci-cd·agent-pipeline 스킬, tester·validator·reviewer·executor·explorer 에이전트, `references/agent-pipeline/{verification,completion}.md`, Claude `/auto` Gate 3 계약, README 2종의 조건부 문구("게이트를 설정했다면")를 "기본 85%, 프로젝트 선언값 우선, `0`은 해제"로 통일하고 템플릿을 재생성했다. adk 자체 CI 게이트는 `83`을 유지한다(main 실측 83.7%). 검증: `pkg/config`·`pkg/pipeline`·`pkg/content`·`pkg/adapter`·`pkg/workflow`·`internal/cli` 통과, 신규 계약 테스트 10개(기본값·부재 섹션·키 누락 섹션·명시 0·명시 70·설정 파일 부재·CLI resolver 4건).

- **코딩 도구별 모델을 TUI로 직접 지정한다** (2026-09-14): `auto quality`가 먼저 설정 대상을 묻고, 생성 에이전트가 모델을 갖는 도구(Claude Code, Codex, OMP)만 제시한다. 모델을 갖지 않는 Antigravity CLI와 OpenCode는 빼지 않고 세션 모델을 상속한다고 표시한다. Claude Code와 Codex는 에이전트별 티어와 그 티어의 구체 모델을 함께 보여 주고 `agent=tier` 편집을 받아 `quality.presets.<name>` + `quality.providers.<tool>`로 저장하므로 도구별로 다른 모델을 쓸 수 있고 `quality.default`는 그대로 유지된다. OMP는 계열 2택 외에 `custom`을 추가해 설치된 카탈로그에서 기본 에이전트별 모델과 thinking을 직접 고른다. 질문마다 해당 경로가 요구하는 capability를 표시하고, 카탈로그가 그 capability를 선언하지 않은 모델은 즉시 거절해 가능한 모델을 알려 준다. 티어 어휘는 `config.NormalizeQualityTier`/`QualityTiers` 한 곳이 소유하며, 모르는 에이전트·티어 입력은 앞선 편집을 버리지 않고 거절한다. 취소는 autopus.yaml을 바이트 단위로 보존한다. 실측: PTY에서 executor=fable·validator=haiku를 적용한 뒤 `.claude/agents/autopus/executor.md`가 `model: fable`, `validator.md`가 `model: haiku`로 생성되고 Codex executor는 `gpt-5.6-luna`를 유지했다. OMP custom은 실제 카탈로그 모양의 metadata-light 카탈로그에서 다섯 에이전트 모두를 지정해 미리보기까지 통과했다.

- **native 이름으로 지정한 모델 경로를 attestation이 수용한다** (2026-09-14): `role_model_policy.agents`의 기본 에이전트 이름(`task` 등)으로 지정한 경로가 operator-attested 카탈로그 정규화에서 `catalog_invalid`로 거절되던 결함을 고쳤다. capability를 역할 매트릭스에서만 읽던 자리를 공용 resolver로 바꿨다. 이는 네이티브 에이전트 전환이 남긴 경로 불일치이며, metadata-light 설치에서 native 이름 지정이 전부 실패했다.

- **OMP는 자체 기본 에이전트를 재사용한다** (2026-09-13): `.omp/agents/<role>.md` 16개를 더 이상 생성하지 않는다. OMP는 task 에이전트를 이름으로 정확히 찾으므로 같은 이름의 프로젝트 파일은 기본 에이전트를 영구히 가렸다. 16개 ADK 역할은 `task`·`scout`·`reviewer`·`security-reviewer`·`sonic` 다섯 개로 모이고, 모델 지정은 은퇴한 `modelRoles`의 `autopus_*` 별칭 대신 네이티브 `task.agentModelOverrides` 한 키로 옮겼다. 한 기본 에이전트에 여러 역할 경로가 겹치면 대표 역할(`task`←planner, `scout`←explorer, `sonic`←validator)이 결정하며 어느 항목이 적용됐는지 plan·explain·receipt의 policy key로 드러낸다. 16개 역할을 모두 적은 기존 설정은 그대로 동작하고, 대표 역할이 없는 조합만 `omp_native_agent_conflict`로 거절한다. 재생성·업데이트는 manifest에 기록된 옛 정의만 제거하며, 사용자가 수정한 파일은 삭제 전에 백업하고 사용자가 직접 만든 `.omp/agents/*.md`는 건드리지 않는다. 상태 점검은 없는 정의를 정상으로 보고, 기본 이름을 가리는 프로젝트 파일만 `native_agent_shadowed`로 알린다. 실제 OMP 세션 발견 결과는 20개(16개 중복 + 기본 4개)에서 기본 5개로 줄었고, 가려진 `reviewer.md`를 만들면 status가 `degraded shadowed=1`로 보고했다.

- **기본 하네스를 줄이고 필요한 지침만 선택한다** (2026-09-13): 스킬 compiler의 기본값을 기존 `split` 모드로 바꾸고 핵심·필수 참조 스킬과 `/auto` 경로를 배포한다. 전체 라이브러리와 추가 묶음은 명시적으로 선택한다. 파이프라인 상세 지침은 실제 생성·관리되는 `references/` 파일로 옮기고, Codex의 중복 Go 문안과 OMP의 자동 첨부 조정 문안을 제거했다. 루트 문서는 전체 에이전트 목록 대신 네이티브 탐색 경로를 안내하며, OpenCode는 워크플로 전용 규칙을 시작 지침에서 제외하되 파일은 유지한다. 격리된 5플랫폼 생성에서 루트 AGENTS.md는 11,195→4,122바이트, 스킬 진입점은 플랫폼별 70–72→37–39개였다. 이는 생성 파일 측정이며 전체 런타임 토큰 수와 구분한다.

- **저위험 실행에서 불필요한 단계를 생략하되 계약을 재검증한다** (2026-09-13): `auto pipeline run`은 단일 변경 계약과 실제 변경 경로를 재평가해 저위험으로 판정한 경우에만 implement→validate→review를 선택한다. 위조된 위험도, 중복·손상·범위 불일치 계약은 단계를 줄이지 않으며 재개 route가 다르면 실행 전에 거절한다. 테스트 우선 원칙은 구현 단계에 유지한다. 어노테이션은 명시적 opt-in으로 바꾸고 보안·검증·데이터 손실·결정적 오라클은 유지했다. 파일 크기는 `architecture.max_file_lines`의 양수 한도만 강제하며 기본은 권고다. 커버리지 하한은 기본 85%이며 프로젝트·워크플로가 선언한 기준이 우선한다. 일반 context 명령은 선택한 아키텍처 문서만 전달하고, 서명된 OMP canonical 전달·증거 핀은 변경하지 않았다. Dry-run은 실행 완료가 아닌 계획 결과로 표시한다.

- **네이티브 설정과 프로젝트 소유권을 보존한다** (2026-09-13): 유효한 Codex `features.multi_agent`의 명시적 true/false와 주석을 유지한다. Antigravity 생성·업데이트에서 전역 플러그인 설치와 사용하지 않는 명령 복제를 제거하고, 네이티브 플러그인 및 기존 Gemini 경로에 필요한 리소스를 배포한다. OMP 변환은 다른 제품의 이름을 OMP로 바꾸지 않아 비교 문서의 사실관계를 보존한다. 같은 Codex 0.153.4·Astra/max에서 버그 수정 2건을 각각 한 번 비교해 양쪽 모두 통과했으며, 입력 토큰 합계는 297,441→210,180, 소요시간 합계는 141.43→107.17초였다. 소규모 smoke 관측으로, 일반적인 품질·성능 향상을 입증하는 벤치마크는 아니다. 기존 설치본의 직접 수정은 사용자 선택에 따라 재생성하지 않았다.

- **Antigravity 정리에서 사용자 파일과 같은 이벤트의 훅을 보존한다** (2026-09-13): 정리 중 `.gemini/skills` 등의 공유 디렉터리를 통째로 지우던 경로를 manifest 기반 파일 제거로 바꿨다. 같은 이벤트에 추가한 사용자 훅은 실제 생성한 핸들러와 구분하며, 사용자 정의 MCP 설정과 권한은 유지한다. 수정된 관리 파일을 제거할 때는 공용 정리 절차가 원본을 백업한다. 사용자 파일 소실을 재현한 회귀와 반복 업데이트의 훅 중복 방지 회귀를 추가했다. 실제 설치본은 변경하지 않았다.

- **검증된 probe에서 방법 전환 checkpoint를 제한적으로 수용한다** (2026-09-10): 승인된 T0-C 계약에 따라 정확한 OMP 18.1.13 바이너리·B probe·`[remote,snapcompact]` 조합에서만 두 번째 pre-checkpoint를 허용한다. ID replay, 세 번째 pre, post 이후 pre, 변경된 transcript와 조회 중 끼어드는 프레임은 ACK 전에 거부한다. 일반 producer와 미검증 profile은 single-pre를 유지한다. stateful 및 동기 writer 회귀로 정상 교환, 21개 거절 조합, repeated-pre refusal의 unchanged/idle 증명을 검증했다. provider 오류가 gate 진단 접두어를 흉내 내는 경로도 차단하여 로컬 evidence 단계의 숫자·bool 진단만 출력한다. 18.1.13 핀은 이 수정의 무서명 probe 재개용이며 v2 오라클이나 릴리스 승격을 뜻하지 않는다.

- **OMP-007 probe가 반복 pre-checkpoint 경계에서 중단된 근거를 기록한다** (2026-09-10): 두 번째 실제 관측도 primary 호출 5개를 마친 뒤 sequence 6에서 중단됐으며, 보완한 진단은 `pre_ack_out_of_order`와 compaction 경과 시간 61ms를 기록했다. 부분 기록 8개는 cleanup 후 0600 파일로 보존됐다. 이는 단일 pre-checkpoint를 전제한 하네스 계약과의 충돌이지 감축률 0bp나 remote 승격 성공이 아니다. 첫 방법의 내부 실패 사유는 아직 관측되지 않았다. 두 번의 실패 뒤 추가 유료 재시도를 멈추고 임시 probe 핀을 17.2.7로 복원한다. 방법별 checkpoint와 replay를 구분하는 계약 개정·리뷰 전에는 oracle 구현과 릴리스를 진행하지 않는다.

- **SPEC-OMP-007의 계측 전용 probe 경로를 추가한다** (2026-09-09): 명시적 `--probe-dir`에서 primary usage와 compaction 방법·거부·metadata를 기록하고 report·attestation·태그 생성 전에 종료한다. 관측하지 못한 provider 시도별 비용은 `unknown`으로 남긴다. probe 완료 판정은 실제 보존된 40개 call·18개 attempt의 순서·세션·AB/BA 균형·필수 stats를 확인한다. 반출은 UID 종료 확인 후 동일 descriptor로 검증하며, 검증된 레코드를 임시 보관한 뒤 계정·isolation root·sudo 정리가 모두 성공했을 때만 새 retained 파일로 발행한다. 경로 교체, symlink/hardlink, 중복·누락 기록, cleanup 실패를 회귀 검증했다. `advance-omp-pin.sh --probe`는 성능 거부 후보의 관측 준비만 허용한다. 현재 18.1.13 핀은 이 관측 실행을 위한 임시 선택이며 v2 오라클이나 릴리스 승인을 뜻하지 않는다.

- **단일 저장소에서도 `auto sync verify`로 커밋 대상을 분류한다 (#188)** (2026-09-09): `autopus.yaml`이 있는 단일 Git 저장소와 linked worktree에서 제품 파일, 생성·런타임 경로, 안전하게 분류할 수 없는 경로를 구분한다. 멀티 저장소의 Phase A/B 분류는 유지한다. Git 저장소가 아닌 위치와 손상된 meta root는 `unsupported topology`와 종료 코드 2로 알리며, `--strict` 분류 실패의 종료 코드 1과 구분한다. 실제 생성 프로젝트에서 발견한 `.omp/` 및 Claude 권한 기록의 제외 누락도 수정했다. 생성 정책은 두 토폴로지를 설명하고 `auto check --hygiene --staged`가 동등한 대체 검증이 아님을 명시한다.

- **Codex 작업 에이전트 수를 설정하고 요청·관측 상태를 구분한다 (#189)** (2026-09-09): `autopus.yaml`의 `codex.agents.max_concurrent_threads`로 요청할 작업 에이전트 수를 지정한다(기본 4, 범위 1–64, 주 에이전트 제외). 재생성 시 명시한 값을 유지하고 이전 별칭과 feature-table 설정을 문서화된 `[agents] max_concurrent_threads_per_session` 키로 정리한다. 검증하지 않은 버전의 지원 여부를 추정하지 않으며, 문서 기준으로 생성한 경우 그 가정을 표시한다. doctor는 `requested`, `on_disk`, `loaded`, `effective`와 출처를 나누어 보고한다. 디스크 설정만으로 실행 중인 세션의 적용값을 추정하지 않으므로 `loaded`·`effective`는 관측할 수 없을 때 `unknown`이다. 활성 에이전트를 중단하거나 호스트 제한을 우회하지 않는다.

- **omp/18.1.13을 실측하고 핀을 omp/17.2.7로 되돌린다** (2026-09-07): 가드가 요구하던 "standalone cohort"는 저장소에 명령이 없었고 정책 identity가 Go 코드에 핀을 포함해 핀을 옮기지 않으면 측정할 수도 없었다. `advance-omp-pin.sh --measure`로 미측정 버전을 측정 목적으로 옮기고(`--dry-run`은 실행 계약만 검사), 측정 절차가 릴리스 canary 자체임을 runbook에 명시했다. 첫 시도는 42/42 기록 뒤 evidence 단계에서 실패했는데 판정 숫자가 어디에도 남지 않아 provider 호출 40건이 헛돌았다. error frame에 body-free `gate_diagnostic`을 실어 receipt가 한 줄로 출력하도록 고친 뒤 재측정했다. **결과: 같은 workload·같은 모델에서 omp/18.1.13은 compactions=2/2, median_reduction_bp=895/2000.** 18.1.5의 0bp가 upstream v18.1.8 수정으로 895bp가 됐지만 floor의 절반 미만이고 compaction 횟수는 17.2.7의 8회 대비 2회다. 핀은 17.2.7로 되돌렸고 18.1.13은 판정표에 숫자와 함께 거부 행으로 기록했다. 태그나 원격 상태는 만들어지지 않았다.

- **v0.50.117 (A28) 발행 완료** (2026-09-07): release `383826825`를 정식·immutable 상태로 발행했으며 자산 15개를 확인했다. R2 서명 태그 객체는 `edcd4eb98f4e52e8ff868d1f8440cfa0d0c5bc3a`, 소스는 `620e29a44d004cb199d5f1c22ae92878f9b6930e`, tree는 `fce0d047ae8cf5c519762fe4ebf530e7ccc01ed1`다. 실제 검증 cohort는 42/42 기록(omp/17.2.7, openai-codex/gpt-5.6-sol)이며 K3 evidence 태그는 `62fa28194cbe146d2f1377cab9659e2ce3849985`, report SHA256은 `6c7213d0476124fc707d46dcc0b4601084654c28e13df1a62506b871b347efce`, attestation SHA256은 `e0c48a051ce61cf0882c595dd15ac955a2f9c1cf1cf51825f2a9e11e972b7573`이다. 보호된 release run `34082844951`은 태그 CI·보안·증거 검증, 빌드·서명·공증, immutable 자산 검증과 Homebrew Cask 발행까지 전부 통과했다. tap head는 `f6b06e4ad58c`, ruleset `22415096`은 sealed이며 배포 정책은 `59291706`이다. 공개 upgrade canary run `34086372717`은 Darwin/arm64에서 공개 서명 설치본으로 `0.50.116 -> 0.50.117` 업그레이드를 `admitted`로 기록했다. 태그 생성 전 apply 두 번은 go.sum 누락 해시와 고정 OMP 카탈로그에 없는 운영자 모델 때문에 멈췄고, 두 원인 모두 preflight·wrapper 게이트로 고쳤다.

- **SPEC 리뷰 판정에 차단 사유와 루프 상태를 명시하고, 변경 없는 재리뷰를 중단한다** (2026-09-07, #187): REVISE·REJECT 판정은 `blocking_reasons`(finding id, severity, category, policy)를 함께 남기며, 차단 사유가 없는 REVISE는 PASS로 정규화한다. 차단 여부는 `minor` 같은 심각도 표기가 아니라 범주로 정한다. correctness·contract·data_loss·security finding은 심각도와 무관하게 차단하고, style·suggestion·improvement는 critical/major로 올리지 않는 한 advisory다. judge가 PASS로 수용한 finding은 런타임에서도 차단하지 않으며 hard blocker만 사유와 함께 남긴다. SPEC 입력이 직전 revision과 같고 이전 판정이 수정을 요구했다면 provider를 다시 호출하지 않고 `loop_status: awaiting_changes`로 끝낸다. `converged`·`revisions_exhausted`·`provider_unavailable`(quota·timeout)을 구분해 receipt와 CLI 요약에 출력한다. `--single-pass`는 정확히 한 번의 provider round만 실행하고, 명시한 `max_revisions: 0`은 기본값 대신 추가 revision 없음을 뜻한다.

- **저위험 변경은 4문서 대신 짧은 변경 계약이 기본이다** (2026-09-07, #187, #186): 새 `auto spec change <SPEC-ID> --class <class> --ac <id> --surface <path> --verify <plan>`은 기존 SPEC과 인수 조건 id를 참조하는 `change.md` 하나만 기록한다. 존재하지 않는 SPEC이나 AC id는 실제 id 목록과 함께 거절한다. 변경 클래스는 `test_only|docs_only|small_ui|bugfix_existing_contract|feature|multi_domain|security_or_data`이며 파일 수가 아니라 클래스·경로·새 계약 여부로 위험 등급을 정한다. 저위험은 `compact_contract`, security_or_data·multi_domain·새 API/계약이 있는 feature는 `escalate_to_full_spec`로 정식 SPEC과 risk-first probe를 요구한다. 선언한 클래스와 실제 surface가 어긋나면(test_only인데 production 소스 포함 등) 같은 이유로 escalate한다. `auto spec gates --change-class`와 `--json`은 `spec_authoring`·`risk_first_probe`를 포함한 gate별 `required|not_applicable|blocked` 판정과 이유를 출력한다. 보안·데이터 손실·접근성·race/coverage 안전 gate는 어떤 클래스에서도 유지한다. Claude/Codex/Gemini/OMP 파이프라인 문서와 executor·reviewer·spec-writer·planner 에이전트 지침에 같은 규칙과 병렬 작업 후 단일 병합 검증(인수 조건별 증거 기록)을 반영했다.

- **300줄 제한에서 주석 전용 줄을 제외한다** (2026-09-07): 파일 크기 게이트가 물리 줄 수 대신 코드 줄 수를 기준으로 판정한다. 새 `pkg/linecount`는 Chroma 렉서로 28개 확장자의 주석 전용 줄을 식별하며, 문자열·템플릿 리터럴·정규식·heredoc 안의 주석 표시는 내용으로 보고 그대로 센다. 빈 줄과 import, 코드 옆의 후행 주석이 있는 줄은 계속 센다. 렉서 실패나 미지원 확장자는 물리 줄 수로 되돌아가 파일을 실제보다 작게 보고하지 않는다. `auto check --gate`(worktree·staged 모두), 새 `go run ./cmd/source-lines` 게이트, `preflight-release.sh`, release prep hardening test, companionmanifest 소스 크기 테스트와 생성 규칙 문서가 같은 규칙을 적용한다. 물리 줄 수가 200 이하인 파일은 렉싱하지 않아 전체 트리 검사가 0.7초에 끝난다.

- **업데이트 대상과 진행 상태에 OMP를 명확히 표시한다** (2026-09-06): 기존에는 플랫폼 처리가 끝난 뒤의 `omp updated`만 표시해 대상·처리 중 상태를 알기 어려웠다. 이제 `auto update`가 전체 대상 목록을 먼저 보여 주고 각 플랫폼 처리 전에 진행 상태를 출력한다. 워크스페이스 사전 검증도 저장소·플랫폼별 시작을 알리며 OMP는 `OMP (Oh My Pi)`로 표시한다. 실제 업데이트 대상과 완료·실패 판정은 바꾸지 않는다. OpenCode와 OMP가 함께 있는 프로젝트, OMP 업데이트 실패, 쓰기 없는 workspace preflight를 회귀 테스트와 실제 CLI로 확인했다.

- **v0.50.116 (A27) 발행 완료** (2026-09-06): release `383500138`을 정식·immutable 상태로 발행했으며 예상 자산 15개를 확인했다. R2 서명 태그 객체는 `39101f97302267d052ed18b8aafa9ec23278c091`, 소스는 `fbe502c05f84d5eeb81b089b2344c47329ab4543`, tree는 `95ba04d8499b00af86f6794e38a4da1b6d497a6d`다. 실제 검증 cohort는 42/42 기록(20 task pairs, 40 provider calls, 294초), 14/14 gate 통과, token reduction 2335bp, compaction admission 8/20이었다(omp/17.2.7, openai-codex/gpt-5.6-sol). K3 evidence 태그는 `c3666d3f41179e2a8f9ca45fd08a130d64769f70`, report SHA256은 `d0f3cb4777f37a8e83da3f8640adb7338ca5e54ae372eaf15e530af41fa99d0e`, attestation SHA256은 `eed4aab7705dc460d84bee177066d3ab3d773dc09ab0800d201046bf4fddd4f6`이다. 보호된 릴리스 run `34019224937`은 태그 CI·보안·증거 검증, 빌드·서명·공증, immutable 자산 검증과 Homebrew Cask 발행까지 전부 통과했다. tap head는 `6a53f34d00bf53773973ec3925e8179c7f67165b`다. ruleset `22344447`은 sealed이며 배포 정책은 `59198991`이다. 발행 직후 첫 봉인 조회에는 불일치 진단이 있었으나, 원격 `bypass_actors: []`와 승인 전 strict `--sealed` 재검증 통과를 확인했다. 공개 v0.50.115→v0.50.116 canary run `34020839570`은 Darwin/arm64의 실제 릴리스 실행 파일과 공개 서명 installer를 검증하고 `admitted` receipt를 남겼다. 공개 arm64 archive digest는 `sha256:f3c7b2d148b370a7d200a3474ceb342f933c3adead08eca0044f63fbc8ed30bf`다.

- **표준 Balanced 역할 배치를 Claude Code와 Codex 네이티브 에이전트까지 통일한다** (2026-09-06): OMP의 기존 역할표를 재사용해 핵심 7개 역할(planner, architect, spec-writer, reviewer, security-auditor, debugger, deep-worker)은 Claude Fable 5.1/max와 Codex Astra/max로 생성한다. 나머지 Codex 역할은 Luna/max, Claude 구현·테스트는 Sonnet 5/max, 탐색·주석·검증은 Sonnet 5/high다. 기본 balanced 티어와 정확히 일치하는 이전 기본 배치는 새 표준을 따르며, 명시적으로 다른 역할 티어나 사용자 품질 프리셋은 보존한다. Claude YAML의 model/effort와 Codex TOML의 model/model_reasoning_effort를 실제 생성 파일에서 확인했다. Codex는 카탈로그를 읽지 못하면 요청 모델을 유지하고 미검증을 알리며, 관측한 카탈로그에서 모델·추론 강도가 거부되면 파일을 쓰기 전에 차단한다. 네이티브 멀티프로바이더 리뷰 기본값은 품질 모드와 관계없이 Fable 5.1/max와 Astra/max다. 정확한 과거 Claude 기본 argv만 갱신하며 사용자 pin·추가 플래그·backend:omp와 Ultra·주 세션 모델은 보존한다.

- **OMP 모델 설정을 `auto quality` 대화형 메뉴로 단순화한다** (2026-09-06): 긴 `platform omp profile apply` 명령 대신 `auto quality`에서 OMP, balanced/ultra, GPT/Claude를 차례로 고르고 16개 에이전트의 모델·추론 강도 표를 확인한 뒤 적용할 수 있다. `y`/`yes`를 입력하기 전에는 설정을 쓰지 않으며 Enter·`n`·EOF는 취소한다. 기존 프로필 검증과 적용·rollback 경로를 재사용하고, 공통 quality·멀티프로바이더 리뷰·에이전트별 지정값은 유지한다. OMP가 없는 프로젝트의 기존 quality 메뉴와 고급 명령도 유지한다. 실제 PTY에서 GPT 미리보기 취소와 Claude 적용·16역할 readback을 검증했다.

- **OMP readiness의 빠른 종료 시 RPC 응답 누락을 수정한다** (2026-09-06): 원격 CI의 mixed-install 검사에서 provider-free RPC 프레임이 누락됐다. `StdoutPipe`·`StderrPipe`를 직접 읽는 goroutine보다 `cmd.Wait()`가 먼저 끝나 pipe를 닫는 경합을 로컬 회귀 테스트로 재현했다. 빈 응답으로 실패한 실행은 0.04초여서 timeout을 늘려 해결할 문제가 아니었다. 출력 writer를 `exec.Cmd`에 연결해 `Wait`가 복사를 끝낸 뒤 반환하도록 바꿨다. process-group 종료, 출력 제한과 250ms `WaitDelay`는 유지한다. 수정 전 실패한 fast-exit 회귀 테스트는 수정 후 10회 실행의 총 320개 subprocess에서 원본 RPC 응답을 그대로 보존했다.

- **OMP balanced에 GPT·Claude 계열 선택과 에이전트별 모델 지정을 추가한다** (2026-09-06): `auto platform omp profile apply balanced --family gpt|claude`로 모드와 계열을 함께 선택하고, `--plan`으로 16개 에이전트의 요청·실제 모델, 추론 강도, 후보와 차단 사유를 설정 변경 없이 확인한다. `planner`·`architect`·`spec-writer`·`reviewer`·`security-auditor`·`debugger`·`deep-worker`는 GPT형에서 Astra `max`, Claude형에서 Fable 5.1 `max`를 사용한다. GPT형의 나머지는 Luna `max`; Claude형의 구현·테스트 그룹은 Sonnet 5 `max`, 탐색·주석·검증 그룹은 Sonnet 5 `high`다. 일반 reviewer도 선택한 계열을 따르며 별도 멀티프로바이더 리뷰의 모델·judge는 바꾸지 않는다. `--agent executor=openai-codex/gpt-6-astra:max`는 기존 후보 스키마를 재사용하는 `role_model_policy.agents`에 저장하고, `--agent executor=inherit`로 기본 배치에 복귀한다. 내장 프로필을 `profiles` 아래에 복제하지 않으며 명시적인 사용자 정의는 우선한다. 모델·추론 강도가 지원되지 않으면 적용 전에 차단하고, 명시적 fallback 체인이 없으면 native `retry.modelFallback`도 false로 기록한다. 의미 메타데이터가 없는 실제 OMP 카탈로그에서도 배포된 정확한 family 선언과 native selector·thinking의 교집합으로 재정의를 검증한다. `auto quality show`는 OMP 선택을 공통 quality와 별도로 표시한다. OMP ultra·독립 Claude/Codex 정책과 현재 워크스페이스 설정은 유지했다.

- **핀 거부를 판정 표로 바꾸고, doctor가 측정된 감소 판정을 말하게 한다** (2026-09-03): 업스트림이 며칠마다 올라가므로 `18.1.5`를 이름으로 거부한 가드는 확장되지 않았다 - 18.2.0이 그냥 지나쳐 또 cohort를 태울 상태였다. 세 상태를 구분하는 판정 표로 바꿨다: 사용 중(17.2.7), 측정됨·0bp(18.1.2/18.1.5), **미측정(그 외 전부)**. 거부를 해제하는 것은 편집이 아니라 측정이다. 그리고 더 실질적인 격차를 닫았다 - 릴리즈 핀은 **evidence 생산**을 지배하고 런타임은 운영자가 설치한 OMP를 쓴다(`observePipelineOMPVersion`은 자기 receipt와만 비교한다). 이 머신이 실제로 omp/18.1.10을 돌리고 doctor의 모든 capability가 통과하는데 압축 이득은 0으로 측정됐다. 이제 `auto doctor`가 `compaction.measured_reduction: reason=measured_zero_reduction`을 보고한다. 미측정 버전은 실패가 아니라 미지이므로 advisory이고 이유 문자열을 셋으로 구분한다.

- **SPEC 품질 게이트를 receipt 기반 applicability·exact-input 증거 재사용·repeat-discovery 감지·no-capture UX·lead-time telemetry로 완성한다 (#186 C/D/E)** (2026-09-06): 55efaf01의 A(probe gate)에 이어 나머지 제안을 runtime으로 닫는다. (C) `auto spec gates <SPEC> [--changed|--base]`가 변경 집합을 `doc_only|ui_only|security_or_data|multi_domain|general`로 결정적으로 분류하고 13개 gate(`risk_first_probe, build, unit_tests, integration, security, validation, data_loss, deterministic_oracle, accessibility, ux_verification, annotation, provider_review, doc_sync`)마다 `required|reusable|not_applicable|blocked` + 이유를 `{SPEC_DIR}/gate-applicability.json`에 쓴다. 필수 안전 gate 4개는 어떤 class에서도 `not_applicable`이 되지 않고, `accessibility`/`ux_verification`은 분류기가 UI 경로 부재를 판정했을 때만 NA다. `auto spec gates record --gate --status --inputs [--dynamic-deps]`가 입력 closure(정렬된 path+sha256, go.sum 같은 dynamic dep 포함)의 body-free evidence receipt를 남기고, `reusable`은 현재 트리에서 재계산한 closure가 정확히 같고 `status=pass`·`complete`·max-age(168h) 이내일 때만 부여된다 - 한 바이트 변경, dynamic dep 변경, 실패, partial, stale, 부재는 각각 이유를 달아 `required`다(회귀 테스트 matrix). 에이전트는 `reusable`을 스스로 부여하지 않는다. (C) SPEC 리뷰 verify 모드에서 prior checklist에 없지만 정규화 제목 또는 file:line이 이전 finding과 같은 것은 `repeat`으로 분류하고(scope lock 앞), 이전 revision과 SPEC 입력 해시가 같으면 `same_input_rereview`로 표시해 receipt에 `repeat_discoveries`/`repeat_discovery_count`/`same_input_rereview`/`discovery_repeat_detected`를 남긴다. 이 과정에서 `MergeFindingStatuses`가 provider 투표가 없는 finding을 전부 `open`으로 되살려 out_of_scope/deferred를 매 revision 부활시키던 결함과, verify merge가 prior와 내용이 같은 finding을 조용히 버리던 동작을 고쳤다. (D) `verify.capture: no-capture`(기본 `screenshot`, 그 외 값은 거부)를 두면 `pkg/qa/capture` conformance가 `dom_geometry, accessibility_tree, keyboard_navigation, state_transition` 네 oracle을 전부 요구하고 첫 누락을 `missing_no_capture_oracle:<kind>`로 실패시킨다; frontend-specialist/ux-validator/frontend-verify에 `No-Capture Contract` 분기를 넣어 screenshot 없이 UX PASS를 판정한다. (E) telemetry에 `milestone`(`first_vertical_slice`)·`action`(reread/rerun + reason)·`defect`(discovered/fixed phase, files, escaped, repeat)·`gate`·`estimate` 레코드와 phase `--depends-on` DAG를 추가하고, `auto telemetry leadtime [--run] [--baseline] [--json]`이 time-to-first-slice, phase DAG의 wall-clock critical path(병렬 phase 합산 금지), reread/rerun 사유별 횟수, discovery phase별 결함과 파일 수, repeat finding rate, escaped defects, 미해결 안전 gate(기록 없는 필수 gate는 `omitted`로 fail-closed), estimate 대비 실제를 body-free로 보고한다. `--baseline`은 first-slice/completion delta를 내고 escaped defects나 미해결 안전 gate가 늘면 `regression: true`로 exit 1이다. agent-pipeline/OMP/Claude/Codex/Gemini go 표면과 reviewer가 receipt를 소비하도록 갱신했고, plan/spec-writer 표면의 "`reusable` 무효" 문구는 receipt 규칙으로 바꿨다. OMP core skill ratchet은 345→392줄.

- **좌표를 A27 = v0.50.116으로 올린다** (2026-09-06): 발행된 A26(release `383249963`, tag object `058f0fd9`, source `77ae668b`, tree `e353a4bc`)을 상대로 `advance-release-coordinate.sh v0.50.115 A26 v0.50.116 A27`을 돌려 트리거·ref guard·asset 리터럴·ruleset·현재 릴리즈 검증기·Homebrew 브리지·phase resolver를 함께 옮겼다. 이력 파일은 덮지 않고 추가했다: `validate-source.sh`에 `A27_A26_ANCESTOR_SHA`와 `v0.50.116) A27` arm, `verify-public-key-lineage-coordinates.sh`에 A26 전임자 핀 11개(checksums `7b6bf3c5`, 아카이브 4개, darwin manifest 2개, tag object, commit, tree, release id)를 release `383249963` 자산에서 실측해 A27 분기를 더했다. tap 전임자는 `61ce41f9`/Cask blob `8223e90e`로 실측해 옮겼고 Formula는 그대로 동결이다. 지난 runbook이 지시한 대로 `upgrade-canary.yaml` 전임자 블록(release id, tag object, commit, tree, darwin arm64 digest `7765aa3e`)도 실측 표에 넣었다. 진단 라벨 drift도 함께 고쳤다: `verify-current-release.sh`·`build-omp-context-candidate.sh`·`publish-release-coordinates.sh`(tag annotation `A23` 포함)·`verify-release-prep-lock.sh`·`homebrew-formula-bridge-recovery.yaml`이 아직 A23/A24를 말하고 있었고, `preflight-release.sh`의 전임자 기본값은 두 좌표 뒤(`v0.50.113`)에 머물렀으며 마지막 안내는 실제로는 R2 서명되는 태그를 "unsigned"라고 적었다. OMP pin은 `omp/17.2.7` 그대로다.

- **brainstorm/idea provider를 read-only로 격리하고 worktree 변경을 `workspace_mutation_detected`로 막는다 (#108)** (2026-09-06): `auto orchestra brainstorm`(그리고 이를 호출하는 `idea`)의 native subprocess는 provider argv를 그대로 쓰고 `cmd.Dir`도 두지 않아 repo cwd를 상속했다 - Codex 기본값은 `--sandbox workspace-write`였고 pane 경로는 Claude에 `--dangerously-skip-permissions`까지 붙였다. 이제 `plan`에만 있던 read-only argv 투영(Claude `--permission-mode plan --safe-mode`, Codex `--sandbox read-only --ephemeral`, Gemini `--mode plan --sandbox`)을 brainstorm participant와 judge에도 적용하고, `--context`가 없으면 `autopus-brainstorm-*` 임시 디렉터리를 provider cwd로 써서 repo를 노출하지 않으며(`--context`면 repo cwd + read-only), read-only 실행에서는 pane도 bypass 플래그를 붙이지 않는다. 실행 전후 `git status --porcelain -z` 스냅샷을 비교해 (path,status) delta가 있으면 `workspace_mutation_detected: ... (N files): <paths>`로 실패시키고 파일은 되돌리지 않는다(기존 WIP 보존). provider receipt에 `command`/`cwd`/`pid`/`sandbox_mode`/`started_at`/`ended_at`, run receipt에 `workspace{root, snapshot_before/after{entries,sha256}, mutation_detected, changed_files, status}`와 `quorum_usable`을 기록하고 실패 진단 artifact에도 receipt를 내장한다. quorum 메시지의 usable 분자는 결정에 쓴 값(`countConfiguredUsable`)을 그대로 쓴다(Gemini 성공·Codex timeout·judge 성공은 `usable 1/2, required 2`). guard가 완료를 관측해야 하므로 brainstorm은 더 이상 자동 detach하지 않는다. 실제 sandbox 차단은 provider 자체 기능이므로 하네스는 argv와 mutation 감지까지 증명한다. 실행 fixture 테스트는 `TestOrchestraBrainstorm_`으로 `PROCESS_HEAVY_TESTS`에 격리했다.

- **`/auto` 전용 rule 4종을 `skill-scoped`로 재분류해 Claude 상시 컨텍스트에서 뺀다 (#185-A)** (2026-09-06): `spec-quality`·`doc-storage`·`context7-docs`·`techstack-freshness`(합계 38 KB, 보고자 기준 상시 로드의 52%)는 `/auto plan|go|idea|sync` 안에서만 참조되는데 `.claude/rules/autopus/`에 있어 매 세션 주입됐다. frontmatter `skillScoped: true`가 새 class `skill-scoped`를 만든다(우선순위 hook-fired > skill-scoped > paths-scoped > always; `condition`/`globs`/`alwaysApply`와 결합은 거부). 본문은 hook-fired와 같은 `.claude/hooks/autopus/conditional/<name>.md`로 옮기되 manifest/dispatcher 항목은 만들지 않고, Claude 산출 markdown(skills·agents·commands·CLAUDE.md)의 `.claude/rules/autopus/<name>.md` 참조는 `prepareFiles` 마지막 seam 한 곳에서 relocated 경로로 다시 쓴다. `auto update`는 기존 설치의 stale baseline 사본 4개를 prune한다(실측: `.claude/rules/autopus/` 54,930 → 15,757 bytes). `auto rules list`는 `skill-scoped`와 목적지를 보여 준다. 다른 플랫폼 배치는 그대로다(`@import`는 frontmatter를 벗기고 OMP는 `description`만 남긴다).

- **`auto rules fire|sticky`가 git이 아닌 프로젝트에서도 root를 찾고, `fire`도 미해결을 알린다 (#185-B)** (2026-09-06): 두 dispatcher는 `.claude`/`.git` 디렉터리만 root 증거로 받고 `$HOME`은 검사 전에 거부해, `autopus.yaml`만 있는 디렉터리(홈 포함)에서 `sticky`는 `project_root_unresolved`, `fire`는 아무 출력 없이 exit 0으로 끝났다. 이제 regular(non-symlink) `autopus.yaml`을 가진 디렉터리는 `$HOME`이어도 root로 인정한다(`~/.claude` 거부는 유지 - Claude 사용자 설정 디렉터리이지 프로젝트가 아니다). `fire`는 unresolved 시 stderr 한 줄 `conditional-rules project_root_unresolved`를 쓰고 exit 0을 유지하며, root는 있는데 manifest가 없는 경우는 전과 같이 조용하다.

- **`auto doctor`가 PATH의 `auto`가 Autopus Desktop 런처 shim임을 진단하고 관리 바이너리 경로를 안내한다 (#164)** (2026-09-06): Desktop이 `~/.local/bin/auto`를 `--autopus-managed-adk-cli-broker`로 exec하는 셸 shim으로 바꾸고 broker가 `managed_adk_broker_current_slot_rejected`(exit 126)로 거절하면 사용자는 CLI에 닿을 길을 안내받지 못했다. 새 check `doctor.launcher.desktop_shim`은 `exec.LookPath("auto")` 대상의 앞 4 KiB에서 런처 marker를 읽어(실행하지 않음) `[WARN]`으로 shim 경로, `~/Library/Application Support/co.autopus.desktop/managed-adk/current/auto` 존재 여부, 직접 실행/alias 우회, broker 거절 시 복구를 출력한다(advisory - 최종 verdict는 바꾸지 않음; JSON은 `severity: warning`, `status: warn`, envelope warning `desktop_managed_launcher`). README/README.ko에 같은 복구 절차를 적었다. 실제 Go 바이너리나 그 symlink는 shim으로 보지 않는다.

- **plan.md에 Risk-First Integration Probe를 필수화하고 fan-out 전 Phase 1.9 probe gate와 gate applicability 어휘를 넣는다 (#186 전진)** (2026-09-06): 통합 결함이 구현 fan-out 뒤에 늦게 발견되는 문제(제한 권한 API 기동, 브라우저→BFF→API 왕복, 요청 진행 중 logout 같은 상태 경계)에 대해 `auto spec new` scaffold가 `## Risk-First Integration Probe` 표(`assumption_id | class | risk | boundary | input | oracle | isolation | status | reason | evidence`, 1-3행, `class` ∈ `requirement_invariant|implementation_assumption|verified_fact`, `status` ∈ `PASS|FAIL|not-run`)를 만들고 `auto spec validate --strict`가 행 수·status enum·reason 필수·`PASS`의 evidence 필수를 결정적으로 검사한다(`not-run`은 PASS로 승격 불가). spec-writer 계약(3.35)과 spec-quality `Q-COMP-08`이 작성/자체검증을, Claude/Codex/Gemini/OMP의 `/auto go`와 agent-pipeline이 `Phase 1.9: Risk-First Probe Gate`(실행 가능한 `not-run` 행 실행, high/critical FAIL은 1회 재계획 뒤 사용자에게 표면화, `not-run`은 handoff에 한계로 명시)를 Phase 2 앞에 소비한다. 모든 phase gate는 `required | not_applicable | blocked` + 이유를 남기며, exact-input 증거 재사용 엔진이 없으므로 `reusable`은 의도적으로 유효값이 아니다. 필수 안전 gate는 `not_applicable`이 될 수 없고, 참조 소스가 없는 @AX annotation 같은 보조 단계는 `blocked` + fallback으로 보고한다. deterministic `--workflow` Route A/Team 계약은 바꾸지 않았다. 부수 발견: `skillScoped` frontmatter로 spec-quality가 200줄을 넘자 리뷰 프롬프트의 checklist가 200줄에서 head-trim되어 Q-COH-03 FAIL 기준이 조용히 빠졌다 - checklist 예산을 `ResolveAuxTotalBudget`(단일 예산 권위)로 돌려 canonical checklist를 전부 주입한다. 완료 SPEC `SPEC-ORCH-024`는 새 필수 섹션 때문에 `--strict`에서 실패하며 과거 문서는 소급 편집하지 않았다.

- **v0.50.115 (A26) 발행 완료** (2026-09-05): release `383249963`(immutable, 15 assets), tag object `058f0fd9`, source `77ae668b`, evidence tag `omp-context-evidence-v0.50.115`(20/40, 14/14 gate, reduction 2335bp, compaction 8/20, omp/17.2.7, openai-codex), K3 attestation, Homebrew Cask `61ce41f9`, ruleset `22334869` sealed. 기록: `docs/runbooks/release-v0.50.115.md`.

- **좌표를 A26 = v0.50.115로 올린다** (2026-09-05): 발행된 A25(release `382345734`, tag object `7667c522`, source `a6d199fb`, tree `61dad3b6`)를 상대로 `advance-release-coordinate.sh v0.50.114 A25 v0.50.115 A26`을 돌려 트리거·ref guard·asset 리터럴·ruleset·현재 릴리즈 검증기·Homebrew 브리지·phase resolver를 함께 옮겼다. 이력 파일은 덮지 않고 추가했다: `validate-source.sh`에 `A26_A25_ANCESTOR_SHA`와 `v0.50.115) A26` arm, `verify-public-key-lineage-coordinates.sh`에 A25 전임자 핀 11개(checksums, 아카이브 4개, darwin 아카이브 내부 manifest 2개, tag object, commit, tree, release id)를 release `382345734`에서 실측해 A26 분기를 더했다. tap 전임자는 `7ea4a82e`/`01f5123f`로 실측해 옮겼고 Formula는 그대로 동결이다. `upgrade-canary.yaml`의 전임자 tree 핀이 A22의 tree(`79d97a64`)로 두 번의 이동 동안 굳어 있던 것을 A25 tree로 바로잡았다. Go/셸 테스트는 A26을 shipped로, A25는 accumulate 단언으로 남긴다. `release_lineage_phases_test.go`가 300줄을 넘어 좌표 표 대조 테스트를 `release_lineage_phase_table_test.go`로 분리했다. OMP 핀은 `omp/17.2.7` 그대로다.

- **process-heavy flaky의 근본 원인을 고치고 pkg/processprobe를 격리 목록에서 뺀다** (2026-09-05): `go test ./...` 병렬 실행에서만 터지던 `TestOutputLimited_StreamOverflowTerminatesProcessGroup`·`TestOutputSuccessDoesNotTerminateProcessGroup`은 macOS가 처음 실행되는 실행 파일마다 최초 실행 평가(syspolicyd/XProtect)를 시스템 전역으로 직렬화해(파일당 약 190ms) 그 큐 대기가 테스트 시계에 들어가는 것이 원인이었다(K=24 동시 실행 재현: 24/24 red → 0/24). fixture 스크립트를 직접 exec하지 않고 이미 평가된 `/bin/sh`에 넘겨 비용을 없앴다. Makefile에 근본 원인을 적고 두 테스트를 `PROCESS_HEAVY_TESTS`에서 제거했다. fixture 경로를 직접 exec해야 하는 나머지 프로브 테스트는 계속 격리한다.

- **SPEC 리뷰 용어를 도메인 모델 시험 결과대로 정리한다** (2026-09-05): review.md의 judge 블록 라벨을 `**Judge Verdict**`로 바꿔 안전 정규화 뒤의 `**Verdict**`(Review Verdict)와 구분하고, CLI의 receipt 안내를 `Review receipt`로 바꾼다(승격이 막힌 실행에도 남는 receipt이므로). `ProviderStatus`는 reviewer 행만 담고 judge는 별도라는 점, `ExecutedBackend`에 `omp`가 있다는 점, 무결성 검사의 단위가 round가 아니라 revision이라는 점을 주석으로 고정했다.

- **새 스킬 5종을 실제 과제로 시험하고 그 피드백으로 다듬는다** (2026-09-05): grilling(3라운드 8질문 인터뷰), domain-modeling(SPEC 리뷰 도메인 CONTEXT.md 초안, 용어 모순 8건), codebase-design(리뷰 서브시스템 모듈 4개 depth 평가·deepening 후보), debugging(process-heavy flaky 테스트의 원인 — macOS 최초 실행 평가의 전역 직렬 대기 — 를 루프·차등 실험으로 특정), review 두 축(SPEC-OMP-006 diff)을 돌려 얻은 피드백을 반영했다: grilling에 materiality 규칙·한 메시지 라운드·`confirm/adjust/stop` 게이트·`Grilling Summary` handoff·`--auto` skip 표기, domain-modeling에 적용 보류 모드·역할 정의·모순 기록 템플릿·소유 위치 규칙, codebase-design에 암묵 입력 점검표·삭제 테스트 기록·adapter 계수 규칙·위임 불가 fallback, debugging에 flaky 테스트 스트레스 루프·재현율 단위·무수정 관찰·환경 축 최소화·가설별 찬반 증거, review에 `task` 부재 시 부모 위임·범위 우선순위·강제 분류·요구사항별 판정 근거. 두 축 리뷰가 잡은 SPEC-OMP-006 결함 2건(provider 오류 미리보기가 240자를 넘고 다중바이트를 자름; 모델 드리프트 뒤 빈 출력이 드리프트를 가림)도 고쳤다.

- **mattpocock/skills를 참고해 스킬 5개를 추가하고 4개를 보강한다** (2026-09-05): `grilling`(design tree·frontier 라운드 인터뷰), `domain-modeling`(루트 `CONTEXT.md` glossary, ADR 대신 Lore), `codebase-design`(deep module 어휘·삭제 테스트·deepening·design-it-twice), `wait-what`, `resolving-merge-conflicts`를 새로 넣고, `debugging`에 피드백 루프 우선(red-capable·deterministic·fast)·가설 3~5개·`[DEBUG-xxxx]` 계측·정리 규율을, `tdd`에 사전 합의 seam·안티패턴(구현 결합·동어반복·수평 슬라이스)·루프 규칙을, `review`에 Standards/Spec 두 축 병렬 리뷰와 Fowler smell baseline을, `writing-skills`에 에이전트용 문서 작성 원칙(context pointer, 정보 계층, leading word, 가지치기)을 더한다. planner/spec-writer/architect 에이전트가 새 스킬을 참조한다. 출처와 MIT 고지는 `THIRD_PARTY_NOTICES.md`.

- **doctor가 SPEC-OMP-005 role reference(`model: '@autopus_<agent>'`)를 malformed로 오판하지 않는다** (2026-09-05): `.omp/agents/*.md`의 selector 검증이 `@`로 시작하는 role 참조를 `model_malformed`로 실패시켜 워크스페이스 doctor에 16건의 거짓 오류가 났다. role 참조는 `^@[A-Za-z0-9_][A-Za-z0-9_.-]{0,63}$`로 받아들이고 실제 투영은 model-routing doctor가 검증한다.

- **SPEC 리뷰 provider를 OMP RPC read-only 세션으로 실행하고 judge 판정 단계를 추가한다 (SPEC-OMP-006)** (2026-09-05): `orchestra.providers.<name>.backend: omp`는 외부 CLI 대신 private OMP RPC 프로세스(`--no-session --no-extensions --no-skills --no-lsp --tools <allowlist> --config <hardening overlay>`)에서 리뷰를 실행하고, `set_model`/`set_thinking_level`로 모델·thinking을 고정한다. argv `--tools`는 built-in만 제한하므로 세션 `get_state.dumpTools`를 읽어 allowlist 밖 도구(MCP/custom/extension)가 보이면 프롬프트 전송 전에 fail-closed한다. `agent_end.messages`의 assistant `stopReason=error`는 `provider_error`(status·message)로 분류하고 transient status(429/529/5xx)는 같은 pin의 새 프로세스로 최대 3회 재시도하며, 응답 `provider/model`이 pin과 다르면 `provider_model_error`로 거부한다. 리뷰어 3자 합의 뒤 judge(`spec.review_gate.judge`)가 finding을 accept/reject/merge하고 receipt에 `judge` 블록과 provider별 `executed_backend`를 남긴다. `RunOrchestra` 전략 6종도 `ProviderBackends`로 같은 라우팅을 탄다. dogfood: 3 provider `executed_backend=omp`, judge PASS 69/69.

- **project-managed 모드를 떠날 때 `.omp/config.yml`을 ledger preimage로 되돌린다** (2026-09-05): SPEC-OMP-005 실검증에서 hand-written overlay 프로필로 전환하자 관리 키는 `.omp/config.yml`에 남고 ownership ledger만 prune돼, project-managed로 되돌릴 때 `managed_key_conflict: prior fingerprint mismatch`로 막혔다. `migrateOMPLegacyBridgeConfigAt`가 config 파일을 prune 집합에서 항상 빼고 legacy 마커 문서만 처리했기 때문이다. `Update`가 `Clean`과 같은 preimage 복원(`releaseOMPProjectManagedConfigAt`)을 수행해 파일이 원래 없었으면 지우고 있었으면 원본 바이트로 되돌린다. 드리프트한 config는 `Clean`처럼 fail closed한다. 워크스페이스에서 project-managed→overlay→project-managed 왕복이 byte-identical로 돌아오는 것을 확인했다.

- **OMP 모델 라우팅을 에이전트별 커스텀 역할 16개로 바꾼다 (SPEC-OMP-005)** (2026-09-05): SPEC-OMP-003의 native role 접기는 OMP 제약이 아니라 설계 선택이었다 - 실측으로 `--model @autopus_executor`가 `modelRoles` 키만 있으면 해석됨을 확인했다. 접기는 두 부작용을 냈다: debugger/deep-worker(fable)가 `task`를 공유해 executor가 OMP에서만 fable로 승격됐고, `default`/`tiny`/`smol`/`commit`이 프로젝트 관리 대상이 되어 사용자 전역값(백그라운드용 luna 등)을 덮었다. 이제 에이전트마다 `autopus_<agent>` 역할을 투영하고 native 키는 기록하지 않는다. capability 레이어는 family diversity와 hand-written 프로필 기본값으로 남고, 프로필 `agents.<name>.candidates`가 에이전트 전용 후보를 받으며 built-in 파생은 max-wins 없이 에이전트 티어를 그대로 쓴다. native role 상수와 `OMPNativeRoleCapability`는 제거했다. 실측(autopus-workspace): `.omp/config.yml` native 키 0/`autopus_*` 16, 전역 `tiny=luna:max` 복귀, RPC 해석 정확, doctor `supported/fresh`. 역할 16개 직렬 readback이 doctor 20s 데드라인을 넘겨 `projection_mismatch`가 났던 것은 readback을 4-way 병렬로 바꿔 해결했다(`auto update` 22s→12s). 어제 4단 티어 커밋의 "go test ./... 전체 통과" 주장은 출력 절단으로 internal/cli 실패 12건을 놓친 것이었다 - 그 Codex 기대값(orchestra Astra, fable 에이전트 Astra/max)도 이 변경에서 바로잡았다.

- **모델 티어를 4단(`fable > opus > sonnet > haiku`)으로 재정렬하고 OMP built-in 프로필을 혼합 프로바이더로 확장한다** (2026-09-05): Claude Fable 5.1(`claude-fable-5-1`, $10/$50)과 GPT-6 Astra(`gpt-6-astra`)가 나오면서 3단 티어로는 최상위 모델을 표현할 수 없었다. `fable` 티어를 quality 프리셋·Claude effort(`fable`→`max`)·Codex 프로필(`fable`→Astra/`max`, `opus`→Sol/`xhigh`, supervisor/orchestra→Astra)·Gemini 표(`gemini-3.1-pro`/`gemini-3.8-flash`, 2.5 세대 제거)·worker routing 기본값·cost 가격표·workflow 안전목록·`LegacyTierRoute`에 관통시켰다. 기본 프리셋은 ultra=추론 코어 7개 fable + 나머지 opus, balanced=planner/architect/security-auditor fable + 구현·리뷰 opus + 나머지 sonnet이며, Codex ultra의 "전부 Sol, 3개만 max" 특례는 티어가 결정하도록 제거하고 opus 하한만 남겼다. OMP built-in `role_model_policy.profile`은 `family`(anchor: `anthropic`|`openai`)와 `config_mode`(`overlay`|`project-managed`)를 받아 anchor 사다리에서 파생하고 `independent_dissent`(advisor)만 반대 family로 보내며, omp/18.1.10 카탈로그에 family/capabilities 필드가 없어 strict trust로는 apply가 실패하므로 operator-attested·required 라우트로 바뀌었다. 같은 이유로 발견한 버그 하나 - omp/18.1.x `config get`은 `--config` 오버레이를 무시하고 `PI_CONFIG_FILES`만 존중해 activation readback이 `retry.fallbackChains` 불일치로 죽었다. 프로브 프로세스가 `--config` 경로를 환경으로도 전달하도록 고쳤다. 실측: autopus-workspace에서 `auto update`가 `.omp/config.yml`에 modelRoles 10개와 fallback chain 3개를 project-managed로 기록했고 doctor가 `profile=ultra receipt=valid`로 16 역할 전부 supported를 냈다.

- **18.1.5는 측정 가능한 context 감소를 내지 않는다 - 비교 실측으로 확정** (2026-09-03): 같은 플랜 생성기, 같은 20 task pair, 같은 게이트웨이·모델로 OMP 바이너리만 바꿔 연속 실행했다. **17.2.7: 압축 8회, 중위 감소 2000bp 통과. 18.1.5: 압축 2회, 중위 감소 0bp.** 게이트 진단이 정확히 말한다 - `compactions=2/2`로 최소치는 만족했고 pair·AB/BA·integrity·security·quality·fallback·rollback 전부 통과했으며 실패는 `median_reduction_bp=0/2000` 하나다. 이로써 두 선택지가 모두 닫혔다. 워크로드를 무겁게 만드는 길은 죽었다 - 18.1.5가 17.2.7에 8회 압축과 통과 중위값을 주는 **동일 워크로드**를 돌렸다. oracle 완화는 더 나쁘다 - 조금 덜 줄이는 버전을 받는 게 아니라 attested 지표에서 **0을 줄이는** 버전을 받는 것이다. `MinReductionBasisPoints != 2000`이 검증기 하드 상수인 이유가 그것이다. 따라서 하네스 변경이 아니라 업스트림 질문이며, 핀은 omp/17.2.7에 머문다. 게이트 진단을 영구화하고 `omp_context_promotion_report_cohort.go`를 205+102줄로 분할했다.

- **omp/18.1.x의 compaction 거부 클래스를 인식하고, 남은 벽이 oracle임을 밝힌다** (2026-09-03): 고친 진단이 독립 cohort 한 번(provider 호출 6건)으로 답을 냈다 - `error="snapcompact would not reduce context locally."`, `pre_acked=true`, `post_acked=false`. `strings` 비교로 출처도 확정했다: 17.2.7엔 **없고** 18.1.2/18.1.5엔 6건씩 있다. 즉 18.1.x가 거부 클래스를 추가했고, 그것은 프로토콜 위반이 아니라 "이미 최소"라는 뜻이다. 게다가 18.1.x는 pre-compaction 훅을 쏜 **뒤** 이득을 판단하므로 거부가 pre-ACK와 함께 도착해 no-op 분기가 두 번 막혔다. 세 거부 문구를 모두 인식하고 pre-ACK를 허용하도록 고쳤다(no-op 증명은 그대로 - transcript와 idle state를 다시 읽어 불변을 요구한다). 실측 결과 독립 cohort가 6에서 멈추는 대신 **42/42 완주**한다. 그런데 한 단계 뒤 `cohort gates failed`에서 막힌다: 게이트가 `compactionCount >= 2`와 median reduction ≥ floor를 요구하는데, 18.1.x가 모든 압축을 이득 없음으로 거부하면 증명할 감소가 없다. 이것은 고칠 버그가 아니라 제품 경계이므로 SPEC이 필요한 정책 결정으로 남긴다. 적응 자체는 유지한다 - 정당한 거부가 프로토콜 위반으로 읽히면 안 되고, 17.2.7은 새 문구를 내지 않아 동작이 바뀌지 않으며, 실패가 이제 정직한 게이트에 떨어진다.

- **v0.50.114 발행 완료, 릴리즈 워크플로가 처음으로 전부 초록** (2026-09-03): A25 = v0.50.114가 발행됐다 - release `382345734`, 자산 15개, immutable, 태그 객체 `7667c522`, 소스 `a6d199fb`, tap `7ea4a82e`. cohort가 42/42로 통과해 omp/17.2.7에서 reduction floor가 유지됨을 확인했다. v0.50.113은 발행은 정확했지만 Homebrew 읽기 경합으로 run이 빨갰고, 그 재시도 수정이 이번에 효과를 냈다. omp/18.1.5 시도는 좌표가 아니라 25분과 provider 호출 6건을 썼다 - canary가 tagging 전에 돌기 때문이다. 발행된 자산으로 설치 바이너리도 갱신했고 sigstore 검증(`Verified OK`)과 digest 일치를 확인했다.

- **omp/18.1.5를 실측으로 비호환 판정하고 핀을 되돌린다** (2026-09-03): v0.50.114 시도가 로컬 게이트·CI·preflight를 전부 통과한 뒤 cohort 안에서 fail-closed됐다 - `observe-session call 6 failed closed: managed active OMP manual compaction response is invalid`, `transcript_records=7/42`. **태그는 생성되지 않았고 좌표는 살아남았다** - canary가 tagging 전에 돌기 때문에 잘못된 핀의 비용은 좌표가 아니라 25분과 provider 호출 6건이다. 이 실패가 증명한 것: active policy identity의 `snapcompact-image-schema=omp-v17.2.7`은 장식이 아니고 manual compaction 응답 형태가 버전에 결합돼 있다. 18.1.5는 그것을 바꿨는데 `negotiate_protocol`은 여전히 v2를 광고하므로 핸드셰이크 probe로는 볼 수 없다 - manual compaction은 이력이 있는 실제 provider 세션이 필요하다. 핀을 17.2.7로 되돌리고, `advance-omp-pin.sh`가 18.1.5를 관측 근거와 함께 이름으로 거부하게 했다. 경계를 명시했다: **핸드셰이크 probe는 실행 계약을, cohort는 compaction 계약을 증명한다.**

- **좌표를 A25 = v0.50.114로 올리고 이력 파일 분류를 고친다** (2026-09-03): 발행된 A24를 상대로 좌표를 처음 올리면서 `advance-release-coordinate.sh`의 근본 결함이 드러났다 - 이력 파일을 치환 대상에 넣어 **발행된 A24 행을 덮었다**. `produce-public-key-receipt.sh`의 `v0.50.113 0.50.113 A24` 행이 `v0.50.114 0.50.114 A24`가 되고, `validate-source.sh`의 phase arm과 `A24_TAG`도 같은 방식으로 사라졌다. 치환은 **소각 좌표에만** 맞다. 이제 스크립트가 `gh api releases/tags/<FROM>`으로 발행 여부를 실측해 갈라진다: 발행됐으면 이력을 보존하고 새 phase 선언을 손으로 요구하며(전임자 핀은 불변 릴리즈에서 측정해야 하므로), 미발행이면 제자리 이동한다. A24 신뢰 핀 9개(checksums, 아카이브 4, manifest 2, tag object, tree)를 release 381657693에서 실측했고, tap 전임자도 실측한 `166e3efc`/`120056555d09`로 옮겨 렌더가 발행 바이트와 일치함을 확인했다. `pipelineOMPActivePolicyIdentity`가 바뀌어 파생 digest도 재측정했다(`f9eecd3d`).

- **OMP 핀을 omp/18.1.5로 올린다** (2026-09-03): `advance-omp-pin.sh`로 5개 파일을 함께 옮겼다. 후보가 먼저 계약을 증명했다 - digest 실측 `7e6c52be`, 자체 보고 `omp/18.1.5`, RPC 핸드셰이크가 managed protocol v2 광고. 첫 실사용에서 가드 밖에 있던 두 곳이 드러났다: `release-exec-smoke-hardening-test.sh`가 shipped materializer의 URL과 digest를 assert하는데 대상 목록에 없었다(이제 둘 다 추가), 그리고 `execsmoke/verified_exec_test.go`의 픽스처 7곳이 `omp/17.2.7`을 리터럴로 담아 `pinnedOMPVersion`과 어긋났다 - 리터럴 대신 상수에서 만들도록 바꿔 다시 표류하지 않는다. 릴리즈 하드닝 11/11 통과. reduction floor는 아직 미측정이며 `--apply`의 cohort가 판정한다.

- **파싱 계약을 타이밍 계약으로 바꿔놓던 프로브 예산을 고친다** (2026-09-03): `TestLatestCLIContract_MixedInstall/OMP_native_provider-free_surface`가 CI에서만 실패하며 모든 capability를 `response_missing`으로 보고했다. `ProbeOMPReadiness`의 기본 예산 5초는 `auto doctor`의 UX 경계로 타당하지만, 그 테스트는 실제 `/bin/sh` 픽스처를 스폰하고 공유 러너가 포화되면 5초를 넘긴다. 검사 대상은 프레임 파싱과 capability 유도이지 지연 시간이 아니므로 테스트에만 90초를 고정했다. 프로덕션 경계는 그대로다. 형제 테스트는 in-process `Runner`를 주입해 subprocess가 없어 영향이 없다.

- **v0.50.113 발행 완료, Homebrew 발행 후 검증의 경합을 고친다** (2026-09-03): A24 = v0.50.113이 발행됐다 - 자산 15개, immutable, draft 아님, release `381657693`, 태그 객체 `158269c057e3e45f0a2d5353a1fb2992878bc9f3`, 소스 `bc2147a8`. Homebrew tap도 올바르게 발행됐고(`166e3efc`, Cask digest가 발행 자산과 일치) 그런데 릴리즈 job이 빨갛다. 발행 직후 contents API가 이전 blob을 돌려주는 최종 일관성 경합이다 - tap head는 02:01:47, 검증 실패는 02:01:49였다. 발행된 바이트를 검증하는 것이 그 블록의 목적이므로 검사를 약화시키지 않고 읽기를 최대 10회 3초 간격으로 재시도한다. ref head 검사는 이미 우리가 쓴 커밋임을 증명한다.
- **OMP 핀 표류를 가드로 막고 이동을 한 명령으로 만든다** (2026-09-03): oh-my-pi가 며칠 사이 v17.2.7 -> v18.0.11 -> v18.1.2 -> v18.1.4 -> v18.1.5로 올라가는데, 핀은 파생 불가능한 7곳(셸 리터럴 2, 다운로드 URL, staging 경로, execsmoke의 Go 상수, active policy identity의 라벨)에 손으로 박혀 있었고 **합치 가드가 없었다** - 릴리즈 좌표를 태운 것과 같은 구조다. `TestOMPPinAgreesEverywhere`가 7곳이 어긋나는 순간 실패하고, `TestOMPPinDigestIsDeclaredExactlyOnce`가 digest 사본을 금지하며, `advance-omp-pin.sh`가 함께 옮긴다. 스크립트는 후보 바이너리가 계약을 증명하기 전에는 아무것도 옮기지 않는다: 자산 digest 실측, 자체 보고 버전 일치, 그리고 RPC 핸드셰이크가 managed protocol v2를 광고하는지 확인한다(`initializeManaged`가 런타임에 요구하는 것과 같은 조건). v18.1.5 대상 dry-run으로 실측 검증했다. 핀이 실제로 사는 것은 좁다 - 프로토콜 계약은 이미 런타임 협상이 집행하고, 핀은 evidence가 이름 붙일 실행 파일을 릴리즈 전에 선언한다.

- **ETXTBSY 재시도를 호출자 timeout으로 묶는다** (2026-09-02): `TestProbeModelCatalogRetriesTextFileBusy`가 CI에서만 실패했다. 재시도가 5회 × 10ms = 40ms 고정 예산이고 테스트는 실행 파일을 25ms 잡는데, 부하 걸린 러너에서 25ms 해제가 40ms 이후로 밀리면 진다. ETXTBSY는 다른 프로세스가 실행 파일을 쓰기로 여는 동안만 지속되므로 고정 횟수로 예측할 수 없다. 시도 상한을 없애고 이미 존재하는 호출자 timeout이 경계가 되게 했다. 프로덕션에서도 더 정확하다.

- **tip의 CI 실패 2건을 닫는다** (2026-09-02): 새 CI 게이트가 `set -- $listed`로 개수를 셌고 shellcheck가 SC2086으로 3곳을 잡았다. 억제 대신 `read -ra`로 배열을 만들어 인용 없는 확장을 없앴다. SKIP 스캔의 `for name in $(...)`도 `while IFS= read -r`로 바꿨다(SC2013). sticky rule 쌍은 rule 본문 교정으로 4492 -> 4628 바이트로 자랐다. aggregate 상한 6000은 그대로이고 여유 1372 바이트로 온전히 주입되므로, 상한이 아니라 tripwire 핀을 실측값으로 옮기고 SPEC REQ-STICKYRULE-FIRE-05과 research에 재측정을 기록했다.

- **실수로 발행한 진행 중 작업을 커밋에서 되돌린다** (2026-09-02): 앞 커밋에서 `git add -A`를 써서 다른 작업의 미커밋 WIP 65개 파일(agents/templates 콘텐츠, `pkg/config` strict 로더)이 함께 발행됐다. strict 로더는 `LoadPreview`가 미지 키를 거부하게 만드는데, `TestSaveQualityProviderPreservesRawConfig` 등 CLI 계약 3건은 같은 `LoadPreview`로 미지 키(`future_extension`)가 라운드트립에서 보존되기를 요구한다. 두 계약은 같은 함수에서 양립할 수 없고, 이는 오타 안전성과 상위 호환성 사이의 제품 결정이라 소유자에게 남긴다. 해당 65개 파일을 커밋에서 되돌리고 내용은 워킹트리 미커밋 상태로 복원해, 실수 이전 상태로 되돌렸다. 내 변경(`pkg/qa/report/render.go` errcheck, runbook 이어가기)은 그대로 유지한다.

- **runbook을 v0.50.113으로 이어가고 남은 errcheck를 정리한다** (2026-09-02): runbook은 이름을 옮기고 소각 이력을 안에 남기는 기존 규약을 따랐다 - v0.50.111 runbook이 v0.50.110 소각을 담고 있는 것과 같다. `docs/runbooks/release-v0.50.112.md`를 `release-v0.50.113.md`로 옮기고, 소각 배너는 112 객체를 계속 가리키게 두고 나머지 좌표만 113으로 옮겼다. CI lint가 `pkg/qa/report/render.go`의 `os.Remove` 3건을 잡았고 `sanitize.go`와 같은 방식으로 명시적으로 버렸다. 저장소 전체의 `os.Remove` 호출을 전수 확인해 남은 곳이 없음을 확인했다.

- **A24 좌표를 v0.50.113으로 확정하고 좌표 이동의 빈틈을 메운다** (2026-09-02): 소각된 v0.50.112 대신 A24 = v0.50.113을 phase 표에 넣었다. 소각 좌표는 표에서 생략하는 것이 기존 규약이다 - v0.50.110, v0.50.75~76이 그렇게 부재한다. 이동 과정에서 좌표를 담고도 이동 대상 목록에 없던 파일 4개를 찾았다: `validate-source.sh`의 phase case arm, `verify-public-key-lineage-coordinates.sh`의 `A24_TAG` 쌍, `produce-public-key-receipt.sh`의 표 행, `verify-current-release-signatures.sh`의 `COSIGN_IDENTITY`. 넷 다 이제 `advance-release-coordinate.sh`의 대상이다. `validate-source.sh`의 annotated-tag 게이트는 A2~A23만 열거해 A24를 검사하지 않았고, 그 상태에서 unsigned 태그와 cross-tag replay가 통과했다. lineage 검증기는 A24를 일반 경로로 보내 A23이 발행하지 않은 manifest 자산 핀을 요구했는데, manifest는 두 darwin 아카이브 안에 담겨 있으므로 그 digest를 실측해 핀으로 넣었다(`7c60a437...`, `b2a6c5c9...`). upgrade-canary는 후보만 113으로 옮기고 전임자를 A22/v0.50.109에 남겨, 검증하면 A23을 건너뛰는 업그레이드를 승인할 상태였다 - 전임자를 A23/v0.50.111로 이동했다. `release_lineage_test.go`가 302줄이 되어 lineage 검증기 phase 매트릭스를 `release_lineage_phase_matrix_test.go`로 분리했다(238 + 78줄). 소각 좌표는 이제 거부 대상으로 테스트한다(`burned_A24_tag_112`).

- **v0.50.112 소각과 preflight의 CI 게이트 추가** (2026-09-02): `--apply`가 완주해 태그와 evidence를 만들고 푸시했지만, `release` job이 skipped됐다 - `needs: [ci, security, omp-production-evidence]`에서 CI가 실패했기 때문이다. 릴리즈 `381031316`은 자산 0개 draft로 남았고 아무 소비자도 부분 릴리즈를 보지 않았다. 잃은 것은 좌표다. 이유는 단순하다: CI가 그날 main에서 **모든 실행 실패**했는데 preflight가 CI를 보지 않았다. Makefile 레인, 릴리즈 스크립트 테스트 11개, 하드닝 스위트가 모두 초록이었고 그게 격차를 안 보이게 했다 - 그것들은 게이트가 아니다. 이제 `preflight-release.sh`가 릴리즈 커밋에서 CI가 초록이 아니면 거부한다. 함께 CI 실패 일부를 고쳤다: `pkg/qa/capture/sanitize.go`의 errcheck 3건(정리 실패가 더 중요한 오류를 대체하지 않도록 명시적으로 버림), `pkg/qa/scenario`의 미사용 상수 1건(같은 파일 헬퍼와 중복), 그리고 운영 도구 5개를 `scripts/release-tools/`로 이동 - `scripts/companion-release/*.sh` 전체를 production evidence 코드로 보고 `testdata/` 언급을 금지하는 보안 테스트가 있어서, 같은 디렉터리에 둔 유지보수 도구가 그 가드를 건드렸다. 도구를 옮기는 것이 가드를 약화시키는 것보다 옳다.

- **OMP oracle 핀을 17.2.7로 되돌리고 managed RPC 실패를 진단 가능하게 만든다** (2026-09-02): `--apply`가 라이브 canary에서 Darwin verified-exec 게이트에서 멈췄다 - `observe managed active OMP exec stop / context deadline exceeded`, 42개 중 1번째 레코드. 버전 상향을 의심했고 **틀렸다**: 실제 embedded bridge로 18.1.2를 격리 밖에서 띄우니 `{"type":"ready","protocolVersion":1,...}`을 내고 rc=0이었다. 하지만 버전 상향이 깨뜨리는 것은 더 미묘하고 나쁘다. `pipelineOMPActivePolicyIdentity`에 `snapcompact-image-schema=omp-v17.2.7`이 박혀 있고 그 문자열이 promotion evidence에 기록된다. ADK는 compaction 프레임 형태(`auto_compaction_end`, `action=snapcompact`)도 단정한다. 즉 **oracle 버전은 올릴 digest가 아니라 evidence가 주장하는 프로토콜 계약**이다. 18.1.2 바이너리를 돌리면서 identity가 v17.2.7이라고 말하면, 실행이 통과하든 말든 사실이 아닌 주장을 발행한다. 그래서 계약이 명시한 버전으로 되돌렸다. 18.x 상향은 별도 작업이다 - compaction image schema 검증, policy identity 갱신, 그리고 ptrace exec stop 두 번에 5초를 주는 게이트 재측정. 함께 관측성 결함도 고쳤다: managed RPC 자식의 stderr가 `io.Discard`로 버려져 시작 실패에 원인 텍스트가 없었다. 이제 4KiB 상한으로 담아 두 실패 경로의 메시지에 마스킹해 싣는다 - 자식 환경에 provider 토큰이 있으므로 JSON 출력과 같은 방식으로 마스킹한다. preflight는 어떤 종류의 상류 진술로 핀을 대조했는지 함께 말한다 - v17.2.7은 `SHA256SUMS.txt`가 없는 시절이라 자산을 직접 측정한다.

- **OMP auth broker와 gateway를 상주 launchd agent로 설치한다** (2026-09-02): 릴리즈마다 gateway를 손으로 띄우는 것은 잊히는 단계이고, 실패가 절차 시작이 아니라 prep 깊은 곳에서 드러났다. `install-auth-services.sh`가 둘을 launchd user agent로 등록한다 - `KeepAlive`로 재부팅과 크래시를 견디며, gateway를 강제 종료해 검증했다(새 pid로 재기동, `ready: true` 복귀). 두 가지를 의도적으로 정했다. 서비스는 **설치된 omp**로 돌린다 - gateway는 credential 프록시이고 evidence oracle은 prep이 자기 핀으로 하는 별도 호출이므로, 상주 서비스를 릴리즈 핀에 묶으면 핀이 움직일 때마다 재설치해야 한다. 그리고 둘 다 loopback 전용에 bearer 인증을 유지한다 - gateway는 토큰 없이 401을 낸다. broker가 구독 OAuth를 담으므로 이 머신에서만 닿고 다른 곳에서는 닿지 않는다. preflight가 상주 여부와 credential 출처를 함께 보고하며, gateway가 ready면 export할 것이 없다고 알린다.

- **릴리즈 prep이 OMP auth-gateway에서 구독 자격을 스스로 얻는다** (2026-09-02): 릴리즈마다 provider credential을 손으로 export해야 했다. 절차가 요구하는 "승인된 loopback gateway"가 무엇인지 추적했더니 OMP 자신의 것이었다 - `omp auth-gateway`는 credential vault인 `omp auth-broker`를 뒤에 두는 loopback forward proxy이고, 구독 계정은 이미 그 vault에 있다. 두 서비스를 한 번 띄우면 `release-prep.sh --preflight`가 인자도 env 파일도 없이 전부 해소한다 - 실측으로 broker ready(로컬 vault credential 69개 중 4개 사용 가능), gateway `ready: true`·`brokerAuthenticated: true`, 래퍼가 `via omp auth-gateway with provider=openai-codex model=gpt-5.6-sol omp=omp/18.1.2`를 보고하고 prep의 자체 검사까지 도달. ADK가 나르는 것은 gateway의 inbound bearer token이고 상류 provider 비밀이 아니다 - 상류는 broker에 남고 릴리즈 프로세스에 들어오지 않으므로 provider key를 export하는 것보다 노출이 적다. credential을 플래그로 옮기지 않은 이유는 `observe_session_evidence.go`가 credential·endpoint·경로가 발행 evidence에 없는지 검사하고, argv는 프로세스 목록과 셸 히스토리에 남기 때문이다. sentinel 실행으로 토큰이 출력에 없음을 확인했다. gateway 없는 환경을 위해 0600 env 파일 경로도 유지하며, 두 경로가 같은 형태 검사로 수렴한다.

- **R2 태그 서명 폐지를 철회한다 - 키는 파기되지 않았다** (2026-09-02): 릴리즈 태그 서명키가 파기됐다는 보고를 받고 서명 전제조건을 제거하고 태그를 서명 없는 annotated로 바꿨다. 그 뒤 로컬을 찾아보니 `~/.config/autopus/release-keys/`에 **전부 있었다** - R2(지문 `SHA256:7FISPX…` 정확 일치, 암호 없이 읽힘), K3 promotion(공개 반쪽 일치), K1·K2 ECDSA(public.pem SPKI가 컴파일된 핀과 일치), 그리고 채널 키 A0의 암호화 백업(ceremony 노트에 기록된 sha256과 일치, passphrase는 macOS 키체인 service `autopus-adk-rotation-2026-q3-r2-k3`). ceremony 노트가 전체 집합을 문서화하고 있었고 키들 옆에 있었다. 변경을 되돌렸다: `verify_tag_signing_authority`, `--tag-signing-key`, publisher의 R2 유도, `git tag -s`, `verify_remote_release`의 서명 검증이 모두 복원됐고 A24도 전임자들과 함께 서명 목록에 들어갔다. 테스트는 이제 커밋된 태그가 서명을 **담고 있음**을 검증한다 - 키가 없다고 믿던 동안의 assertion과 정반대다. 교훈은 "사용자가 틀렸다"가 아니다. 키 보관 상태는 사람이 기억으로 들고 있을 종류가 아니고, "키가 없어졌나"의 정직한 답은 처음부터 파일시스템 검색이었다. 먼저 찾았으면 명령 하나로 끝났고 거짓 전제 위에서 릴리즈 절차를 바꾸지 않았을 것이다. `preflight-release.sh`가 이제 기본 키 저장소를 먼저 들여다본다.

- **릴리즈 evidence oracle을 omp/17.2.7에서 18.1.2로 올린다** (2026-09-02): 하네스는 2026-08-26에 자기 표면을 OMP 18.x로 옮겼는데 릴리즈 oracle은 17.2.7에 남아 있었다. `prepare-release.sh`가 정확한 digest로 고정하므로 prep은 시작조차 못 했다. digest는 로컬 설치본이 아니라 **상류 발행 자산**에서 취했다 - 이게 여기서 중요한 구분이다. prep은 `github.com/can1357/oh-my-pi`가 발행한 `omp-darwin-arm64`를 소비하고, 같은 버전의 Homebrew 빌드는 다른 해시를 갖는다. 로컬에서 측정한 digest를 박으면 CI가 절대 내려받지 않는 것을 고정하게 된다. 세 방법으로 검증했다: 상류 `SHA256SUMS.txt` 항목, 내려받은 자산의 측정값, 바이너리가 보고하는 `omp/18.1.2`. 해결되지 않은 것은 oracle 동등성이다 - 40-call cohort의 판정은 oracle 동작에 의존하므로 18.1.2로 서명된 report는 17.2.7의 것과 교환 가능하지 않다. 첫 A24 evidence는 A23과 비슷할 것이라 가정하지 말고 읽어야 하며 reduction basis point 여유가 움직일 것을 예상해야 한다. `preflight-release.sh`가 핀을 상류 자산과 대조하고 상류가 앞서 나가면 경고한다 - 자동 상향이 아니라 경고인 이유는 oracle을 올리는 것이 매번 결정이기 때문이다.

- **릴리즈 좌표 이동을 스크립트로 만들고 preflight를 추가한다** (2026-09-02): v0.50.112로 올리려니 좌표가 한 상수가 아니라 workflow trigger, ref guard, 자산 이름 리터럴, ruleset gate, 현재 릴리즈 검증기, Homebrew bridge, phase resolver, lineage 좌표, 그리고 테스트 픽스처까지 **19개 파일**에 흩어져 있었다. `release-hardening-test.sh`가 그것들을 함께 지키므로 하나를 놓치면 빨간 테스트가 되지만, 누군가 알아챈 뒤의 일이다. `advance-release-coordinate.sh`가 tag/version 치환과 receipt 테이블 append를 수행하고, phase 라벨은 **의도적으로 치환하지 않고 검토용으로 보고**한다 - 무딘 A23→A24 일괄 치환을 시도했더니 전임자 참조와 "이전 리터럴은 A23이었다"는 역사 주석, 그리고 A23 행이 살아남았는지 확인하는 accumulate assertion까지 바꿔놨다. 세 종류를 사람이 구분해야 한다. `preflight-release.sh`는 비밀이나 라이브 provider 없이 검증 가능한 모든 것을 한 명령으로 확인한다 - 도구 유무, 릴리즈 actor 신원, 트리 청결, 태그 부재, content gate, phase 등록, ancestor 상수, ruleset이 open 상태인지, companion 유효 창, 전임자 발행 상태와 자산 형태, sigstore keyless 검증, K1 봉투 존재, 릴리즈 스크립트 문법과 테스트 11개. 비싼 단계가 마지막에 오는 절차에서 잘못된 상수는 태그를 태운 뒤에야 드러났다. 이동 중 실측으로 두 가지를 고쳤다: Homebrew `PRIOR_TAP_COMMIT`/`PRIOR_CASK_BLOB`이 v0.50.111 발행으로 낡아 있었고(실제 tap head를 읽어 갱신, 렌더한 Cask가 실제 blob과 바이트 일치함을 확인), lineage 좌표에 A24 분기가 없어 `prior_release_identity_mismatch`로 거부됐을 것이다(A23 발행 핀 9개를 release 379595447에서 읽어 고정).

- **R2 태그 서명을 기록과 함께 폐지하고 v0.50.112를 A24로 등록한다** (2026-09-02): 릴리즈 태그 서명키 R2와 그것을 교체할 수 있었던 채널 키가 모두 파기됐다. 회전 권한이 태그 키가 아니라 채널 키인 이유가 잃어버린 태그 키를 교체하기 위함인데, 채널 키까지 없으면 새 키를 승인할 것이 남지 않는다. 먼저 각 키의 실제 보관처를 확인했더니 릴리즈에 필요한 나머지는 전부 GitHub Actions secret이었고 지금도 존재한다 - `ADK_COMPANION_ED25519_PRIVATE_KEY`(lineage receipt), `OMP_CONTEXT_EVIDENCE_SIGNING_KEY`(promotion 증거), `ADK_RELEASE_ECDSA_PRIVATE_KEY`(K1, self-update가 검증하는 봉투). 발행된 v0.50.111 봉투의 유일한 지문이 K1과 일치함으로 확인했고, sigstore keyless도 `cosign verify-blob`으로 Verified OK를 받았다. 소비자는 태그 서명을 검증하지 않는다 - `pkg/selfupdate`는 컴파일된 ECDSA 앵커를, Homebrew는 아카이브 digest를 본다. 그래서 잃은 것은 감사 링크 하나다. 존재할 수 없는 키를 요구하는 검사를 제거했다: `verify_tag_signing_authority` 삭제, `--tag-signing-key` 제거, publisher 인자 13→12, `git tag -s`→`git tag -a`, `git verify-tag`는 annotated 태그 객체와 대상 커밋 확인으로 대체. R2 핀 파일은 트리에 남긴다 - 발행된 v0.50.109 회전 sidecar 검증에 여전히 필요하고 그건 불변 이력이다. 채널 공개키 변수와 권한 문서를 admin으로 고쳐 새 루트를 심는 지름길은 명시적으로 기각했다: 저장소 접근만으로 릴리즈를 발행할 수 없다는 속성이 이 장치가 사는 이유이고, 기능 릴리즈를 풀려고 그것을 쓰면 쓴 흔적조차 남지 않는다. 함께 발견한 숨은 차단 하나도 닫았다 - `validate-source.sh`의 태그→phase 맵이 fail-closed라 v0.50.112가 "frozen policy 밖"으로 거부됐을 것이다. A24로 등록하고 ancestor를 v0.50.111 source commit으로 고정했으며, A23 fallback 분기를 나눠 각 phase가 자기 ancestor를 검사하게 했다. 태그 메시지 리터럴이 `A23 companion release`로 하드코딩돼 있어 이후 모든 릴리즈가 잘못된 phase를 달 것이었던 결함도 함께 고쳤다 - phase를 추측하지 않고 생략한다.

- **팩이 정규식 인자를 쓸 수 있고 재현 명령이 붙여넣기 가능하다** (2026-09-01): `auto qa release`를 이 저장소 자신에게 돌리니 fast lane이 10분에 타임아웃했다. 팩은 `go test ./...`를 skip 없이 돌렸는데, Makefile이 그 suite를 25m/10m 두 레인과 `PROCESS_HEAVY_TESTS`로 나눈 이유를 무시한 것이다. 측정값은 skip 레인만 856s와 1092s였으므로 600s 예산으로는 타임아웃 외의 결과를 낼 수 없었다. 그런데 팩에 skip 정규식을 쓰려 하니 `command.argv contains shell metacharacters`로 거부됐다 — `|`와 `$`가 금지 목록에 있었다. argv는 셸 없이 exec되므로(`pkg/qa/run/command.go:93`) 이 바이트는 해석되지 않지만, 가드가 과잉이 아니었다: `Command: strings.Join(args, " ")`가 그대로 manifest의 `reproduction_command`가 되고, 그 문자열은 사람이 셸에 붙여넣는 용도다. 정규식을 그냥 허용하면 재현 명령이 조용히 파이프라인이 되어 하네스가 실행한 적 없는 것을 실행한다. 그래서 순서를 바꿨다: 먼저 POSIX 인용 렌더러를 넣고(`renderReproductionCommand`), 그다음 argv 가드를 실제로 위험한 것으로 좁혔다 — 셸 호출 금지는 유지, 셸 메타문자 대신 제어문자(`\x00-\x1f\x7f`) 거부. 로그와 manifest 필드에 줄을 위조하거나 값을 절단하는 바이트는 여전히 막힌다. `command.run`은 진짜 셸 문자열이므로 전체 금지를 유지한다. 테스트는 텍스트가 아니라 동작을 본다: 렌더된 줄을 `/bin/sh`로 파싱해 원본 argv가 복원되는지 확인하고, naive join은 복원되지 않음을 대조로 증명한다.

- **부하에서 무작위로 릴리즈 게이트를 막던 pane 테스트** (2026-09-01): `TestExecute_ExportsSessionEnvWhenHookMode`가 `sent commands: []`로 실패했다. 격리 실행은 3/3 통과. 원인은 `Timeout: 1 * time.Second`였다 — FileIPC 대기를 끊으려고 둔 값인데 pane 설정과도 경쟁해서, 병렬 부하가 걸리면 Execute가 export 지점에 닿기 전에 만료됐다. 벽시계로 Execute를 가두면 어서션이 스케줄러와 경쟁한다. 이제 Execute를 goroutine에서 돌리고 export가 관측되면 context를 취소한다. 대기는 취소로 끊기므로 timeout은 넉넉해도 되고, 판정은 머신 속도와 무관해진다. 3회 실행이 3.58s에서 0.93s로 줄었다 — 매 실행 1초를 기다리지 않기 때문이다. mock의 `commands`를 락 없이 읽던 것도 `commandsSnapshot()`으로 바꿨다: Execute가 도는 중에 읽으려면 필요하다.

- **`desktop-native` lane이 3자 앱을 실제로 관찰하고 통과한다** (2026-09-01): SPEC-QAMESH-013. 두 provider adapter 모두 fixture 적합성 검사였다 — Orca 경로는 정확히 14줄인 fixture 트리를 검증해 boolean 하나만 뽑고 고정 3노드 projection을 반환했고, 그 UI를 만드는 앱은 저장소 테스트 헬퍼 밖에 없었다. pin이 네 겹이었고(journey 검증, publication provenance, provider addressing, receipt scope) 한 겹을 벗길 때마다 그 아래가 처음 도달 가능해져 다음 겹이 드러났다. 이제 팩이 `provider_app_id`로 관찰 대상을 지정하고, 하네스가 provider의 실제 트리를 파싱해 projection을 만든다. 핵심 설계는 "완전히 관찰하고 선택적으로 공개"다: 실제 트리에는 사용자 데이터가 있으므로(Slack 채널·메시지, Finder 폴더명) publish되는 projection은 팩이 `required_landmarks`로 선언한 이름만 담고 나머지는 개수만 센다. 기존 name allowlist와 8KiB 한도, publication scan이 1급 pin이 아니라 프라이버시 경계였다. 앱/창 신원은 로케일에 안정적인 헤더 두 줄에서만 얻는다 — role 구문은 OS 로케일로 나오므로(Finder `표준 윈도우` vs 웹뷰 `standard window`) 문자열 매칭으로 AXRole을 추론할 수 없다. reason 분류에 `declared_landmark_not_found`와 `observed_tree_bound_exceeded`를 추가해 이전에 `provider_unavailable`로 뭉뚱그려졌던 두 조건이 이름으로 보고된다. 실측 검증: Slack(378노드, 22KB, 우리 것 아님)에서 lane 통과 — projection에 선언한 landmark 2개만, 관찰된 미선언 토큰 311개 중 누출 0건, `provider_app_id`도 증거에 없음. 라이브 검증에서 스키마가 REQ-4가 선택하려는 landmark를 금지하고 있었음도 드러났다 — 정확히 2개만 허용해서 window 안쪽을 선언할 수 없었고, deeper-landmark 경로가 어떤 유효한 팩에서도 도달 불가였다. canonical 쌍은 필수·위치 고정으로 두고 추가 landmark를 허용하되 관찰 가능한 상태(`enabled`/`focused`/`selected`/`expanded`)만 받고 총 24개로 제한했다. 3계층 landmark가 Slack에서 라이브 통과한다. 실측이 설계를 여섯 번 교정했다: "한 행 = 한 노드"(Finder의 accessibility action 값에 개행), 문자 수를 바이트로 오기, `unicode.IsPrint`가 실제 창 제목의 U+00A0 거부, node bound 256이 실제 앱에 과소(Slack 378), provider가 포커스 없는 앱에 다른 문장(`No UI element is currently focused.`)을 냄, landmark 정확히 2개 제한이 REQ-4를 도달 불가로 만듦.

- **아무것도 실행하지 않은 run은 `passed`가 아니다** (2026-09-01): 미검증 lane을 완주시키려고 완전한 `.autopus/qa/mobile/readiness.yaml`을 작성했더니 `mobile-readiness` lane이 `status: passed`, exit 0을 반환했다 — adapter 0개, check 0개, manifest 0개로. `Assess`는 선언형이라 readiness gap이 모두 해소됐고, 그 lane을 선언하는 Journey Pack이 없어 실행할 것이 없었는데, `aggregateStatus`는 실패도 gap도 없으면 `passed`를 돌려줬다. 증거 없는 green lane은 선언된 setup gap보다 나쁘다 — 하류에서 둘을 구별할 방법이 없다. 이제 실행이 비면 `missing_journey_pack: no Journey Pack declares lane "<lane>"; nothing was executed` gap을 기록하고, 상태는 기존 규칙에 따라 `warning`이 된다. 실제 pack이 있는 lane은 무영향(`fast`: adapter 1개, gap 0개, `passed`). release-readiness의 동일 부류(0개 row에 `passed`)는 같은 세션에서 fail-closed로 고쳤고, 이건 run 레이어에 남아 있던 쪽이다.

- **desktop-native lane을 3자 프로젝트가 실제로 publish할 수 있게 한다** (2026-09-01): app-identity pin을 제거해 팩이 validate되기 시작하자, 이전에는 도달조차 못 했던 publication 경로가 드러났고 거기서 막혔다. 두 가지였다. (1) `WriteFinalManifest` 오류가 버려지고 `desktop observation publication failed`만 남아 원인을 알 수 없었다 — canary의 빈 `H1 failed:`와 같은 부류라 사유를 실어 보낸다. (2) 드러난 진짜 원인: publication 계약이 프로젝트가 선언한 `source_refs`를 Autopus 자신의 상수(`SPEC-QAMESH-012`, `AC-QAMESH12-NNN`)와 일치하도록 요구하고 `owned_paths`가 비어 있어야 했다. 3자 프로젝트가 남의 SPEC id를 자기 팩에 타이핑해야 통과하는 구조로, GUI artifact kind에서 이미 한 번 제거한 magic-constant 패턴이다. 이 evidence의 producer는 프로젝트가 아니라 하네스이므로 provenance도 하네스가 설정한다(`DesktopObservationProvenance()`가 producer와 validator의 단일 출처). 실측: 자체 `SPEC-MYAPP-014`/`AC-MYAPP-007`/`owned_paths`를 선언한 팩이 이제 manifest를 발행하고 실제 런타임 사유를 보고한다.

- **선언한 user scenario를 runner spec으로 컴파일하는 `auto qa scenario`** (2026-09-01): 하네스는 실행·증거·게이트는 완주했지만 시나리오 테스트케이스를 만드는 경로가 없었다 — GUI 케이스는 프로젝트가 Playwright spec을 직접 써야 했고, `scenarios.md`와 `qamesh-check`는 "명령 + exit code/문자열 기대"까지만 표현할 수 있어 사용자 인터랙션 단계를 담지 못했다. `.autopus/qa/scenarios/*.yaml`(`qamesh.scenario.v1`)이 그 격차를 메운다: 프로젝트가 화면과 기대를 선언하고, `auto qa scenario compile`이 프로젝트 Playwright `testDir` 아래 `autopus-generated/<id>.spec.ts`로 렌더링한다. 하네스는 assertion을 발명하지 않고 선언을 runner 방언으로 번역만 한다. step 어휘는 읽기 전용으로 닫혀 있다(`expect_title`/`expect_url`/`expect_text`/`expect_role`/`expect_count`) — `click`/`fill`/`press`가 스키마 필드로 존재하지 않으므로 컴파일된 spec은 `gui.forbidden_actions` guard를 트립시킬 수 없다. 누락이 아니라 안전 속성이다. element는 pack의 `selector_strategy: role-first`와 맞추려 ARIA role로만 지정하고, 알 수 없는 key나 role은 파일 전체를 거부한다. `origin`을 생략하면 named Journey Pack의 `allowed_origins[0]`을 상속하므로 컴파일된 spec은 guard가 이미 허용한 origin으로만 이동한다. 실측 검증: 시나리오 1개(화면 2개, step 7개) → 생성된 spec → 실제 Playwright 실행 → `gui-explore` 4개 check 전부 통과 → 리포트 필름스트립에 `catalog`/`checkout` 스크린샷 렌더. fail-closed 7종(unknown key, `click` 시도, 비-ARIA role, 중복 assertion, path traversal, unknown journey, wrong schema_version) 전부 actionable 메시지로 거부.

- **`gui.screen_matrix`를 만족 가능하게 만든다** (2026-09-01): 생성된 capture producer는 step의 `screen_ref`를 전혀 기록하지 않았고 `evaluateCaptureScreenMatrix`는 그 필드로만 커버리지를 센다. 따라서 `screen_matrix`를 선언한 pack은 어떤 실행에서도 모든 화면을 missing으로 보고받았다 — 선언은 검증되지만 영구히 만족 불가능한 상태였다. 픽스처가 이제 `screen_ref`를 기록한다: `autopus-screen` annotation이 있으면 그 값을, 없으면 첫 `goto`의 origin-relative 경로를 쓴다. 컴파일된 시나리오는 화면당 정확히 하나의 test로 annotation을 push하고, 직접 작성한 spec은 경로로 선언한 matrix row를 수정 없이 만족한다. 음성 대조로 집행을 증명했다: 아무도 방문하지 않는 화면을 선언하면 `gui-policy-runtime`이 "gui screen matrix coverage was incomplete"로 journey를 차단한다.

- **polyglot 저장소에서 fast lane 팩이 사라지지 않는다** (2026-09-01): `detectSignals`는 단일 `Stack`만 들고 있었고 `package.json`이 `go.mod` 값을 덮어썼다(last write wins). `go.mod` + `test` script 없는 `package.json` 조합이면 `nodeFastStarter`가 아무것도 내지 않아 Go fast lane까지 함께 사라졌고, `fast`는 기본 `prelaunch` profile의 `must` lane이라 `setup_gap: missing-journey-pack`으로 release gate가 blocked가 됐다. 같은 프로젝트에서 `auto qa plan --lane fast`는 `detected-go-test`를 candidate로 찾고 있었다 — plan은 compiled candidate를, release는 declared pack을 요구하는 비대칭이었다. 이제 감지된 모든 스택마다 fast starter를 낸다(go, node, python, rust 순서 고정). 실측: 결함 조합에서 `go-fast` 생성 + `fast` lane `passed`, go+node 조합에서 두 팩 모두 생성·실행·통과, 단일 스택 저장소는 무변화.

- **릴리스 증거 체인을 파괴하던 redaction 버그** (2026-09-01): `redactReleaseString`이 `privatePathRe.ReplaceAllString(text, "$PROJECT_ROOT")`를 쓰는데, Go 정규식은 `$PROJECT_ROOT`를 존재하지 않는 캡처 그룹 참조로 확장하므로 매치 전체가 **빈 문자열**이 됐다. 의도한 placeholder는 어떤 release index에도 단 한 번도 나타난 적이 없었다. 결과: `/Users/...` 절대 경로로 `auto qa release`를 돌리면 — macOS에서 실제 프로젝트의 정상 경로다 — `run_index_path: ""`, `manifest_paths: [""]`, `output_paths`의 세 root 전부 `""`가 기록되고 gate는 `warn` + exit 0을 보고했다. 감사 추적이 조용히 사라지는 이 세션 최악의 결함이다. 기존 테스트는 `NotContains("/Users/alice")`만 확인해서 빈 문자열에도 통과했다. 두 계층으로 고쳤다: literal 치환으로 redaction이 파괴적이지 않게 하고, producer가 refs를 project-relative로 기록해 지울 private path 자체가 없게 했다. placeholder도 포함을 거짓 주장하지 않는 이름으로 바꿨다. 실측: relative `.`, 절대 `/Users`, `/tmp`, 심볼릭 `$TMPDIR` 네 가지 표기 전부 증거 체인 보존, `redaction_status: clean`.

- **모든 credential URL scheme을 redaction한다** (2026-09-01): `credentialURLRe`가 `https?://`만 매칭해서 `postgres`, `mysql`, `mongodb`, `redis`, `amqp`, `ssh`, `ftp` 자격증명 URL 7종이 publishable evidence에 그대로 들어갔고 `redaction_status`는 `passed`를 보고했다. 이제 임의 scheme을 매칭하며 `RedactText`와 `FindUnsafeText`가 같은 패턴을 공유하므로 살아남은 credential URL은 publish를 차단한다. userinfo 없는 URL은 건드리지 않는다. 함께: `missing_credentials: opaque` 같은 하네스 자체 진단문을 secret으로 오인해 훼손하던 assignment redaction을 shape 기반으로 좁혔다.

- **pre-redaction bytes와 sandbox HOME 격리** (2026-09-01): `_raw/`에는 secret이 그대로 있고 `auto qa init`은 gitignore를 만들지 않아 커밋 가능한 상태였다. `_raw`는 `auto qa report --embed-media`와 local-only media가 해소하는 경로라 삭제할 수 없으므로(publish 경계인 `auto qa release`가 이미 지운다) `.autopus/qa/.gitignore`를 생성해 `_raw/`, `cache/`, `gui/`를 이유와 함께 제외한다. 또한 sandboxed HOME이 프로젝트 루트를 가리켜 `go test`가 `Library/Application Support/go/telemetry/**`를 저장소에 쓰던 문제를 하네스 소유 디렉터리로 옮겼다 — Playwright는 실제 브라우저 캐시를 계속 쓴다.

- **failed evidence만으로 수리 가능한 feedback bundle** (2026-09-01): bundle의 `evidence_artifacts[].path`는 manifest-relative인데 bundle이 manifest 위치를 기록하지 않아 참조가 전부 dangling이었고, prompt에는 실제 실패 출력이 없어 수리 에이전트가 재현을 다시 돌려야만 무엇을 고칠지 알 수 있었다. 이제 publishable·redacted artifact를 bundle에 복사해(local-only와 raw media는 제외하고 `withheld`로 표시) 참조가 해소되며, prompt가 기록된 실패 출력을 담는다. `--to` 대상별 렌더링도 platform adapter의 실제 규약(CLI 이름, 프로젝트 지시 파일)을 담아 H1 문자열만 다르던 상태를 벗었다.

- **알 수 없는 `--lane`이 조용히 다른 것을 실행하지 않는다** (2026-09-01): `auto qa run --lane totally-bogus-lane`은 프로젝트의 auto-detected journey를 대신 실행하고 `passed` check와 exit 0을 보고했다 — 오타 하나가 npm test 스위트를 돌리고 통과로 읽혔다. lane은 canonical release lane이거나 어댑터/Journey Pack이 선언한 것이어야 하며, 그 외에는 `qa_run_lane_unknown`으로 유효 목록과 함께 거부한다. `--lane` 없음(전체)과 프로젝트 선언 custom lane은 그대로 동작한다.

- **desktop-native와 canary-explicit lane을 3자 프로젝트가 쓸 수 있게 한다** (2026-09-01): `desktop-native`는 `app_ref == "autopus-desktop"`, `window_ref == "main-window"`와 canonical landmark를 요구해 Autopus 자신 외에는 어떤 프로젝트도 유효한 팩을 쓸 수 없었다 — 그런데 `prelaunch`와 `release-candidate`의 `must` lane이다. 신뢰 anchor는 앱 이름이 아니라 서명 검증된 release artifact를 요구하는 local runtime provider이므로, identity pin을 shape 검증으로 바꿨다(비어있지 않음, 안전한 문자, platform allowlist, 읽기 전용 operation 시퀀스와 landmark 구조 유지). `auto canary`도 Autopus 모노레포 레이아웃(`Autopus/backend` 등)을 하드코딩하고 Autopus staging URL을 기본값으로 써서, `qa init`이 모든 프로젝트의 release gate에 만족 불가능한 lane을 심고 있었다. 이제 프로젝트에서 빌드 단위를 감지하고, 대상이 없으면 사유를 밝힌 SKIPPED이며(FAIL이 아니다), 시작조차 못한 check는 exec 오류를 detail로 남긴다 — 이전에는 `H1 failed: `로 사유가 비어 있었다. 출력 순서도 고정해 evidence가 byte-stable해졌다. 1급 경로는 그대로 동작한다(모노레포에서 빌드 단위 4개 감지).

- **집행자 없는 lane과 보이지 않던 setup gap** (2026-09-01): `evidence-dashboard`는 `implementation_state: ready`로 광고되지만 어떤 어댑터도 실행하지 않는 순수 metadata였고, `mobile-readiness`는 세 profile 모두에서 deferred라 자신의 setup gap을 보고할 수 없어 항상 `verdict: pass`/`setup_gap_class: none`으로 표시됐다 — `auto qa run --lane mobile-readiness`가 4개 사유로 정확히 fail-close하는데도 그랬다. dashboard 상태는 `planned`로 정정했고, deferred lane도 실제 감지된 setup gap을 보고한다(gate를 차단하지 않는 것과 보이지 않는 것은 다르다). 실측: 세 profile 전부에서 `mobile-readiness` gap row 등장.

- **release-readiness verdict를 실제 결과에서 도출한다** (2026-09-01): verdict는 payload 생성 시점에 `passed` + `deterministic_authority: true`로 상수 설정되어 그대로 반환됐다 — declined 결과도 `passed`였고, lane 0개를 실행한 preview도 deterministic authority를 주장했다. 이제 dispatch된 lane이 하나라도 있을 때만 verdict를 집계하고, 그 외에는 `not_evaluated` + authority false다. CLI 프로젝트에서 `analyzed_surfaces`가 비면 방금 만든 팩 전부를 제거 대상으로 제안하던 문제는 "빈 분석은 아무것도 제안하지 않는다"로 고쳤다. diff의 `removed`는 승인이 수행하지 않는 삭제를 광고했으므로 `unmatched`로 이름을 바꾸고 `approval_deletes_packs: false`를 명시적 사실로 분리했다. `--approve --decline` 동시 지정은 조용히 declined로 해석되던 것을 거부한다.

- **readiness 투영이 하네스 자신이 쓴 경로를 거부하지 않는다** (2026-09-01): 절대 `--project-dir`로 실행하면(문서화된 방식이고 CI에서 정상) producer가 절대 경로를 쓰고 consumer가 `unsafe_ref:absolute_local_user_path`로 영구 차단했다 — `/tmp`에는 사용자 디렉터리가 없으므로 클래스 이름도 부정확했다. workspace 내부로 해소되는 경로는 정규화하고(심볼릭 루트 양방향), 진짜 `/Users/<name>` 유출과 workspace 외부 경로는 계속 차단하며 클래스 이름을 조건에 맞게 정정했다. `check_counts`가 최신 run index 하나만 세어 자신의 `lane_statuses`와 모순되던 문제는 release가 참조하는 모든 run index를 집계하도록 고쳤고, 읽을 수 없는 index는 조용히 건너뛰지 않고 fail-close한다. evidence가 없을 때의 `open : no such file or directory`는 다음 명령을 알려주는 메시지로, 두 토큰짜리 text 출력은 실제 요약으로 바꿨다.

- **CLI 표면 정직성** (2026-09-01): `auto qa full --run` text 모드가 진단 전체를 버리고 `Error: qa release blocked`만 출력했다 — JSON에는 root blocker lane, journey, failure summary가 있었다. 이제 `qa run`과 같은 공유 writer로 실패 경로에도 진단과 `next:` 힌트를 출력한다. blocked plan을 envelope `warn` + exit 0으로 접던 것은 `qa release`와 같은 규약(blocked → error + exit 1)으로 통일했다. run 모드에서 lane 수를 보고하던 `journey_pack_count`는 실제 pack 수를 센다. `qa evidence --surface` 도움말은 자신의 runner가 만드는 `cli` 값을 빠뜨리고 있었다. `domain-readiness plan`이 존재하지 않는 journey pack ref에 `valid=true`를 보고하던 문제와, 갓 init한 프로젝트가 태어날 때부터 invalid이던 starter catalog를 고쳤고, `domain-readiness init`은 형제 명령과 같이 idempotent가 됐다. `auto qa bootstrap`은 제거했다 — `auto qa init`의 숨겨진 byte-identical alias였고 저장소 전체에 참조가 없었다. `auto qa init` 또는 `auto qa full --bootstrap`을 쓴다.

- **`auto qa report` 시각 증거 리포트와 typed GUI capture contract** (2026-08-31): QAMESH 증거는 JSON manifest만 있었고 사람이 볼 표면이 없었다. `auto qa report`가 run/release index와 evidence manifest를 fail-closed로 수집해 외부 자산·JavaScript가 없는 self-contained `report.html`(`qamesh.qa_report.v1`)을 만든다 — verdict, journey timeline, release lane gate matrix, check drill-down, artifact preview, setup gap. index schema나 redaction gate를 통과하지 못하면 ingestion을 `degraded`/`blocked`로 표시하고 거부 사유를 리포트에 남긴다. GUI 증거는 producer가 선언하던 magic artifact kind 5개(`journey_graph`/`aria_snapshot`/`console_summary`/`network_summary`/`screenshot_quarantine_ref`)를 Journey Pack의 `gui.capture` 정책과 `qamesh.gui_capture_index.v1` 계약으로 교체했다. 정의되지 않은 capture key는 pack 전체를 거부해 오타가 조용히 evidence를 끄지 못한다. 하네스는 여전히 Playwright를 직접 구동하지 않고 capture 디렉터리·정책만 할당하며(`AUTOPUS_QAMESH_GUI_CAPTURE_{DIR,POLICY_PATH,INDEX_PATH}`), `auto qa init`이 프로젝트에 Playwright fixture/reporter를 생성한다. 새 `gui-capture-contract` check가 schema, dense step order, totals 일치, policy conformance, local media digest/size를 검증한다. 정책 집행 증거는 producer 자체 인증이 아니라 하네스가 소유한 guard receipt에서 오고, raw screenshot·trace·video는 절대 publish되지 않으며(`retention_class: local-redacted-local-media`) network evidence는 URL이 아닌 `origin:<index>/path` reference다. `replay`는 합성 코드가 아니라 고정 command와 spec digest다. `auto qa report --embed-media`는 local screenshot을 data URI로 인라인하되 리포트를 `local-only`로 표시한다. 실제 Playwright 실행으로 scaffold→run→report 전 구간을 검증했다.

- **`auto qa init`은 `gui-explore` Journey Pack을 생성하지 않는다** (2026-08-31): 실제 Playwright 실행 두 번으로 생성된 팩이 어떤 설정에서도 통과할 수 없음을 확인했다. 전체 E2E 스위트를 돌리면 `forbidden_actions: mutation`이 click/fill/press 계열을 전부 차단해 `gui-policy-runtime`이 blocked가 되고(guard receipt에 `{"t":"action","method":"click","blocked":true}` 기록), read-only subset을 지정하면 매칭되는 spec이 없어 `gui-capture-contract`가 "capture mode always requires at least one step"으로 blocked가 된다. `gui-explore`는 기본 `prelaunch` profile의 `must` lane이라 실행 불가능한 팩은 release gate를 빨갛게 만든다. 반면 팩이 없으면 `auto qa explore`는 status `warning`, exit 0, 그리고 "project-local gui-explore Journey Pack required" setup gap을 반환한다 — 설정하라는 신호로 읽히는 상태다. 따라서 팩 생성을 제거하고, 복사해 쓸 수 있는 예시 팩 2개(browser/desktop)를 `.autopus/qa/capture/README.md`로 옮겼다. 예시는 read-only `@explore` subset을 타깃하고 `capture.mode: on-failure`, `replay_script: optional`을 사용하며, README에 박힌 YAML이 실제로 `journey.Validate`를 통과하는지 테스트가 검증한다. `--grep` 전달 방식은 패키지 매니저별로 실측했다 — npm은 `--` 구분자를 소비하므로 필요하고, pnpm은 그대로 전달해 grep이 적용되지 않아(실제 `playwright test --list`로 확인) 빼야 하며, yarn 1.x는 향후 그대로 전달한다고 경고한다. 무조건 `--`를 넣으면 pnpm에서 전체 스위트가 실행돼 이번에 제거한 바로 그 실패로 되돌아간다.

- **QA 리포트를 실행 흐름에서 발견 가능하게** (2026-08-31): `auto qa run`과 `auto qa explore`가 run index를 쓴 뒤 `next: auto qa report`를 출력한다. 실패한 run에서도 출력한다 — `Execute`는 index를 먼저 쓰고 나서 error를 반환하므로 증거는 이미 존재하고, 실패야말로 리포트가 가장 필요한 순간이다. dry-run은 index가 없으므로 출력하지 않는다. `auto qa coverage`는 ingest된 manifest가 있을 때만 같은 힌트를 추가한다. `auto-qa` command description은 부분 열거("init, plan, run, release, evidence")를 버리고 "plan, run, report, and publish deterministic QA evidence"로 바꿨다 — 열거형 설명은 서브커맨드가 늘 때마다 조용히 낡았고 이번에 `report`가 빠져 있었다. codex/omp/opencode 어댑터가 이 문자열을 각자 복제하므로 세 패키지에 각각 회귀 테스트를 뒀다.

- **집행할 수 없는 `gui.forbidden_actions` label을 생성하지 않고 증거로 보고한다** (2026-08-31): guard preload는 Playwright method 이름만 관찰하므로(`shouldBlockAction`은 정확한 method 이름 일치 또는 `mutation` 확장만 처리) `payment`, `email_send` 같은 business label은 런타임에서 아무것도 차단하지 않는다. 그런데 생성되는 GUI 예시 팩이 `[mutation, payment, email_send]`를 선언해, 제공하지 않는 보장을 광고하고 있었다 — producer 없이 광고되던 artifact capability와 같은 부류다. 예시 팩은 이제 집행 가능한 `mutation`만 선언하고, 어떤 pack이든 집행 불가능한 label을 선언하면 `gui-policy-runtime` check의 `unenforceable_forbidden_actions`에 보고된다. journey를 차단하지는 않으므로 기존 pack은 계속 동작하고, 격차는 check 증거와 렌더된 리포트에서 보인다. Go의 method 목록과 임베드된 guard script는 드리프트 방지 테스트로 고정했다.

- **`gui.network_policy.mode`를 실제 런타임 집행으로 만든다** (2026-08-31): `summary-only`/`blocked`/`local-only`는 enum으로 검증되기만 하고 세 값의 런타임 동작이 동일했다 — guard는 fetch/XHR을 가로채지 않았으므로 `local-only`를 선언한 pack이 어떤 origin에도 도달할 수 있었다. guard preload가 이제 Playwright `page.route`를 설치한다. `summary-only`는 가로채지 않고(기존 동작 유지), `local-only`는 `allowed_origins` 밖 origin 요청을 abort하며, `blocked`는 거기에 더해 allowed origin의 xhr/fetch까지 abort해 UI가 static asset만으로 렌더되게 한다. `data:`/`blob:`/`file:`은 머신을 떠나지 않으므로 정책 대상이 아니다. route 등록은 비동기이고 `patchPage`는 동기라 `goto`가 등록 완료를 await한다 — 그 barrier가 없으면 첫 navigation이 자신이 선언한 interception을 앞지른다. abort된 요청은 guard receipt에 기록되어 `gui-policy-runtime` check의 `network_stopped`로 보고되며 journey를 실패시키지 않는다: 선언한 정책이 작동한 것은 위반이 아니다. 같은 이유로 "capture network stream이 mode blocked와 모순"이라던 직전 검증 규칙을 제거했다 — 이제 network evidence는 정책이 멈춘 요청 목록이고, 그것이 UI의 empty/error 상태를 증명하는 근거다. 실제 Playwright와 로컬 서버 2개(4173 allowed, 4174 off-origin)로 세 모드를 실측했다: summary-only는 둘 다 통과, local-only는 4174만 차단, blocked는 둘 다 차단.

- **OMP 멀티프로바이더 기획과 역할별 모델 라우팅 연결** (2026-08-30): 명시적 `/auto plan --multi`는 PRD 이후, SPEC 작성 전에 `auto orchestra plan`을 한 번 실행합니다. Claude는 `plan` 권한 모드, Codex는 `read-only` sandbox, Antigravity는 `plan` mode와 sandbox를 강제하며 위험한 인자나 지원하지 않는 프로바이더는 실행 전에 차단합니다. typed receipt와 quorum을 통과한 결과만 2,400-token 이하의 신뢰하지 않는 참고 자료로 단일 `spec-writer`에 전달하고, 최종 멀티프로바이더 SPEC 리뷰는 별도로 유지합니다. OMP 카탈로그에 semantic metadata가 없을 때는 명시적으로 저장한 `catalog_trust: operator-attested` 프로필만 exact native selector 교집합을 사용할 수 있습니다. auth/keyless를 관측했다고 주장하지 않으며 receipt와 doctor가 trust, evidence class, effective family를 결속합니다. `auto init`이 생성하는 16개 에이전트 정의는 explain/status에서 항상 agent→role→capability로 표시하고 manifest/checksum이 누락되거나 변조되면 readiness를 차단합니다.

- **OMP `--team` 실행 토폴로지와 `--multi` 프로바이더 축 분리** (2026-08-30): Codex 전용 `Multi-Agent V2`, 존재하지 않는 `.omp/skills/agent-teams`, `send_message`·`followup_task`·`wait_agent` 계열 도구와 goal primitive가 OMP `auto-go`에 남던 생성 오염을 제거했습니다. `--team`은 owner `omp`의 네이티브 `task` batch에서 Lead/Builder/Guardian 책임을 부여하고 `task`·`hub`·`todo`로만 조율합니다. `--multi`는 실행 토폴로지를 바꾸지 않고 멀티프로바이더 기획·리뷰를 추가하며, `--team --multi`는 두 축을 합성합니다. 기본 task-batch, `--solo`, owner `orca` 충돌 규칙과 생성 표면을 회귀 테스트로 고정했습니다.

- **병렬 통합 테스트에서 Context7 오류 분류가 흔들리던 공유 transport 제거** (2026-08-30): `NewContext7Client`가 `http.DefaultTransport`의 전역 connection pool을 공유해, 다른 병렬 테스트의 idle-connection 정리가 진행 중인 404 요청을 `CloseIdleConnections called` 네트워크 오류로 바꾸던 문제를 수정했습니다. 각 client가 immutable default template에서 clone한 독립 transport를 소유하도록 바꾸고 50회 반복 테스트로 `ErrLibraryNotFound` 분류를 고정했습니다.

- **v0.50.110 소각 후 v0.50.111 정상 보호 릴리즈 lane 복구** (2026-08-31): v0.50.110 릴리즈 태그와 증거 태그는 이미 생겼지만, 보호 작업이 자격 증명을 구체화하거나 자산을 업로드하기 전에 실패했다. 저장소 `GITHUB_TOKEN`에서 필수 검토자 정보가 가려져 엄격한 환경 검증을 통과할 수 없었으며, GitHub 릴리즈 ID `379549016`은 자산이 없는 미게시 실패 초안으로 남았다. 이 좌표는 성공한 릴리즈 단계가 아니므로 이동·삭제·재사용하지 않는다. A23은 v0.50.111에만 매핑하고 A22/v0.50.109를 직접 선행 릴리즈로 유지한다. 보호 작업의 `--sealed-runtime`은 정확히 봉인된 태그 규칙 집합과 배포 태그 정책만 검증하고, GitHub가 `adk-companion-release` 승인 자체를 강제한다. 로컬 사전 점검과 게시자는 필수 검토자·관리자 우회까지 확인하는 엄격한 `--armed`·`--sealed` 검증을 유지한다. v0.50.111은 새 one-shot 증거 객체와 K3 보고서·증명을 만들고, 정확한 15개 자산, Homebrew Cask CAS, 공개 v0.50.109→v0.50.111 canary 순서를 지킨다.

- **Claude Code 2.1.246·Codex CLI 0.149.1·OMP 18.0.5 네이티브 표면 전환** (2026-08-26): 세 CLI의 공식 릴리즈와 실제 설치 바이너리를 다시 확인하고 생성·검증·정리 수명주기를 현재 계약에 맞췄다. Claude는 디렉터리형 `.claude/skills/<name>/SKILL.md`, 이름 있는 `Agent` teammate, 자동 team cleanup, 동적 `Workflow({scriptPath,args})`를 사용하며 제거된 `TeamCreate`·`TeamDelete`와 `team_default`를 더 이상 생성하지 않는다. Codex는 고유한 `.codex/skills/codex-<name>/SKILL.md`, `[features.multi_agent_v2]`, 현재 협업 도구 6개, 공유 cwd/filesystem 계약으로 전환했다. 저장소 범위의 `.codex/prompts/`, Markdown `.codex/rules/`, Codex 소유 `.agents/skills/`와 이를 만들던 dead renderer를 제거하고, OpenCode가 혼합 설치의 `.agents/skills/`와 `AGENTS.md`를 단독 소유하도록 정리했다. OMP는 `.omp/skills/`·`.omp/commands/`를 네이티브 루트로 사용하고 기본 `.omp/config.yml`과 `.agents/skills` 재등록을 없앴다. provider-free doctor RPC는 prompt나 provider 요청 없이 bootstrap 모델을 로컬에서 선택하고, OMP 18의 `compaction.methodOrder`를 사용한 실제 관리형 canary에서 같은 process/session의 pre/post ACK, 정확한 canonical body 재주입, cleanup 0건을 확인했다. 플랫폼 registry와 transaction 순서를 통합해 config 저장 실패 시 생성 파일을 되돌리고, update·remove·doctor가 같은 adapter catalog와 manifest 소유권을 사용한다.

- **플랫폼 수명주기와 정리 소유권 강화** (2026-08-26): `autopus.yaml` symlink와 `${VAR}` 치환값의 secret 고정 저장을 차단하고, 플랫폼 add/remove/update에서 adapter·manifest·config를 하나의 rollback 경계로 묶었다. Codex·Claude Clean은 exact generated-path allowlist와 symlink preflight를 통과한 파일만 정리하며, Claude는 owner-only permission ledger로 실제 추가한 권한만 되돌린다. Codex와 OMP는 사용자가 삭제한 managed path의 manifest claim을 유지해 다음 Update에서 파일이 되살아나지 않게 했고, OMP manifest는 owner-only `0600`만 신뢰한다. Codex↔OpenCode `AGENTS.md` 소유권 handoff, OMP 사용자 native skill/command/agent 보존, provider-free RPC의 zero-message·exact-response gate도 회귀 테스트로 고정했다.

- **v0.50.108→v0.50.109 업그레이드 입장 검증 추가** (2026-08-28): CI는 v0.50.108 프로젝트 fixture에 `0.50.109-canary` source candidate를 적용해 native surface 전환, 사용자 파일 보존, legacy surface 정리, 실제 Git hook 거부·승인, doctor의 config·hook·OMP validation을 검증한다. 게시 후에는 별도 `workflow_dispatch`가 공개 서명 installer로 v0.50.108을 설치하고 프로젝트를 만든 뒤 같은 슬롯을 v0.50.109로 교체해 public asset admission receipt를 남긴다. 두 경로의 증명 범위를 분리해 source fixture 검증을 실제 release asset 검증으로 과장하지 않는다.

- **기존 OMP 프로젝트의 안전한 권한 이전과 릴리즈 gate 복구** (2026-08-28): v0.50.108이 `0644`로 기록한 OMP manifest와 `.omp/config.yml`은 group·other 쓰기 권한이 없을 때만 update가 `0600`으로 좁힌다. 쓰기 가능한 파일과 symlink는 계속 거부하며, Clean은 권한을 자동 교정하지 않고 fail-closed 동작을 유지한다. Claude init 통합 테스트는 native directory skill을 기준으로 갱신했고, Windows process probe는 외부 2초 상한 안에 정리 시간을 확보했다. 남은 lint dead code, 305줄 JSON contract test, lifecycle rollback coverage도 릴리즈 gate 기준에 맞췄다.

- **채널 승인 기반 release signer·promotion key 회전** (2026-08-28): 기존 SSH tag signer와 promotion K2 private key를 사용할 수 없는 상황에서도 같은 release가 자신의 새 키를 신뢰하는 self-pinning을 허용하지 않는다. 이미 배포된 ADK channel A0가 exact v0.50.109 source commit/tree, 이전·신규 tag signer, promotion K3를 묶은 canonical sidecar에 서명하고, 별도 one-shot ref가 tag 생성 전에 이를 배포한다. v0.50.109는 promotion static policy·report·attestation이 없는 canonical-full bridge로 새 공개키만 선배치하며, K3 active evidence는 immutable bridge를 predecessor로 삼는 v0.50.111부터 허용한다. 자세한 절차와 incident boundary는 `docs/runbooks/release-key-rotation.md`에 기록했다.

- **A22 좌표를 v0.50.105로 전환하고 서명 스모크 데드라인을 교정** (2026-08-09): 좌표를 `v0.50.105`로 옮기고 금지 좌표 창을 `v0.50.104`·`v0.50.103`·`v0.50.102`로 민다. v0.50.104는 canary 40콜과 서명·증거 태그까지 통과한 뒤 GoReleaser post hook의 실행 스모크가 15초 데드라인에 걸려 자산 업로드 전에 중단됐다. 스모크가 시간을 재는 명령은 `version --short` 하나뿐이고 가변 비용은 갓 서명된 바이너리를 `nobody` UID 격리에서 처음 실행할 때의 macOS 평가 지연이므로, 증거 임계가 아니라 liveness 한계다. 도구 상한(60초) 안에서 45초로 올린다. A21 predecessor 핀과 lineage 세대 구조는 그대로다.

- **A22 좌표를 v0.50.106으로 전환** (2026-08-10): 좌표를 `v0.50.106`으로 옮기고 금지 좌표 창을 `v0.50.105`·`v0.50.104`·`v0.50.103`으로 민다. v0.50.105는 canary 40콜과 GoReleaser 자산 업로드까지 처음으로 통과했지만, Homebrew cask 게시가 predecessor 핀 불일치로 멈췄다. 릴리즈 자체는 immutable로 게시된 상태이므로 되돌릴 수 없고, 태그 트리에는 핀 수정이 없어 태그 기준 복구 워크플로로도 되살릴 수 없다. 따라서 핀이 교정된 main에서 새 좌표로 재발행한다. cask는 v0.50.92에서 v0.50.106으로 건너뛴다 — cask는 최신만 유지하면 되므로 사용자 영향은 없다.

- **v0.50.106 게시 후 Homebrew predecessor를 실제 tap 상태로 동기화** (2026-08-10): v0.50.106이 게시되며 tap이 `9484e41a`로 전진했고 Cask blob은 `c1f90dc1`이 됐다. 게시가 성공하면 핀은 반드시 한 세대 낡으므로, 다음 릴리즈가 그 사실을 발견하게 두지 않고 지금 맞춘다. v0.50.105가 막힌 원인이 정확히 이 지연이었다 — 핀이 v0.50.92에 머문 채 11개 릴리즈를 통과했다. 렌더러가 게시된 Cask를 바이트 단위로 재현함을 확인해 핀 값을 검증했고(`git hash-object` = `c1f90dc1`), `prepare-release.sh`의 tap 핀 preflight가 실제 tap과 일치함을 실행해 확인했다.

- **Homebrew tap 핀 검사를 GoReleaser 앞으로 옮겨 버전 소각을 막는다** (2026-08-10): 지금까지 tap predecessor 핀은 job의 **맨 끝** Cask 게시에서만 검증됐다. 그 지점에서 실패하면 immutable 릴리즈가 이미 존재하므로 되돌릴 수 없고, 복구 워크플로는 같은 태그의 같은 낡은 스크립트를 다시 돌리므로 그 버전은 영구히 Cask를 못 받는다 — v0.50.105가 그렇게 소각됐다. 같은 비교를 `verify-homebrew-tap-pins.sh`로 뽑아 GoReleaser **앞**에서 실행한다. tap은 public이라 쓰기 자격증명이 필요 없고, GoReleaser 이전에 자격증명을 두지 않는 기존 불변식을 건드리지 않는다. prep의 preflight도 같은 스크립트에 위임하므로 구현은 하나다. 세 실패 경로(헤드 드리프트·blob 드리프트·핀 부재)를 실제 tap 대상으로 구동해 fail-closed를 확인했다. 복구 워크플로에는 적용 범위(일시적 tap 쓰기 실패)와 비적용 범위(태그 스크립트 자체가 틀린 경우 → 새 좌표), 그리고 다른 ref의 스크립트를 쓰면 안 되는 이유를 명시했다.

- **A22 좌표를 v0.50.107로 전환** (2026-08-18): 좌표를 `v0.50.107`로 옮기고 금지 좌표 창을 `v0.50.106`·`v0.50.105`·`v0.50.104`로 민다. v0.50.106은 정상 게시되어 immutable이므로 다음 릴리즈는 정의상 새 좌표다. 좌표는 세 가지 리터럴 형태로 박혀 있어 각각 옮겼다 — v 접두 태그(`v0.50.106`), bare 버전(`0.50.106`: archive 이름·`COMPANION_VERSION`·`RELEASE_VERSION`), bare 패치 번호(`"106"`: `exactLineageTagVersionGuard`). bare 버전을 빼면 `A22_TAG`와 `A22_VERSION`이 어긋나고 lineage dispatch가 둘의 논리곱이므로 `prior_release_identity_mismatch`로 떨어지며, 패치 번호를 빼면 guard가 이전 좌표를 계속 주장한다. predecessor·역사 사실인 세 곳은 그대로 둔다 — `homebrewBridgeCask()`가 만드는 게시된 predecessor Cask와 hardening 테스트의 prior-cask 렌더(둘 다 `PRIOR_CASK_BLOB` 대조 대상), 그리고 `produce.sh`의 15초 측정(v0.50.104)·`verify-homebrew-tap-pins.sh`의 소각 선례(v0.50.105). lineage 세대는 A22로, `A22_A21_ANCESTOR_SHA`도 불변이다. 좌표를 옮긴 뒤 tap 핀 preflight를 실제 tap에 실행해 일치를 확인했다(head `9484e41a`, cask `c1f90dc1`).

- **v0.50.107 게시 후 Homebrew predecessor를 실제 tap 상태로 동기화** (2026-08-18): v0.50.107이 게시되며 tap head가 `957834c5`로 전진하고 Cask blob은 `02e77503`이 됐다. 게시가 성공하면 핀은 반드시 한 세대 낡으므로, 다음 릴리즈가 그 사실을 GoReleaser 뒤에서 발견하게 두지 않고 지금 맞춘다. 핀 값은 렌더러가 게시된 Cask를 바이트 단위로 재현함을 확인해 검증했다 — `render_homebrew_cask 0.50.107`의 출력이 tap의 `Casks/auto.rb`와 `cmp` 일치하고 `git hash-object`가 `02e77503`, sha256이 `7bbb0763`이다. `verify-homebrew-tap-pins.sh`를 실제 tap에 실행해 일치를 확인했고 homebrew·release hardening 스위트와 `internal/companionmanifest` Homebrew 테스트를 통과했다. predecessor fixture(`homebrewBridgeCask()`, hardening 테스트의 prior-cask 렌더)도 같은 좌표로 옮겼다.

- **A22 좌표를 v0.50.108로 전환** (2026-08-19): 좌표를 `v0.50.108`로 옮기고 금지 좌표 창을 `v0.50.107`·`v0.50.106`·`v0.50.105`로 민다(복구 워크플로는 한 세대 더 깊은 `v0.50.104`까지 유지한다 — 창의 불변식은 "release는 현재 좌표 바로 아래 연속 3세대, recovery는 그 집합 + 정확히 한 세대"다). v0.50.107은 정상 게시되어 immutable이므로 다음 릴리즈는 정의상 새 좌표다. 세 리터럴 형태를 각각 옮겼다 — v 접두 태그(`v0.50.108`), bare 버전(`0.50.108`: archive 이름·`COMPANION_VERSION`·`RELEASE_VERSION`·goreleaser의 `eq .Version`), bare 패치 번호(`"108"`: `exactLineageTagVersionGuard`). 이번 이동에서는 직전 이동(`e5b63173`)이 건너뛴 스테일 리터럴 7곳도 함께 정렬했다 — `.autopus/specs/SPEC-OMP-004/{plan,spec}.md`와 `internal/cli` fixture 5곳이 `0.50.106`에 머물러 있었다. 그 7곳은 좌표를 교차 검증하지 않으므로(106인 채로 v0.50.107 릴리즈 CI가 전부 녹색이었다) 게이트에 영향은 없었고, "이 리터럴은 현재 좌표와 같다"는 불변식을 복원한다. predecessor·역사 사실 네 곳은 그대로 둔다 — `homebrewBridgeCask()`가 만드는 게시된 predecessor Cask와 hardening 테스트의 prior-cask 렌더(둘 다 `PRIOR_CASK_BLOB` 대조 대상이며, `3cd9bf40`이 v0.50.107로 동기화해 둔 값이 다음 릴리즈의 predecessor로 정확하다), `produce.sh`의 15초 측정(v0.50.104), `verify-homebrew-tap-pins.sh`의 버전 소각 선례(v0.50.105). 반면 `ompcontextverify/historical_fixture_test.go`의 `AutoVersion`은 파일명과 달리 승격 대상 바이너리의 현재 좌표이므로 함께 옮겼다(`OMPVersion: omp/17.2.7` 오라클 핀은 불변). lineage 세대는 A22로, `A22_A21_ANCESTOR_SHA`도 불변이다. 검증: bash hardening 계약, `internal/companionmanifest`·`pkg/companionmanifest`·`pkg/promptlayer`·루트 패키지 테스트, `goreleaser check`, `actionlint`, 전체 `.sh`의 `bash -n`, golangci-lint 0건.

- **v0.50.108 게시 후 Homebrew predecessor를 실제 tap 상태로 동기화** (2026-08-21): v0.50.108이 게시되며 tap head가 `66d6d4fe`로 전진하고 Cask blob은 `1533b7f4`가 됐다. 게시가 성공하면 핀은 반드시 한 세대 낡으므로, 다음 릴리즈가 그 사실을 GoReleaser 뒤에서 발견하게 두지 않고 지금 맞춘다. 핀 값은 렌더러가 게시된 Cask를 바이트 단위로 재현함을 확인해 검증했다 — 릴리즈 자산의 `checksums.txt`에서 뽑은 네 아카이브 digest로 `render_homebrew_cask 0.50.108`을 돌린 출력이 tap의 `Casks/auto.rb`와 `cmp` 일치하고, `git hash-object`가 `1533b7f4`, sha256이 `db6f57cc`다. `verify-homebrew-tap-pins.sh`를 실제 tap에 실행해 일치를 확인했고(`match (head 66d6d4fe…, cask 1533b7f4…)`) homebrew Go 테스트와 bash hardening 계약을 통과했다. predecessor fixture(`homebrewBridgeCask()`, hardening 테스트의 prior-cask 렌더)도 같은 좌표로 옮겼다.

- **A22 좌표를 v0.50.109로 전환** (2026-08-22): 좌표를 `v0.50.109`로 옮기고 금지 좌표 창을 release `{108,107,106}` / recovery `{108,107,106,105}`로 한 세대 민다 — 창의 불변식은 "release는 현재 좌표 바로 아래 연속 3세대, recovery는 그 집합 + 정확히 한 세대"다. v0.50.108은 정상 게시되어 immutable이므로 다음 릴리즈는 정의상 새 좌표다. 세 리터럴 형태를 각각 옮겼다 — v 접두 태그(`v0.50.109`), bare 버전(`0.50.109`: archive 이름·`COMPANION_VERSION`·`RELEASE_VERSION`·goreleaser `eq .Version`), bare 패치 번호(`"109"`: `exactLineageTagVersionGuard`). 이번 세대는 좌표와 Homebrew predecessor 핀이 둘 다 `0.50.108`이라 문자열만으로는 구분되지 않으므로, 직전 전환(`4af41fbe`)이 건드리지 않은 자리를 기준으로 5줄을 동결했다 — `homebrewBridgeCask()`의 `version "0.50.108"`과 `TestHomebrewFormulaBridge_PublishedV050108TapPins`의 이름·digest·blob 단정, 그리고 `release-homebrew-hardening-test.sh`의 prior-cask 렌더 인자. `PRIOR_TAP_COMMIT`·`PRIOR_CASK_BLOB`은 해시라 스윕 대상이 아니다. `produce.sh`의 15초 측정(v0.50.104)과 `verify-homebrew-tap-pins.sh`의 소각 선례(v0.50.105)도 역사적 사실이므로 불변이다. lineage 세대는 A22로, `A22_A21_ANCESTOR_SHA`도 그대로다. 동결이 옳은지는 실제 tap으로 확인했다 — `verify-homebrew-tap-pins.sh`가 `match (head 66d6d4fe…, cask 1533b7f4…)`로 게시된 v0.50.108 상태와 일치하므로 predecessor는 한 세대 낡은 채 정확하다.

### Removed

- **프로덕션에서 쓰이지 않던 `PaneBackend`** (2026-08-09): 이름은 pane인데 실제로는 `runProvider`로 자식 프로세스를 띄우는 타입이었고, 프로덕션 참조는 없이 자기 자신을 검증하는 테스트와 fresh-judge 허용목록 항목만 남아 있었다. 이 오해를 부르는 이름 때문에 전송 선택 seam을 잘못 고를 뻔했으므로 제거한다. `pipelineBackendHasFreshExecutionSemantics`의 허용목록에서도 빠지며, 남은 두 내장 백엔드(`subprocessBackend`, `InteractivePaneBackend`)의 판정은 그대로다. `SelectBackend`의 주석에 자유 텍스트 호출자는 이 백엔드를 쓰면 안 된다는 계약을 명시했다.

### Fixed

- **연결 손실 1건에 재접속을 여러 번 수행해 등록을 중복시키던 a2a 전송** (2026-08-22): `ReconnectTransport`를 호출하는 드라이버는 셋이다 — receive 루프의 `handleReceiveError`, heartbeat 타임아웃 콜백, 그리고 외부 호출자(`pkg/worker/loop_lifecycle`, 토큰 로테이션의 `pkg/worker/auth`). `reconnectMu`는 이들을 **직렬화만** 했으므로 같은 연결 손실에 대해 각자가 차례로 완전한 재접속을 수행했다. 그 결과 뒤에 온 드라이버가 앞선 드라이버가 막 세운 연결을 다시 헐고 카드를 또 등록했고, 한 번에 하나의 연결만 받는 백엔드에서는 두 번째가 `ws write: websocket: close sent` 또는 `dial: connection refused`로 떨어졌다. `TestServer_ReconnectTransport_ReRegistersAgentCard`가 CI에서 정확히 이 서명으로 죽어 `main`의 `ci / test`를 red로 만들었고(run 32455040386), red CI는 `release` 잡을 skip시키므로 릴리즈 게이트가 막혔다. 전송에 세대 카운터를 도입해 드라이버가 "지금 재접속"이 아니라 "내가 본 이 연결을 교체"를 요청하게 했다 — receive 루프는 `Receive` 직전 세대를 포착해 실패 시 그 세대로 요청하고, 세대가 이미 지나갔으면 재접속은 no-op이다. 직렬화가 아니라 통합(coalescing)이므로 손실 1건에 재접속 1회·등록 1건이 보장된다. 같은 창에서 다시 끊어진 연결의 복구가 루프 1회 지연될 수 있는데 이는 루프의 backoff가 이미 처리하는 경우이고, 반대로 중복 재접속은 안전하게 만들 방법이 없다. 공개 `ReconnectTransport`는 세대를 갖지 않은 외부 호출자용으로 무조건 재접속을 유지한다 — `auth`가 `SetAuthToken` 직후 새 연결을 강제하는 경로가 통합에 삼켜져서는 안 된다.

- **포화된 러너에서 pid 기록을 기다리지 않던 POSIX 설치기 테스트 2건** (2026-08-22): `TestPOSIXInstallerTimeoutKillsReparentedTermResistantChild`와 `TestPOSIXInstallerBoundedCommandTimeoutCleansProcessTree`는 helper가 백그라운드 자식의 pid를 파일에 쓸 것이라 가정하고 readiness 핸드셰이크 없이 그 파일을 읽는다. 그런데 `run_bounded_command 3`이 helper를 3초에 죽이므로, 전체 모듈 병렬 실행(`-race`, 12-way)에서는 helper의 `sh` 기동과 프로세스 생성 두 번이 그 예산 안에 pid 공개까지 도달하지 못해 `open .../child.pid: no such file or directory`로 죽었다(2/2 실패, 격리 실행은 통과). helper는 영원히 hang하므로 bound는 항상 발동하고 exit 124 단정과 reparented child 종료 단정은 예산과 무관하다 — 바꾼 것은 helper 기동에 줄 여유뿐이다. 예산을 6초, elapsed 상한을 12초로 올린다(`bf211386`이 pane 예산을 프로덕션 sleep 위로 올린 것과 같은 계열). 같은 파일의 `TestPOSIXInstallerVersionSmokeBoundsCapturedOutput`은 예산이 있지만 단정이 **exit 124가 아님**을 요구하므로(출력 상한이 타임아웃보다 먼저 발동해야 한다) 예산을 올리면 단정이 약해져 의도적으로 그대로 뒀다.

- **릴리즈가 추가한 무시 패턴이 기존 프로젝트에 영원히 도달하지 않던 배치** (2026-08-22): `updateGitignore`의 프로덕션 호출부는 `init.go` 한 곳뿐이었다. 그래서 `.omp/rules/`·`.omp/agents/`·`.omp/config.yml`·`.omp/extensions/`처럼 직전 릴리즈들이 추가한 패턴은 **`auto init`을 새로 돌린 프로젝트에만** 들어가고, 이미 초기화된 프로젝트는 `auto update`를 몇 번 돌려도 받지 못했다. omp의 규칙·확장 발견이 gitignore 인식 글롭이라는 비대칭 때문에 이 패턴들은 단순 위생 항목이 아니다 — 빠지면 생성 표면이 git에 노출되고 doctor의 hygiene 점검이 걸린다. 실제로 이 워크스페이스 루트는 omp 플랫폼을 새로 설치한 뒤에도 `.gitignore`에 `.omp` 항목이 0건이었다. `update`가 이 쓰기를 소유하게 해 두 진입점의 무시 표면을 일치시킨다. 쓰기는 플랫폼 방출보다 **앞**에 둔다 — 뒤에 두면 생성 표면이 무시 항목보다 먼저 생겨 그 사이에 git에 노출된다. `updateGitignore`를 `planGitignoreUpdate`(읽기 전용 판정)와 쓰기로 쪼개 `--plan`이 `.gitignore would be updated (N pattern(s))`로 예고하고 실제 쓰기가 같은 판정을 쓰게 했다 — preview가 누락한 쓰기가 나올 수 없다. 이미 만족된 파일에서는 아무것도 쓰지 않고 아무것도 보고하지 않으며, 사용자 항목은 그대로 살아남는다.

- **`--self --check`가 CLI가 설치할 수 없는 릴리즈를 그냥 권하던 문제** (2026-08-22): 소유권 게이트는 `installSelfUpdateReleaseWithOperation`에 있는데 `--check`는 그 앞에서 반환한다. 그래서 Homebrew나 Autopus Desktop이 소유한 설치에서도 `업데이트 가능: v0.50.91 → v0.50.108` 한 줄만 나오고, 그 안내를 따라 `--self`를 실행하면 `manager-required`로 거부된다. 게이트가 없던 v0.50.91 이하에서는 같은 안내가 관리형 슬롯 바이너리를 실제로 덮어써 서명 매니페스트의 `artifact_digest`와 불일치를 만들고, Autopus Desktop broker가 `managed_adk_broker_current_slot_rejected`(exit 126)로 슬롯을 거부하게 만든다 — 즉 이 한 줄이 CLI를 실행 불가 상태로 이끄는 안내였다. check 표면을 `reportSelfUpdateAvailability` 하나로 모아 가용성 한 줄이 단독으로 나올 수 없게 묶고, 관리형 설치에서는 소유 관리자와 경로를 뒤에 붙인다. 경로 해석 실패는 침묵한다 — 프로브가 읽기 불가한 실행 경로를 check 오류로 바꿔서는 안 된다. 자기 소유 설치의 출력은 한 줄 그대로다.

- **v0.50.108 릴리즈 게이트를 막은 `TestTaskPoller_OnTaskCallback` 패닉** (2026-08-21): 콜백이 `called.Store(true)`를 먼저 실행하고 `receivedData.Store(...)`를 나중에 실행했는데, 테스트는 `require.Eventually`로 `called`만 기다린 뒤 곧바로 `receivedData.Load().(string)`을 단정했다. 두 저장 사이에 goroutine이 선점되면 `interface conversion: interface {} is nil, not string`으로 패닉하며 패키지 전체가 FAIL한다 — v0.50.108 태그의 `ci / test`가 정확히 이렇게 죽어 `release` 잡이 skip됐고(재실행에서 통과), 릴리즈 게이트가 제품 결함이 아닌 테스트 결함으로 막혔다. 콜백의 저장 순서를 뒤집어(페이로드를 먼저 공개하고 플래그를 나중에 세운다) 창을 없애고, 단정도 `require.True(t, ok, ...)`로 바꿔 다음에 같은 계열 문제가 나면 패닉이 아니라 원인을 지목하는 실패가 되게 했다. `-race -count=300 -p 12 -parallel 12`로 확인했다.

- **omp 규칙 14개가 세션에 하나도 도달하지 않던 배치** (2026-08-18): 어댑터는 규칙을 `.agents/rules/autopus/<name>.md`에 썼지만 omp는 각 규칙 루트를 **비재귀**로만 훑는다. 그래서 14개가 디스크에는 있는데 세션에는 0개가 도달했다 — 라이브 RPC 세션의 `/dump` 시스템 프롬프트에 `<domain-rules>` 블록 자체가 없고, `omp ttsr list --json`에도 트리거를 가진 3개(`shell-portability`·`lore-commit`·`worktree-safety`)가 등록되지 않았다. 같은 파일을 비재귀 루트로 옮기면 세 경로로 나뉘어 전부 도달한다 — `<domain-rules>` 9개, TTSR 3개, `alwaysApply` 본문 주입 2개. omp에는 `rules.customDirectories` 계열 설정 키가 없어(`ttsr.builtinRules`·`ttsr.disabledRules`만 존재) 하위 디렉터리를 등록해 우회할 방법이 없으므로, 네임스페이스를 디렉터리에서 파일명 접두사로 바꿔 `.omp/rules/autopus-<name>.md`로 방출한다. `.agents/rules/`를 더 이상 건드리지 않으므로 그 공유 디렉터리의 충돌 표면도 같이 사라졌다. 소유 경계는 접두사와 매니페스트 기록이며, 같은 디렉터리의 사용자 파일(`.omp/rules/mine.md`, `.omp/RULES.md`)은 Clean 후에도 바이트 동일하게 남는다. 이전 매니페스트가 지목하는 레거시 경로는 prune 루트에 남겨 한 번의 `auto update`로 비워지고 빈 디렉터리까지 접힌다. 셸에 설치된 17.3.5와 CI가 핀한 17.2.7 양쪽에서 14/14를 관측했다.

- **생성 규칙 표면을 gitignore 파일명 글롭으로 덮으면 발견이 죽는 문제** (2026-08-18): `auto init`이 심는 무시 패턴을 `.omp/rules/`(디렉터리 형태)로 고정한다. 같은 워크스페이스에서 한 줄만 바꿔 측정한 결과 파일명 글롭 `.omp/rules/autopus-*.md`는 규칙 14개를 omp 발견에서 전부 떨어뜨리고(`<domain-rules>` 9→0, TTSR 3→0, `alwaysApply` 2→0) 와일드카드 `.omp/rules/*`는 사용자 파일까지 떨어뜨리는데, 디렉터리 패턴 `.omp/rules/`와 루트 고정형 `/.omp/rules/`는 아무것도 억제하지 않는다. 패턴을 아예 빼는 선택은 doctor의 "runtime/generated unignored files" 위생 점검을 깨므로 답이 아니다. 이 비대칭은 git 저장소 안에서만 발현한다 — `git init` 없는 디렉터리에서는 글롭을 넣어도 14개가 그대로 발견되므로, 회귀 테스트는 워크스페이스를 `git init`한 뒤 프로브한다. 무시된 디렉터리 안의 파일은 negation으로 되살릴 수 없으므로(git 계약), 그 안의 자기 규칙을 추적하려면 `git add -f`를 쓰거나 규칙을 `.omp/rules/` 밖에 두라고 문서에 적었다.

- **생성 확장(`.omp/extensions/`)이 무시 목록에서 빠져 git에 노출되던 문제** (2026-08-19): 컨텍스트 브리지를 opt-in하면 `.omp/extensions/autopus-context.ts`와 `autopus-pipeline.ts`가 생성되는데 무시 패턴이 없어 `git status`에 그대로 남았다. 규칙과 같은 비대칭이 확장 탐색에도 적용되는지 몰라 무측정 변경을 피했다가, `autopus-pipeline.ts`의 `pi.registerCommand("autopus-pipeline")`을 관측 지점으로 삼아 실측했다 — 무시 없음: 커맨드 등록됨, 디렉터리 패턴 `.omp/extensions/`: **등록됨**, 파일명 글롭 `.omp/extensions/autopus-*.ts`: **등록 안 됨**. 규칙 표면과 동일한 규칙이 성립하므로 `auto init`의 무시 목록에 디렉터리 형태로 추가하고, 파일명 글롭 형태를 금지 패턴 단정에 넣었다. `ompDiscoveryRoots`에도 `.omp/extensions/`를 등록해 앞으로 이 경로에 파일명형 패턴이 들어오면 테스트가 막는다.

- **omp 단독 프로젝트에서 해소 불가능한 claude 경고로 doctor가 영구 FAIL이던 판정** (2026-08-18): `platforms: [omp]`만 구성한 워크스페이스에서 omp 점검이 전부 OK인데도 `.claude/settings.json not found (run 'auto init' to generate)`와 `Rule Conflicts`가 떴다. omp 어댑터는 `.claude/**`를 절대 만들지 않는 것이 명시적 계약이므로 그 지시는 영원히 이행될 수 없고, 사용자에게 남는 것은 지워지지 않는 빨간 항목뿐이었다. claude 전용 점검(`Hooks & Permissions` 섹션과 그 본문, `Rule Conflicts`, JSON의 `doctor.hooks.*`·`doctor.permissions.allow`·`doctor.rule_conflict.*`)을 `claude-code`가 구성 플랫폼에 있을 때만 수행한다. `claude-code`를 구성한 프로젝트의 동작은 그대로다.

- **autopus.yaml이 없는 디렉터리에서 합성 기본 설정으로 진행하던 fail-open** (2026-08-18): 설정이 없으면 로더가 `DefaultFullConfig`(플랫폼 `claude-code`)를 합성해 돌려주는데 호출자들이 그 사실을 무시했다. 그래서 프로젝트가 아닌 디렉터리에서 `auto doctor`가 `[OK] autopus.yaml (mode: full)`을 출력한 뒤 `.claude/**` 부재로 ERROR 5건을 쏟고, `auto update --preview`는 그 자리에 `create autopus.yaml`과 하네스 전체 스캐폴딩을 계획했다. Orca 사용자의 에이전트 터미널 cwd는 워크트리 상위(워크스페이스 루트)인 경우가 정상이므로, 이 경로는 git 저장소 밖에 유령 프로젝트를 만든다. 이제 `doctor`·`update`(preview 포함)·`platform list/add/remove`는 `autopus.yaml` 부재 시 `auto init`과 `--dir`를 안내하며 비정상 종료하고, `doctor --json`은 `project_missing` 코드로 실패한다. `auto init`은 종전대로 기본값으로 동작하고, 메타 워크스페이스 루트의 `runWorkspaceUpdate` 분기는 가드보다 앞에 두어 영향이 없다. 같은 변경에서 어느 디렉터리에서 실행해도 배너가 `autopus-adk`로 표시되던 원인도 제거했다 — `doctor`와 `check`가 프로젝트 이름 대신 하드코딩 리터럴을 넘기고 있었다.

- **릴리즈 게이트를 막던 pane 테스트 예산 부족** (2026-08-18): `TestInteractivePaneBackend_CompletionCollectionAndCleanupFailuresStayPane`이 요청 예산을 `300ms`로 잡았는데, 그 예산 안에서 프로덕션이 반드시 소모하는 실시간 sleep이 `200ms`다 — 붙여넣기와 Enter 사이의 `promptRegisterDelay` 타이머와 launch 직후의 등록 sleep. 여유가 `100ms`뿐이라 부하가 걸린 러너에서 Go 타이머가 그 창 안에 스케줄되지 못하면 `launch enter error: context deadline exceeded`로 죽었고, 정작 검증 대상인 `TimedOut`·bounded cleanup 단정에는 도달하지 못했다. 예산을 `2s`로 올려 `TestExecute_S12_TimeoutDeterministic`과 같은 자리에 둔다 — stub detector는 절대 완료하지 않으므로 단정은 한 줄도 바뀌지 않는다. `promptRegisterDelay`는 배포 동작이므로 건드리지 않았다: 300ms 예산으로 실패하는 것 자체는 옳은 동작이고, 문제는 타이밍을 검증하지 않는 테스트가 그 예산을 쓴 것이었다. 같은 파일의 다른 Execute 테스트는 500ms~3s를 쓰고 있어 이 테스트만 어긋나 있었다. 오버서브스크립션(`-p 12 -parallel 12`) 아래 5회 반복 통과를 확인했다.

- **doctor OMP readiness 플레이크를 진단 불가로 만들던 증거 부재** (2026-08-18): `TestOMP002_S10_DoctorCLIProjectsStableOMPChecksInTextAndJSON`이 CI에서 rpc 세 capability를 `reason=event_missing`으로 실패했는데, 이 값은 코드상 "RPC가 exit 0으로 끝나고 loopback provider 2회 요청과 receipt 검증까지 통과했지만 인식 가능한 프레임이 하나도 없었다"만을 뜻한다 — 데드라인이 실제로 만료됐다면 `classifyOMPProbeError`가 `timeout`을 붙이므로 값이 달라진다. 즉 데드라인을 올려도 고쳐지지 않는 신호이고, `ompDoctorTotalTimeout`·`ompReadinessBehaviorTimeout`은 릴리즈에 고정된 배포 동작이므로 추측으로 손대지 않는다. 대신 hermetic fixture가 프레임을 출력한 **뒤** `emitted-frames=N`을 invocation 로그에 남기고, healthy 단정이 실패하면 그 로그 전체를 실패 메시지에 첨부한다. 다음 발생에서 "자식이 프레임을 쓰지 못함"과 "썼지만 부모 capture에 도달하지 못함"이 한 번에 갈린다. fixture의 프레임 출력을 제거한 채 실행해 CI와 같은 서명(`event_missing`×3, `loopback-provider-requests=2`, receipt 정상)을 재현하고 새 진단이 `emitted-frames=0`으로 드러나는 것을 확인했다.

- **repo가 아닌 루트에 `.git/`을 조작 생성하던 root-local git hook 설치** (2026-08-17): `adapter.SupportsRootGitHooks`가 `.git` **부재**를 `true`로, `.git` 디렉터리는 내용을 보지 않고 `true`로 판정했다. 그래서 codex·opencode 어댑터가 `.git/hooks/`를 `MkdirAll`하며 git이 절대 실행하지 않는 `pre-commit`·`commit-msg`를 써넣었고, repo가 아닌 체크아웃(형제 repo를 담는 meta workspace)에는 `HEAD`·`config`·`objects`·`refs`가 없는 가짜 `.git/` 디렉터리가 남았다. 훅이 죽는 것보다 나쁜 부작용은 그 디렉터리가 다른 도구에게 "여기가 repo다"라고 거짓 신호를 준다는 점이다. 이제 판정은 읽을 수 있는 `.git/HEAD`를 요구한다 — linked worktree의 gitdir 파일은 종전대로 제외되고, `HEAD` 없는 `.git` 디렉터리는 repo가 아니라 이 버그의 잔여물로 취급한다. 나중에 `git init`하는 루트는 다음 `auto update`에서 훅을 받으므로 기능 손실은 없다. 호출자는 `codex_hooks.go`·`codex_transaction.go`·`opencode_plugin.go`·`opencode_transaction.go` 4곳이며, 루트 manifest 중 codex·opencode만 `.git/hooks/*`를 추적하던 이유가 정확히 이것이다. 어댑터가 필터한 결과로 manifest를 만들므로 stale 엔트리는 다음 update에서 자동 정리된다. 회귀 테스트로 4개 `.git` 상태(부재·worktree 파일·`HEAD` 있는 디렉터리·`HEAD` 없는 디렉터리)와 non-repo에서 `.git`이 생기지 않음을 어댑터 레벨에서 고정했다. 기존 테스트 4개가 bare temp dir을 repo처럼 쓰며 훅이 써지길 기대하고 있었는데 — 특히 헬퍼 `makeWorkspaceRepo`가 `HEAD` 없는 `.git`을 만들고 있었다 — 그 fixture들이 실제 gitdir을 만들도록 고쳐 훅 설치 경로를 진짜로 통과하게 했다. 빌드한 바이너리로 repo·non-repo 두 루트에 `init`을 실행해 확인했다: non-repo는 `.git` 미생성 + 서피스 정상 설치, real repo는 훅 2개 정상 설치.

- **`recheck`가 pane 터미널에서 자식 프로세스로 떨어지던 전송 선택** (2026-08-09): `runRecheck`가 `runProvider`를 직접 호출해 전송 계층을 통째로 우회했다. 그래서 cmux·tmux와 그 위에 올라간 Orca 터미널에서도 두 라운드가 pane이 아닌 자식 프로세스로 실행됐고, receipt의 `backend`는 실제 실행과 무관하게 항상 `subprocess`로 보고됐다. 이제 라운드마다 터미널에 맞는 전송을 고른다 — pane 지원 터미널은 `InteractivePaneBackend`, plain 터미널·강제 subprocess 모드·OMP 같은 에이전트 런타임은 직접 실행 — 그리고 evidence의 backend 이름은 실제로 실행한 전송을 따른다. `SelectBackend`는 쓰지 않는다: 그것이 돌려주는 subprocess 백엔드는 JSON 스키마를 강제하는데 `recheck`는 consensus·pipeline·relay와 같은 자유 텍스트 전략이다. pane 팬아웃 래퍼를 건너뛰는 가드는 유지되지만, 이제 전송이 아니라 래퍼만 건너뛴다.

- **pane 터미널에서 `recheck`가 재유도 없이 끝나던 라우팅** (2026-08-09): `RunOrchestra`는 전략 분기보다 먼저 pane 러너로 위임하므로, cmux·tmux 같은 pane 지원 터미널에서 `--strategy recheck`가 relay·debate·interactive 분기를 모두 비껴가 일반 pane 팬아웃으로 떨어졌다. 그 경로는 프로바이더당 1라운드만 실행하므로 재유도가 일어나지 않은 1라운드 답변이 `recheck` 결과로 반환됐다. 이제 `recheck`는 터미널 종류와 무관하게 자신의 2라운드 루프를 소유하며, 각 라운드의 전송은 위 항목대로 터미널에 맞춰 고른다. 두 진입점(`RunOrchestra`, `RunPaneOrchestra`) 모두에 가드를 두되 서로 위임하지 않아 순환하지 않는다. `auto orchestra`의 전략 목록 오류 메시지에도 빠져 있던 `recheck`를 추가했다.

- **Codex 최상위 모델 부재 시 세대를 건너뛰던 폴백** (2026-08-09): 요청한 Codex 모델이 런타임 카탈로그에 없으면 해결기가 카탈로그의 나머지를 무시하고 하드코딩된 `gpt-5.5`로 직행했다. 프론티어 모델 권한이 없는 ChatGPT 계정도 같은 세대의 균형 모델(`gpt-5.6-terra`)은 광고하므로, 최상위 티어 요청이 오히려 한 세대 낮은 모델로 떨어졌다 — 티어를 올리지 않았을 때보다 나쁜 결과다. 이제 프론티어 요청은 같은 세대 균형 모델을 먼저 시도한 뒤에만 legacy로 내려간다. 균형·소형 티어의 폴백은 바뀌지 않는다: 소형 티어는 명시적으로 싼 모델이므로 더 큰 모델의 대체재로 승격하지 않는다. 카탈로그에 아는 모델이 하나도 없으면 종전대로 런타임 기본값에 위임한다. 폴백은 이미 `Codex model fallback: requested=... selected=... reason=model_unavailable`로 stderr에 보고되고 있었고 그 형식도 그대로다.

### Added

- **규칙이 실제로 omp 세션에 도달하는지 관측하는 라이브 오라클** (2026-08-18): `TestOMPRules_LiveSessionReceivesEverySourceRule`은 격리 프로필로 실제 omp를 RPC 모드로 띄워 `/dump` 시스템 프롬프트와 `omp ttsr list --json`을 읽고, 방출된 frontmatter에서 도출한 기대 경로(트리거 → TTSR, `alwaysApply` → 본문 주입, 그 외 → `<domain-rules>`)와 관측을 대조해 세 경로의 합집합이 `content/rules/` 전체와 같은지 확인한다. 9/3/2 분해는 하드코딩하지 않고 합집합만 14로 고정하므로 분류 정책이 바뀌어도 오라클이 살아 있다. 기존 인수 테스트가 디스크상의 frontmatter 형태만 검사해 "생성은 됐지만 세션에 도달하지 않는" 상태를 녹색으로 통과시켰기 때문에 추가했다. 기본은 skip이고 `AUTOPUS_OMP_RULES_LIVE=1`에서 동작하며, CI의 `omp-native-smoke` 잡이 이미 검증해 둔 핀 바이너리(omp 17.2.7)를 PATH 심으로 재사용해 같은 잡에서 실행한다. 두 가지 변이(규칙을 옛 `.agents/rules/autopus/`로 되돌리기, `.omp/rules/autopus/` 하위 디렉터리로 옮기기)로 실패를 확인해 비공허성을 검증했다.

- **Gemini per-route 명령 표면 19개 완성** (2026-08-18): 생성기는 허용목록 없이 `templates/gemini/commands/auto`를 순회해 `.tmpl` 하나당 `.toml` 하나를 내보내므로, 8개만 나오던 원인은 템플릿 11개의 부재뿐이었다. `SPEC-ADK-ULTRA-EFFICIENCY-001`은 19-route 인벤토리를 고정하면서 Gemini 쪽은 skills 표면만 메웠고 command 표면은 건드리지 않았는데, Gemini 자신의 router 템플릿은 이미 19개를 광고하고 있었다. 빠져 있던 11개(`dev`·`doctor`·`goal`·`map`·`secure`·`setup`·`status`·`test`·`update`·`verify`·`why`)를 추가하고 전체 집합을 회귀 테스트로 고정했다.

- **`balanced` 프리셋에서 executor를 최상위 티어로 승격** (2026-08-09): 기본 품질 프리셋이 `planner`·`architect`·`spec-writer`·`security-auditor`에만 주던 최상위 티어를 `executor`에도 준다. 근거: 여유가 남아 있던 유일한 Go 시맨틱 과제군에서 프론티어 티어가 42/45, 중간 티어가 36/45였고 어떤 멀티에이전트 구성도 그 격차를 메우지 못했다(최선의 논증 장치는 5콜에 40/45). 그 문항들은 "코드가 정확히 무엇을 하는지 예측"하는 executor형 과제이며, executor의 산출물은 이후 모든 역할이 검토하는 대상이다. 측정된 적 없는 열린 판단 역할(planner·architect·spec-writer)의 티어는 근거 부재를 강등 사유로 삼지 않고 그대로 둔다. Codex 매핑에서 최상위 티어는 모델과 reasoning effort를 함께 올리므로 executor는 `gpt-5.6-terra`/`medium`에서 `gpt-5.6-sol`/`xhigh`로 바뀌며, 카탈로그가 해당 모델을 광고하지 않는 환경에서는 기존 opus 역할과 동일하게 `gpt-5.5`로 폴백한다. `tester`·`reviewer`·`debugger`·`devops`·`validator`·`explorer`는 중간 티어로 남고 `ultra` 프리셋은 바뀌지 않는다.

- **합의 미달 차단 게이트 `--require-agreement`** (2026-08-09): `auto orchestra run --strategy consensus --require-agreement <0-1>`은 `ConsensusMetrics.AgreementRatio`가 지정한 하한 미만이면 실행을 `blocked`로 끝낸다 — `terminal_state`와 `gate_status`가 `blocked`, `degraded_reasons`에 `agreement_below_floor`가 붙고, receipt를 먼저 방출한 뒤 0이 아닌 코드로 종료한다. 근거: 45문항 2중 함정 과제를 두 독립 계보로 풀렸을 때 두 provider가 합의한 답만 채택하면 정확도가 61%에서 90%로 올랐고 불일치가 결함 문항의 93%를 잡았다. 반대로 그 불일치를 모델 라운드에 되먹이는 것은 90 model-question 통합 측정에서 아무 효과가 없었으므로(`p=1.000`), 이 신호는 생성기가 아니라 사람·게이트로 향하는 트립와이어로만 노출한다. 하한은 포함 비교이며 `0`(기본)은 게이트를 끄므로 기존 호출자의 동작은 바뀌지 않는다. 범위 밖 값과 consensus 아닌 전략에서의 사용은 실행 전에 거부한다.

- **단일 프로바이더 재검토 전략 `recheck`** (2026-08-09): `auto orchestra run --strategy recheck`는 프로바이더 하나를 두 라운드 실행한다. 1라운드는 독립 응답이고, 2라운드는 원 과제와 **자기 자신의 1라운드 답변만** 보여주며 재유도를 요구한다. 피어 출력은 포함하지 않는다. 근거: 프론티어 쌍(`gpt-5.6-sol` + `claude-sonnet-5`)으로 4중 함정 45문항을 측정했을 때 강한 참가자에게 피어 내용은 아무 값이 없었지만(peers-only 대 own-only 불일치 1대1, `p=1.000`) 재유도 자체는 39/45에서 44/45로 올렸고, 이는 두 모델 중 하나라도 맞힌 oracle 상한과 같다. 같은 45문항에서 논증 장치 전체(2모델×2라운드+판사)는 40/45에 5콜을 썼고 `recheck`는 44/45에 2콜을 쓴다. 최종 답은 항상 재유도된 2라운드 답변이며, 1라운드 답변은 `Responses`·`RoundHistory`·`orchestration_run_receipt.v1`의 `recheck_r1`/`recheck_r2` provider receipt에 증거로 남는다. 프로바이더를 2개 이상 넘기면 fan-out을 조용히 버리지 않고 실패한다. 기존 다섯 전략의 동작은 바뀌지 않는다.

- **Orchestra run의 기계 판독 가능한 합의 증거 노출** (2026-08-08): `auto orchestra run`은 provider 합의·이견·quorum·veto를 이미 `orchestration_run_receipt.v1`로 계산하고 있었지만 CLI 경계에서 rendered markdown과 사람용 요약만 남기고 버렸으므로, 스크립트가 provider 불일치로 게이트할 방법이 없었다. `--json`/`--format json`이 공용 CLI 봉투로 그 receipt를 그대로 내보내고, gate가 막힌 실행도 실패를 반환하기 전에 receipt를 먼저 방출해 차단 사유를 증거로 남긴다. 봉투 status는 degraded 실행을 `warn`으로 투영해 호출자가 markdown을 파싱하지 않고 분기할 수 있다. `ConsensusMetrics`에는 `agreement_ratio`를 추가해 claim이 하나도 없는 경우를 `1`로 정의하고 항상 직렬화하므로, 각 호출자가 0으로 나누는 계산을 재구현하지 않는다. 근거: 두 독립 계보로 45문항 2중 함정 과제를 측정했을 때 두 provider가 합의한 답만 채택하면 정확도가 61%에서 90%로 올랐고, 불일치가 결함 문항의 93%를 잡았다. 기본 text 출력과 기존 종료 코드는 바뀌지 않는다.

- **OMP 네이티브 멀티에이전트 실행·모델 라우팅·컨텍스트 승격 완결 (SPEC-OMP-002/003/004)** (2026-08-04): `/auto go`의 생성 표면을 OMP 자체 `task`·`hub`·`todo`가 소유하는 단일 DAG로 전환하고, planner→executor→validator/reviewer/security 순서와 격리 재시도, 정확한 다섯 필드 receipt, fail-closed completion gate를 20개 workflow skill에 고정했다. child task는 기본적으로 부모 모델을 상속하며 opt-in 역할 프로필만 `omp models --json --no-extensions`의 실제 capability catalog에서 검증된 selector·thinking으로 투영하고, required route의 미해결·비호환 후보는 실행 전에 차단한다. active OMP RPC는 session·binding·model scope·config hash를 다시 검증한 뒤 body-free native route와 bounded context plan을 정확히 한 번 승격하고, stale/partial 응답과 다른 프로세스·세션의 결과를 거부한다. 생성·갱신은 rooted transaction, 0600 journal/backup/receipt, credential-free reverse delta, doctor freshness·ownership 검증으로 원자화하고, 설정과 산출물이 같으면 byte-stable no-op을 보장한다. Orca orchestration은 사용자 요청이 명시된 durable cross-worktree run에만 선택하며 OMP-local 기본 경로와 중첩 DAG를 만들지 않는다.

- **v0.50.98 OMP production evidence의 로컬 단일 실행 경계** (2026-08-04): GitHub Actions가 provider secret으로 별도 canary와 승격을 반복하던 두 workflow를 제거하고, release operator가 한 번 시작하는 `prepare-release.sh --apply` 안에서 deterministic 40-call AB/BA plan, 실제 candidate, provider credential을 root-owned sandbox로 격리해 `nobody`로 순차 실행한다. `gpt-5.6-sol`의 272k model window에 맞춘 9/9/2 split은 마지막 2-call segment가 compaction 전 reset pair만 추가해 cohort median reduction을 왜곡했으므로, production authority를 `320000` model window와 동일한 결정적 10/10 paired segment로 함께 올린다. 각 segment는 fresh full/optimized OMP RPC process·session을 사용하고 session sequence reset, 네 receipt의 전역 유일성, segment 내부 process/session reuse, provider authority 불변을 검증해 baseline만 유리하게 초기화하거나 segment 간 history를 섞는 증거를 거부한다. 성공 report는 두 process/session start를 각 variant에 고정하고 회전된 K2 키로 서명해 active freshness, exact source/candidate/static policy, credential-free public HTTPS orphan-tag readback을 검증한 뒤 release coordinate를 원자적으로 게시한다. Release Actions는 같은 immutable evidence를 역사 모드로 재검증만 하며 provider credential을 보유하거나 canary를 재실행하지 않는다.

- **긴 세션의 sticky 규칙 재부착 (SPEC-STICKYRULE-001)** (2026-08-02): `alwaysApply: true`를 선언한 규칙을 고정된 프롬프트 주기마다 다시 주입해, 모든 응답을 지배하는 지시가 세션 시작에만 있지 않고 긴 대화 후반에도 살아 있게 한다. `alwaysApply`는 기존 세 값 분류(always/paths-scoped/hook-fired) 위에 얹히는 직교 boolean 플래그이며 네 번째 클래스가 아니고, `hook-fired`와의 조합은 검증 단계에서 거부한다. sticky 규칙이 하나 이상이고 플랫폼이 claude-code일 때만 컴파일러가 기존 매니페스트 `.claude/hooks/autopus/conditional-rules.json`에 sticky 집합을 기록하고 `auto rules sticky --event UserPromptSubmit`를 실행하는 timeout 5의 `UserPromptSubmit` 훅 항목 하나를 등록한다(두 번째 매니페스트는 만들지 않는다). codex·gemini·opencode·omp에는 항목도 sticky 매니페스트도 만들지 않으며, 규칙 frontmatter를 보존하는 플랫폼에서는 `alwaysApply`를 원문 그대로 남긴다. 런타임은 `.claude`를 가진 최근접 상위 디렉터리를 프로젝트 루트로 잡고, gitignore된 `.autopus/runtime/sticky-rules/` 아래에 raw session_id의 소문자 hex SHA-256을 파일명으로 쓰는 세션별 프롬프트 카운터를 유지해 경로 순회를 표현 불가능하게 만든다. 주입은 첫 프롬프트와 (index-1) mod N == 0인 프롬프트에서 일어나고 N은 `autopus.yaml`의 `hooks.sticky_cadence`(없거나 0 이하이면 기본 8)에서 온다. 출력은 `hookSpecificOutput.hookEventName`이 UserPromptSubmit인 구조화 형식으로 규칙 이름과 frontmatter를 제거한 본문을 `additionalContext`에 담으며, 본문당 4000바이트와 합계 6000바이트 상한에서 규칙 이름 역순으로 떨어뜨린 뒤 한 줄 절단 고지를 붙이고, 상태는 7일 보존·200개 상한으로 정리한다. UserPromptSubmit의 종료 코드 2는 사용자 프롬프트를 지우므로 모든 경로에서 0으로 종료하고(최상위 deferred recover가 부분 stdout을 폐기), 프롬프트 본문·raw session_id·transcript 경로·작업 디렉터리는 기록하지 않는다. 상태 디렉터리 구성요소와 카운터 파일 leaf를 모두 `os.Root` 프레임에서 일반 파일·하드링크(link count) 검사를 거쳐 열므로 저장소가 심어둔 심볼릭 링크나 하드링크로 체크아웃 밖을 생성·덮어쓰기·삭제할 수 없고, 봉쇄 거부는 stdout·stderr 없이 종료 코드 0인 무해한 whole-run 결과다. `UserPromptSubmit`은 이벤트 키가 아니라 항목 단위로 소유하므로 사용자가 직접 작성한 같은 이벤트 훅은 재생성에서 살아남고 낡은 autopus 항목만 회수된다. 배송된 sticky 규칙은 `language-policy`와 `objective-reasoning`이고, `auto rules sticky`가 새로 생겼으며 `auto rules list`에 sticky 열과 유효 주기 표시가 추가됐다. 커버리지는 `pkg/rulecond` 88.7%, `pkg/config` 89.1%, `pkg/content` 93.8%, `pkg/adapter/claude` 86.9%, CLI sticky 파일 87–92%이고, 코드 리뷰는 blocker 0으로 APPROVE, 적대적 보안 감사는 3라운드에서 PASS로 수렴했다(2라운드가 git clone PoC로 leaf 파일 봉쇄 갭을 재개했고 3라운드가 6000회 경합·FIFO·상대 경로 심링크·하드링크에 대해 폐쇄를 확인). 4000바이트 상한을 주입 본문이 아니라 소스 파일 전체에서 측정하는 fail-closed 선택과 UserPromptSubmit의 항목 단위 소유권은 수용된 편차로 SPEC의 `research.md`에 기록했다.

- **omp(oh-my-pi) 플랫폼 최소 표면 지원 (SPEC-OMP-001)** (2026-08-01): `pkg/adapter/omp/` 어댑터가 규칙 14종을 `.agents/rules/autopus/`로, 에이전트 16종을 `.omp/agents/`로 방출하고 사용자 소유 `.omp/config.yml`에는 마커 관리 섹션만 기록한다. frontmatter 인식 키가 없는 규칙은 결정론적 description 합성으로 omp 세션 발견을 보장한다(라이브 RPC 실측 14/14, trigger 규칙 3종은 TTSR 라우팅 유지). 스킬은 opencode>codex>omp 전순서 양보, 커맨드는 opencode에만 양보하고 antigravity와 md/toml 확장자 분리로 공존한다. Clean/Update는 manifest 기록·체크섬 미변경 경로만 3층 심링크 봉쇄(`SafeWorkspacePath`/`safeTransactionPath`/`SafePruneFilePath`) 하에 개별 제거하고, 설정 부재 시 `config.Exists` 게이트로 fail-closed하며, 마커 재작성은 멀티-도큐먼트 스칼라·중첩 주석 검사로 사용자 값 무음 손실을 거부한다. `.omp/config.yml`은 0600 유지, PATH 상 동명 바이너리는 `omp/` 버전 접두 신원 게이트로 차단(REQ-019), orchestra provider 자동 등록 금지(REQ-018). 커버리지 87.7%, 뮤테이션 11/11 kill, 보안 감사 3라운드 Critical/High 0 + 적대적 폐쇄 검증 PASS.

- **컨텍스트 엔지니어링 진화와 안전한 worker receipt (SPEC-CONTEXT-ENGINEERING-EVOLUTION-001)** (2026-07-27): 검증된 `autopus.context_delivery.v1` 전문을 계속 authoritative full delivery로 유지하면서 body-free `autopus.context_plan.v2` shadow sidecar와 `auto workflow context-plan`을 추가했다. 새 plan은 memindex의 fresh projection에서 pinned/selected ref·hash, full/JIT token estimate, delta, reduction, omitted count, 선택 hit metric을 계산하되 raw query·본문·provider payload는 직렬화하지 않고 projection 장애를 non-gating `unavailable`로 축약한다. provider output의 명시적 terminal marker에만 exact five-field `autopus.worker_receipt.v1`을 적용하며 duplicate/trailing/oversized JSON, unsafe ref, secret·raw prompt·절대 경로 자유 텍스트를 evidence gate에서 차단한다. Claude와 Gemini의 opt-in full/split/full skill compiler를 native/mirror root에 정렬하고 stale prune의 symlink escape를 거부하며, Gemini는 source tool을 native allowlist로 투영하되 unsupported capability와 managed Claude-team permission만 제거하고 사용자 settings 문자열은 보존한다.

- **실행 scenario warn/enforce admission migration (SPEC-SCENARIO-PARSER-MIGRATION-001)** (2026-07-27): `S1`, `S15A`, `S-CANARY-1` ref를 exact round-trip하고 malformed header·unknown/duplicate/non-canonical field를 stable reason code로 진단한다. `auto test run`은 기본 `warn`에서 invalid entry를 build/shell 전에 quarantine하고 `--scenario-validation=enforce`에서는 같은 diagnostics로 실행 전에 실패한다. explicit valid `active`만 runnable이며 invalid-only 입력은 fabricated PASS 없이 `invalid` count를 반환한다. `exit_code`, stdout/stderr, relative file verification primitive는 실제 결과를 평가하고 unknown/malformed primitive와 Unix·Windows absolute artifact path는 fail closed한다. strict-default 승격은 기존 sparse inventory 정리와 별도 승인까지 Completion Debt로 남긴다.

- **네 플랫폼 컨텍스트 엔지니어링 계약 정렬 (SPEC-CONTEXT-ENGINEERING-001)** (2026-07-27): Claude Code, Codex, OpenCode, Gemini/Antigravity가 명령별 required·worker-optional·excluded 문서 집합을 같은 의미로 생성하도록 정렬했다. `go`는 검증된 supervisor 전문 전달과 bounded worker recall을 분리하고, worker handoff의 정확한 다섯 필드를 유지한다. 선택적 세부 정보는 프로젝트 상대 경로의 일반 파일만 참조하며 절대 경로·상위 순회·심볼릭 링크·비정규 파일을 거부하고, sanitize/redact와 injection evidence 보존, 선택 ref/hash 및 생략 수 기록, raw provider/tool 결과와 반복 본문 재전송 금지를 요구한다. 각 플랫폼의 scratch 생성 경로와 Antigravity mirror, 실제 pipeline 참조 도달성, 부정형 보안 fixture, doctor 공개 심볼·JSON ID, 기존 full-delivery hash 무결성, 실행 가능한 scenario wire를 회귀 테스트로 고정했다.

- **Claude/Codex provider별 Quality Mode** (2026-07-25): 기존 `quality.default`를 하위 호환 fallback으로 유지하면서 `quality.providers.claude|codex` override와 `auto quality provider <claude|claude-code|codex> <ultra|balanced|inherit> --apply`를 추가했다. Claude workflow dispatcher와 Codex root·agents·orchestra가 각 provider의 effective mode를 독립적으로 사용하며, provider별 apply는 해당 configured platform만 갱신한다. 명시적 per-run `--quality`는 저장된 두 override보다 우선하되 YAML을 바꾸지 않고, raw config comment·env placeholder·future field·file mode는 atomic update에서 보존한다. Custom preset 이름은 1–64자의 ASCII 영숫자로 시작하고 이후 영숫자·하이픈·밑줄만 허용하며, YAML scalar encoding과 저장 전 semantic validation으로 config injection을 차단한다.

- **Claude Opus 5 기본 모델 경로 및 Claude Code 2.1.219 경계** (2026-07-25): Anthropic의 고정 모델 ID `claude-opus-5`를 workflow fail-closed whitelist와 $5/$25 per MTok 가격표, Ultra `max` effort에 추가하고 Claude Ultra·Balanced 전략 역할·high-complexity 라우팅·기본 premium 설정을 Opus 5로 승격했다. Claude Code의 `opus` alias는 지원 provider에서 `2.1.219` 이상부터 Opus 5를 선택하므로 `route_team` doctor는 `2.1.219`로 fail-closed하되 model-free `route_a`는 기존 `2.1.154` 호환성을 유지하고, provider별 alias 차이를 source/generated 가이드에 명시했다. `claude-opus-4-8`은 계속 선택 가능한 모델이자 Opus 5 사이버보안 거부의 권장 fallback이므로 whitelist·가격·effort 호환 경로에 보존하고, Fable 5는 기존처럼 명시적 opt-in으로 유지한다.

- **Claude Fable 5 opt-in 및 최신 effort 전달** (2026-07-23): 기본 Opus/Sonnet 매핑은 유지하면서 `claude-fable-5`와 `fable`/`best`를 명시적 선택으로 지원하고, resolved full ID 가격($10/$50 per MTok), worker·orchestra·route-team `--effort` 전달을 연결했다. model/API effort는 `low`~`max` 다섯 값으로 유지하며 Claude Code session-only `ultracode`는 binding에서 실제 `xhigh`로 정규화한다. Fable 권한·ZDR와 Claude Code `2.1.170`/`2.1.203`/`2.1.210` 버전 경계도 source/generated 가이드에 동기화했다.

### Fixed

- **v0.50.103 게시 후 재검증 digest 형태 정정과 A22 좌표 전환** (2026-08-08): v0.50.102는 서명·공증된 15개 자산을 immutable release로 게시하는 데 성공했지만, 게시 직후 `verify-current-release.sh`가 published promotion report의 `.candidate.artifact_sha256`을 맨 hex로만 받아들여 `released OMP candidate artifact digest is malformed`로 중단했다. Canary는 언제나 `sha256:` 접두 형태를 기록하고 `validate_canary`도 그 형태를 요구하므로 이 검사는 실제 release에서 성립할 수 없었고, 이전 좌표들이 더 앞 단계에서 실패해 드러나지 않았다. 검증기는 report가 실제로 쓰는 접두 형태를 받아 접두만 제거해 lineage verifier에는 `sha256:` 접두를, `ompcontextverify`에는 맨 hex를 그대로 전달하며, current-release fixture도 같은 잘못된 형태를 담고 있었으므로 실제 release가 만드는 접두 형태로 맞춘다. 이 실패로 Homebrew Cask 단계가 skip됐고 tag가 트리거한 workflow는 그 tag 커밋의 스크립트를 사용하므로, 이미 게시된 v0.50.102 release와 tag는 그대로 보존하고 active A22 workflow·lineage·Homebrew·current-release 좌표를 v0.50.103으로 전환한다.

- **v0.50.102 release asset glob 경로 정정과 A22 좌표 전환** (2026-08-08): v0.50.101은 40-call cohort 42/42, 14/14 gate, `omp-production-evidence` CI 검증까지 통과했지만 GoReleaser가 `extra_files` glob을 `io/fs`로 해석하면서 절대 경로를 `invalid argument`로 거부해 자산을 하나도 게시하지 못했다. 같은 설정의 lineage glob은 `dist/...` 상대 경로라 정상이었으므로, 검증된 promotion report·attestation을 gitignore된 `.autopus/runtime/release-evidence/`에 staging하고 두 glob을 저장소 상대 경로로 맞춘다. Staging 단계는 복사본 digest를 pinned `OMP_CONTEXT_EVIDENCE_*_SHA256`와 재대조하고 worktree가 더러워지지 않았음을 확인해 fail-closed를 유지한다. Tag가 트리거한 workflow는 그 tag 커밋의 파일을 사용하므로 이미 공개된 v0.50.101 source·evidence tag는 이동하지 않고 release가 없는 실패 좌표로 보존하며, active A22 workflow·lineage·Homebrew·current-release 좌표를 v0.50.102로 전환한다.

- **v0.50.101 production execution smoke의 signed artifact 격리 staging, RPC lifecycle 경합, evaluator session 예산과 release authority 정정** (2026-08-08): v0.50.100 release는 signed·notarized arm64 companion을 만든 뒤 GoReleaser workspace의 상위 경로를 `nobody`가 순회할 수 없어 UID-isolated execution smoke에서 올바르게 중단됐다. arm64 execution gate는 OMP canary root의 canonical `auto` 경로에 exact signed bytes를 root-owned `0555`로 materialize하되, release-prep이 이미 같은 canonical 경로에 배치한 artifact는 identity·mode·stable digest 검증 후 그대로 재사용한다. source와 실행 artifact의 digest를 실행 전후 검증하고, gate가 만든 copy만 성공·실패 모두 privilege-pinned cleanup으로 제거하며 caller가 소유한 pre-staged artifact는 상위 canary cleanup에 남긴다. OMP v17.2.7 RPC dispatcher는 `session.prompt`를 시작한 뒤 success response를 쓰므로 `agent_start`·`turn_start`가 response보다 먼저 도착할 수 있고, 프롬프트 하나가 `agentLoopContinue` 재시도로 여러 agent 사이클을 흘리는 동안 wire-level `agent_end`는 in-flight prompt가 풀릴 때까지 보류된다. managed·canonical RPC lifecycle은 반복되는 start·turn 사이클을 하나의 primary provider run으로 수용하고 `isTerminal != false`인 terminal `agent_end`에서만 완료로 판정하며, terminal 이후 도착한 late response, 열린 turn 안의 start, 완료된 turn이 없는 terminal end, 중복·비상관 frame은 계속 fail-closed한다. Evaluator child의 `--max-time`은 OMP 세션 전체를 중단시키는데 2분 고정값이 segment workload(pair당 primary turn + optimized 재사용 call마다 compaction turn = 최대 19 turn)보다 짧아 provider 지연에 따라 cohort 중간에서 turn이 `aborted`로 끊기고 usage delta가 0으로 관측됐으므로, 예산을 segment workload에서 유도해 pair당 45초 기준 15분 세션·60분 전체로 올린다. Release authority는 제품 `standard` tier 기본값인 `anthropic/claude-sonnet-5`의 `1000000` window로 전환한다. full variant가 segment 안에서 history를 누적해 마지막 pair가 약 `296000` token 단일 요청에 도달하므로 200k hard limit 모델은 이 cohort를 실행할 수 없고, 구독 자격으로 `311828` token 요청이 통과함을 실측했다. 원본 artifact의 manifest binding을 유지하고, 이미 공개된 v0.50.100 source·evidence tag는 이동하지 않고 release가 없는 실패 좌표로 보존한다.

- **v0.50.100 remote-only evidence tag 검증과 immutable coordinate 수렴** (2026-08-04): v0.50.99 final cohort와 K2 evidence 검증은 42/42 records로 성공했지만, 격리된 publish repository가 evidence tag를 원격에 게시한 뒤 root release repository에는 그 ref가 없어서 coordinate publisher가 이미 검증된 remote tag를 `local evidence tag is not annotated`로 거부했다. Publisher는 이제 advertised remote ref가 exact tag-object SHA와 일치함을 먼저 확인하고 그 ref를 `--no-tags`로 fetch한 뒤 전달된 object SHA에서 annotated-tag·orphan commit·tree 좌표를 독립 검증한다. 회귀 fixture는 local tag와 unreachable object를 제거한 remote-only 상태에서 transaction 전체를 실행한다. 공개된 v0.50.98·v0.50.99 evidence tag는 이동·삭제하지 않고 release가 없는 실패 좌표로 보존하며, current A22 release 좌표는 v0.50.100으로 전환한다.

- **v0.50.99 evidence publication scope와 immutable coordinate 수렴** (2026-08-04): `publish_local_evidence`의 local `evidence_tree`가 Bash dynamic scope로 `load_evidence`가 복원해야 할 authoritative evidence tree를 가려, immutable `omp-context-evidence-v0.50.98`를 게시·검증한 직후 coordinate publication이 `set -u`로 중단되던 경계를 수정했다. Local orphan commit 작성에는 별도 `published_tree`를 사용해 검증된 tree coordinate를 보존한다. 이미 공개된 v0.50.98 evidence tag는 이동·삭제하지 않고 release가 생성되지 않은 실패 좌표로 남기며, workflow·preflight·promotion·lineage·Homebrew·current-release verifier와 회귀 fixture를 모두 v0.50.99로 원자적으로 전환한다.

- **v0.50.98 local release smoke의 sticky shared-root 판정 수정** (2026-08-07): 40-call final production cohort가 42/42 records를 완료한 뒤, execution smoke가 root-owned `0755` canary 아래의 candidate artifact까지 `/private/tmp`의 일반 write bit만 보고 거부하던 경계를 수정했다. Artifact와 모든 내부 ancestor의 기존 read/execute·non-write·non-target-owner 검사는 유지하고, target이 쓸 수 있는 ancestor는 trusted privilege-runner owner가 소유하며 sticky bit가 있는 shared directory일 때만 허용한다. Untrusted sticky owner, target-owned ancestor와 sticky 없는 writable parent는 계속 fail-closed한다.

- **v0.50.98 native snapcompact 모델 capability 보존** (2026-08-04): production OMP catalog가 모든 provider 모델을 `input: [text]`로 덮어써 image-capable `openai-codex/gpt-5.6-sol`까지 LLM summary fallback으로 밀어내던 경계를 수정했다. 격리 catalog는 pinned OMP 17.2.7의 exact provider/model capability를 상속하고 unknown 모델은 OMP의 text-only 기본값을 유지한다. managed active startup은 선택된 모델 identity와 `text,image` input capability를 실제 `get_state`에서 확인하므로 native snapcompact를 수행할 수 없는 모델은 첫 provider call 전에 차단된다. snapcompact가 transcript에 생성하는 PNG frame은 pinned OMP `ImageContent`의 optional `detail` 값(`auto|low|high|original`)과 `CompactionSummaryMessage.blocks/images` 계약만 허용하고 전체 객체 digest를 compaction provenance에 묶는다.

- **v0.50.98 A22 결정적 재빌드·예약 수렴·canary 진단 강화** (2026-08-06): `v0.50.97` release job에서 pinned GoReleaser v2.17.0이 재생성한 unsigned binary와 preflight signed candidate의 서명 전 byte가 달랐으므로 실패 좌표를 재사용하지 않고 active A22 좌표를 `v0.50.98`로 전환했다. canonical candidate builder는 GoReleaser가 주입하는 8자리 short commit과 UTC `YYYY-MM-DDTHH:MM:SSZ` commit timestamp를 정확히 재현하며, operator-owned draft 생성 직후 GitHub Release 목록의 eventual consistency를 bounded retry로 흡수한다. bootstrap/final 40-call production canary는 시작·완료 진행률을 기록하고 실패 시 label, transcript record 수, exit status와 구조화된 `error_code`를 보존해 장시간 무출력과 원인 불명 실패를 구분한다.

- **v0.50.97 A22 릴리스 좌표 재수렴** (2026-08-06): immutable `omp-context-evidence-v0.50.96`이 이미 v0.50.96 source에 바인딩된 뒤 publisher의 지원되지 않는 `gh variable list --limit` 옵션이 coordinate transaction을 차단했으므로, 증거 태그를 이동하거나 exact-source 실행 경계를 우회하지 않고 current A22 좌표를 `v0.50.97`로 전환했다. publisher는 공식 GitHub CLI list 계약으로 repository·protected environment snapshot을 읽고, workflow·preflight·promotion·lineage·Homebrew·current-release verifier와 회귀 fixture를 모두 새 tag/version에 원자적으로 맞춘다.

- **v0.50.96 A22 원자적 release-prep와 macOS 사전 검증** (2026-08-05): `scripts/companion-release/prepare-release.sh`가 clean exact `origin/main`의 고정 blob에서 runtime helper를 private FD로 materialize한 뒤 provisional/final 40-call production canary, canonical static policy 재생성, policy-bound candidate 재빌드, `macos-15` preflight, orphan evidence 승격·검증을 수행한다. repository와 protected environment의 8개 좌표 및 exact tag policy는 snapshot/CAS rollback으로 수렴하며, publisher는 paginated GitHub Release 전체 목록에서 tag와 GoReleaser draft name이 각각 singleton이고 같은 operator-owned ID인지 검증해 exact coordinate marker draft를 먼저 예약한다. create 응답 유실은 remote state로 reconcile하고, fresh/retained prep lock·삭제 실패·소유권 충돌은 fail-forward status와 lock retention으로 복구한다. 마지막 commit point는 signed annotated `v0.50.96` tag 생성과 prep lock 삭제의 atomic push이며, protected release job은 같은 draft ID만 채워 게시하고 exact source commit, immutable 상태, 15개 unique asset 이름과 GitHub SHA-256 digest를 재검증한 뒤에만 Homebrew 경로를 연다. release와 preflight는 동일한 root-owned OMP canary materialize/remove helper를 사용하므로 runner 실행 경로도 tag 게시 전에 실제 검증된다.

- **v0.50.96 release-prep 환경 상속·cleanup 경계** (2026-08-05): protected environment에 명시적 override가 없으면 GitHub Actions와 같은 repository variable 상속 의미를 사용하고, override가 있으면 repository 값과 exact-match하지 않을 때 차단한다. 빈 root-owned canary 목록의 cleanup은 macOS 기본 Bash 3.2에서 `set -u` 오류 없이 종료하며, `nobody`의 unsigned ID 표현 `4294967294`를 `chown` operand로 재해석하지 않고 canonical account/group name으로 소유권을 설정한다.

- **v0.50.96 live canary 결정성 복구** (2026-08-06): 20-pair release-prep cohort가 모호한 평가 문구로 모델의 tool 호출을 허용해 단일-turn lifecycle gate를 깨뜨리던 문제를 수정했다. 각 pair는 이제 tool·command 실행과 부가 텍스트를 명시적으로 금지하고 task index에 바인딩된 정확한 한 줄 출력을 요구해, AB/BA variant가 동일한 observable oracle을 결정적으로 비교한다.

- **v0.50.96 canary 검증·cleanup의 Bash 3.2 상태 보존 수정** (2026-08-06): production canary 완료 후 `validate_canary`가 하나의 `local` 명령에서 `project`를 바인딩하면서 동시에 `$project` 기반 report 경로를 확장해 `set -u`에서 중단되던 문제와, `EXIT` trap 함수 진입 후 `$?`를 읽어 그 실패 상태를 `0`으로 덮던 문제를 수정했다. positional 인자를 먼저 바인딩한 뒤 report 경로를 별도 선언에서 파생하고, trap이 원래 status를 명시적 인자로 전달한다. 누락 report가 의도한 fail-closed 오류에 도달하고 cleanup이 실패 상태와 임시 디렉터리 삭제를 함께 보존하는 회귀 테스트를 추가했다.

- **v0.50.96 macOS preflight의 reserved tag·canonical artifact 경계 수정** (2026-08-06): `workflow_dispatch` preflight가 GitHub reserved `GITHUB_REF_NAME`을 덮으려 해 candidate build가 `main`을 보고 중단되던 문제, 비정규 basename을 사용하던 문제, private runner 경로의 artifact를 `nobody` smoke에 넘기던 문제를 수정했다. builder는 전용 `COMPANION_RELEASE_TAG`만 신뢰한다. preflight는 root-owned·non-writable `/Library` 아래에 run-scoped 0755 staging root와 canonical 0555 `auto`를 materialize해 전체 ancestor traversal 조건을 만족시키고, exact path·ownership·mode를 재검증한 뒤 success/failure 모두에서 staging과 OMP canary를 제거한다.

- **v0.50.96 verified-exec OMP 기동 경계 수정** (2026-08-06): authority-free smoke가 생성하던 synthetic model catalog의 `contextWindow: 0` 때문에 OMP 17.2.7이 RPC ready 전에 설정을 거부하던 문제를 수정했다. catalog에는 managed active 기본값 `262144`를 명시하고, root-owned binary의 cold start가 기존 8초를 넘는 macOS runner에서도 바깥 30초 gate 안에서 완료되도록 내부 readiness 한도를 20초로 조정했다. 테스트 OMP fixture도 0 이하 context window를 거부해 같은 회귀를 차단한다.

- **v0.50.96 macOS execsmoke process-group 종료 순서 수정** (2026-08-06): timeout 시 `exec.Cmd.Cancel`이 격리 process group을 이미 종료한 뒤 reaped leader PID로 동일한 group에 두 번째 `SIGKILL`을 보내, 빠르게 재사용된 PGID에서 `EPERM`을 반환하며 원래 timeout 결과를 덮던 경쟁을 제거했다. deadline은 cancel 완료 직후 `errExecutionTimeout`으로 확정하고, 정상 종료·inherited-pipe 경로만 후속 group cleanup을 수행한다. subprocess 기반 smoke 테스트는 직렬화하고 UID-isolated CLI fixture 한도를 10초로 넓혀 race build의 cold start 부하에도 결정적으로 검증한다.

- **v0.50.96 evidence-only 실패·미게시 시도 보존** (2026-08-06): source `8877f03fc3b43fe1d4c19688e116ce50b0eef16e`의 두 40-call production canary, `macos-15` preflight와 signed orphan evidence 승격은 통과했지만, publisher가 `gh variable list`에 지원되지 않는 `--limit` 옵션을 전달해 release coordinate transaction 진입 전에 중단되었다. annotated `omp-context-evidence-v0.50.96` tag는 해당 source의 immutable 증거로 보존하며 삭제·이동·재사용하지 않는다. `v0.50.96` source tag와 GitHub Release는 생성되지 않았고 repository/environment 좌표와 Homebrew Formula/Cask도 변경되지 않았다.

- **v0.50.95 실패·미게시 릴리스 시도 보존** (2026-08-05): production evidence, 전체 CI·보안·`83.2%` coverage는 통과했고 protected environment의 exact tag allowlist와 environment-level source pin도 수렴했지만, `macos-15` release job이 존재하지 않는 `/usr/bin/test`를 호출해 root-owned OMP canary materialization 단계에서 중단되었다. `v0.50.95` source tag와 zero-parent annotated `omp-context-evidence-v0.50.95` tag는 immutable 실패 기록으로 보존하며 삭제·이동·재사용하지 않는다. GitHub Release는 생성되지 않았고 Homebrew Formula/Cask도 변경되지 않았다.

- **v0.50.94 실패·미게시 릴리스 시도 보존** (2026-08-04): A22 재시도는 변경하지 않은 전체 커버리지 기준 `83.0%`에 대해 `82.9%`가 두 차례 관측되어 게시 전에 중단되었다. `v0.50.94` source tag와 `omp-context-evidence-v0.50.94` tag/ref는 이 실패 시도의 immutable 기록이며 current release 좌표가 아니고 삭제·이동·재사용하지 않는다. 이 시도에서는 GitHub Release가 생성·게시되지 않았고 Homebrew Formula/Cask도 변경되지 않았다.

- **v0.50.93 실패·미게시 릴리스 시도 보존** (2026-08-04): A22 승격은 promotion attestation에 서명하고 zero-parent(orphan) `omp-context-evidence-v0.50.93` annotated tag를 성공적으로 게시했지만, 승격 산출물 이름이 `promotion-report-v1.json`인 반면 release extractor는 `omp-context-promotion-report.v1.json`을 요구했고 evidence tag object·commit 및 report·attestation SHA-256 repository variable도 처음에는 설정되어 있지 않아 release가 artifact 생성 전에 중단되었다. `v0.50.93` source tag와 orphan evidence tag는 실패 시도의 immutable 기록으로 그대로 보존하며 삭제·이동·재사용하지 않는다. 이 시도에서는 GitHub Release가 생성·게시되지 않았고 Homebrew Formula/Cask도 변경되지 않았다.

- **v0.50.92 companion A21 릴리스 준비** (2026-08-02): 릴리스 진입점을 annotated tag `v0.50.92`로만 제한하고, 아직 게시 전인 A21이 immutable `v0.50.91`을 직접 선행 릴리스로 검증하도록 준비했다. A20 release ID `360327495`, source commit `7f44e4f143b2348c02553bab2209088c966f81ae`, tree `8fdf3615e40f5e81512517619d4225ee067f8c23`, annotated tag object `60158446cbf0599317b2850609d5e0d957a965db`, checksums SHA-256 `ff546eed918bc35dc420451341da563f2d6487c3a6565f9058dbc99362943f5a`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `97a9fc7c6da9348709e3dbc48cb8587551e9980d61a33566103c844abdd3f05c`, `baff6e099c8debc97bdf61bf0ea98813e2bcdef58f5171cad67edb84bd64b548`이고 Linux amd64·arm64 archive SHA-256은 `1011d88f66658f2b9ebe2caefb536038266005f229f846de2f1e597b17e25ea6`, `2905bc851e4637c60fd198f42331a7a6bf13180ee917ca67d9f20affce436c5d`이며, 두 Darwin archive의 embedded manifest SHA-256은 `d34a841d2dbca009e7ae7af2780ed8792e2501b04f30b0711d197093ea61a24c`, `2c08f77641786a8afe9e94de8734cb7a318868d3189e336ef01b704cca0e40d0`로 검증한다. Homebrew는 A20 tap commit `6f4b8d585f028ea746c183f0666f9129e75b1937`, Cask raw SHA-256 `e53574c52330d137f686143e3058ac142c1f5fd47fe4577c292d1fbc0446e7fb`, blob `82ff9d98e40d82ff88c04e22a2ce99c5534a449a`을 선행 스냅샷으로 사용해 Cask만 non-force CAS로 갱신하고, Formula raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`와 blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 보호 환경 승인, K1 서명·공증, immutable release 검증은 실제 태그 게시 단계에서 완료한다.

- **v0.50.91 companion A20 릴리스 준비** (2026-07-27): 릴리스 진입점을 annotated tag `v0.50.91`로만 제한하고, 아직 게시 전인 A20이 immutable `v0.50.90`을 직접 선행 릴리스로 검증하도록 준비했다. A19 release ID `359989008`, source commit `5bc41dccc72f8244943fd9e862cba07a36bf09d3`, tree `d7d26e5f66ac5d01556fb64eadd07407e00b5035`, annotated tag object `d4e2a495d194da97594e3eb6504f9ad3533b0dd8`, checksums SHA-256 `3ac2b6563fd9800beed1cf682ef8d0af4a246041e31bed9eec4c62431ab269e4`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `8fe1e6b04ee107ebb3af2de1e0b3a272f42ab352f15e62ef1a2ab9e0b067c630`, `60c4fe79c83a4b58482808a6ea9937389b9fa5c27015521df76705db98fd42b0`이고 Linux amd64·arm64 archive SHA-256은 `34582ef39c7b54fb9327e295e6cbb50107e3689120cf74f75b1f21a01eecc1dc`, `11a00378365069b97804d6af40435645f26271550d1ab58e7776346ec7d4a879`이며, 두 Darwin archive의 embedded manifest SHA-256은 `c5383760f8d914870c9a5db4d00116beeda68f03be0a0967b35e2b6ec2823c55`, `41996a1a4b5c550cac02ac10f1e426a38f24555a0968fbc85807fad500f8dd9e`로 검증한다. Homebrew는 A19 tap commit `b3d42d3dc86630e2e020cadbd58e1e15c1c70572`, Cask raw SHA-256 `fb61c3d6596dc0dc7dcd9373b749204599992539fd871b7d5d56971a6e5af6ac`, blob `0cd0afda423911ece3fbd099884851e2b4b371f2`을 선행 스냅샷으로 사용해 Cask만 non-force CAS로 갱신하고, Formula raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`와 blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 보호 환경 승인, K1 서명·공증, immutable release 검증은 실제 태그 게시 단계에서 완료한다.

- **v0.50.90 companion A19 릴리스 준비** (2026-07-26): 릴리스 진입점을 annotated tag `v0.50.90`으로만 제한하고, 아직 게시 전인 A19가 immutable `v0.50.89`을 직접 선행 릴리스로 검증하도록 준비했다. A18 release ID `359747783`, source commit `76f35d990e76511d169e239547d33bfedcea7948`, tree `5e90442a2b6dec38ec0072117d24b1d5ecb1f1e1`, annotated tag object `ba18d42068693111ed78b4bc1ccc4891d0663334`, checksums SHA-256 `027f4b6a1b7412f19aafa386c18b9b551096e99a3dfdd44e2ad7b550952eab30`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `4101bc35739f6dd428bdafe9e450624430690687dc0635e4e7dc97b62dd344a6`, `d89d77a8618136643f26c3920f0c5d8aa4f87d5c48f2e5d555f3caf072fc375c`이고 Linux amd64·arm64 archive SHA-256은 `79f54ed935a204c6f5a89a93ba8945e8ffe15557080a1dc25eac437a16398782`, `aa4834873453266c853213d940cde4b672f6c00de9672718fcb8004582076b5f`이며, 두 Darwin archive의 embedded manifest SHA-256은 `71ef53e32e6e9fbfd1c03dd130412742f854bebb7958978ca8e2345e918b0a1e`, `a554b5a75cfd5c5f04ed9c06a6a2e1ba49220c2025e0149b030ed89a68757c56`로 검증한다. Homebrew는 A18 tap commit `abe9d317503d4bd813328b438ee038b3aaf8767e`, Cask raw SHA-256 `71f5e46ba0208fccc2c61ac00b61e9153e01ff3f25f8b0f93c7dda82cb7056fe`, blob `565e37d88837df90557a36d7b5f840b699731bbc`을 선행 스냅샷으로 사용해 Cask만 non-force CAS로 갱신하고, Formula raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`와 blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 보호 환경 승인, K1 서명·공증, immutable release 검증은 실제 태그 게시 단계에서 완료한다.

- **v0.50.89 companion A18 릴리스 준비** (2026-07-25): 릴리스 진입점을 annotated tag `v0.50.89`로만 제한하고, 아직 게시 전인 A18이 immutable `v0.50.88`을 직접 선행 릴리스로 검증하도록 준비했다. A17 release ID `359675749`, source commit `2b062a5e348fbecc414abe9ba5c74c7dc79fe243`, tree `1e376104c94748a546607abce6667813163d3d61`, annotated tag object `8721b6be61a058aa5987727d3bae6d87c5fb38f4`, checksums SHA-256 `a4b437c11a5aaad986a4e0b93b0db0e19c3a49a1a801ba25e8b096c462bf3c47`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `3bae06adc5c31281efd8d9fd016af0ab9158da54262e7f17fafd2ed9be6ff1b1`, `bf7a96a4ce34b58a940ab9813c2b797ec8f4a489c794b54d6b54097c5ecc4cce`이고 Linux amd64·arm64 archive SHA-256은 `e09b66b7a1683ef8764e59ca620242ee7eebbee573c0fec5232f9adb649f6909`, `31cc659ae347346204db2dae13368e6277b1e21f7e3a7c16dab160dd2b98176d`이며, 두 Darwin archive의 embedded manifest SHA-256은 `56b4b53840ee7c859077245ff6ddc95ef0ea530f581b3831aa6ee8645b9a9749`, `457b6fef8ebcda7b3977a0786f2397a30591225ac5112858aab5ba920176df8c`로 검증한다. Homebrew는 A17 tap commit `a2c3e07311b216927225f27d8e7c6f46899cd85c`, Cask raw SHA-256 `c5e8f1de84f02bfd6255a96233e7dacc3e63778deadf35c16f89661689159f8a`, blob `d694773024a3a0a6719a925b36e809fc9c28f402`을 선행 스냅샷으로 사용해 Cask만 non-force CAS로 갱신하고, Formula raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`와 blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 보호 환경 승인, K1 서명·공증, immutable release 검증은 실제 태그 게시 단계에서 완료한다.

- **v0.50.88 companion A17 릴리스 준비** (2026-07-25): 릴리스 진입점을 annotated tag `v0.50.88`로만 옮기고 immutable `v0.50.87`을 직접 선행 릴리스로 검증한다. A17은 A16 source commit `3e02c622af97f74873325ec65940c580e23c580a`, tree `f041a63af99e2ba82bd6fb573272489fbd101e86`, annotated tag object `9fad744950e268fa500812cad0194fa5da47e369`, checksums SHA-256 `7c19613a7f441264f90fb6b0c6e975c78cae3db250f2ed279fa44418a022dc7f`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `cc411eb9cc04476d280d272f0e52b7c1a40fad923439180b526a46c38be1b63e`, `b0880ef40f3089168be234a540cfaf1795e0e54168a4ead3f92275a13eb63012`이고 Linux amd64·arm64 archive SHA-256은 `8da3ec03967fa1b5911708716239bcaa9d0843069e65836f280f986b4cdd1aaa`, `9aeca632be6de54d3540e03ad99ba5dc520f3665f7f592bd12b689b844ea8bf3`이다. 두 Darwin archive의 embedded manifest SHA-256은 `93943fafac83eb3090f10f8c48489a96b80d003c5c9f00dfaa2cd59eabf7be42`, `4cc59ac1a3194df80a050e4159a6919a01e2bcc69efc575907aedf16aacc4057`로 검증한다. Homebrew는 검증된 A16 tap commit `f62ca4883c8770104291185bc30184aa5fb1af50`과 Cask raw SHA-256 `5bdfa91344516d98fe42212b83b4de284fb9a7850fc4219ea144f70870a2319e`, blob `557205adaae7c5e6b12ac1f9bc8346e00ed42a75`을 선행 스냅샷으로 사용하고 Cask만 non-force CAS로 갱신한다. Formula는 raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`, blob `4ebc6c38925002dec00759823d4dd847a499818a`로 동결한다. 보호 환경의 승인된 source 변수와 K1 서명·공증·immutable release 검증은 태그 게시 단계에서 유지한다.

- **v0.50.87 companion A16 릴리스 준비와 doctor 오탐 제거** (2026-07-23): 릴리스 진입점을 annotated tag `v0.50.87`로만 옮기고 immutable `v0.50.86`을 직접 선행 릴리스로 검증한다. A16은 A15 source commit `0fc4f60dac8ff8afe69b680c8bf723bfbced4769`, tree `3daa4aef3528338439acb34f50d3b4a19ababea5`, annotated tag object `bb24ad6a554beee871063070b219b409245c0e93`, checksums SHA-256 `237f985675f866c234a41066735a2bff3ae0b554a2fe1b1b6b57aed125bac8f7`을 고정한다. Darwin amd64·arm64 archive SHA-256은 `41e2a371c89567ff862d5f47179c838cb3aefd83abeb0ff769e58b12579676e3`, `84ea326a10c860af82663db1c87a8a15bdee492143d77a02ad86a0b3ba930f8f`이고 Linux amd64·arm64 archive SHA-256은 `cae69dd8828cb2c12ba0d312c3f4dbc034104c1b4b9cee6cddf18eebe6430cb6`, `9e943908dabf910e9f3072f838a99dec3c9d4952d9058bfbc1b71cd78e3f29eb`이다. 두 Darwin archive의 embedded manifest SHA-256은 `c2398cd51093cb19804ef2d07e1848cc77d16610a4669e78e0e1577a466df300`, `83da7620c878841c06980ad12315023dc2054b71f27cb7dfb53931a4224d0099`로 검증한다. Homebrew는 검증된 A15 tap commit `bb84d874af4c9187603f36c3ca06460c90b7caea`와 Cask raw SHA-256 `ecf3a06b09fb7c900089abc8af7efbe472131469d0b280e949306782ec7d71da`, blob `f9baefd8723dad6afb3d60999bde44d3913ecb10`을 선행 스냅샷으로 사용하고 Cask만 non-force CAS로 갱신한다. Formula는 raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`, blob `4ebc6c38925002dec00759823d4dd847a499818a`로 동결한다. Codex와 Gemini의 platform-native `agent-teams` 템플릿을 generator 소유로 잘못 분류해 발생하던 `auto doctor` stale-template 오탐도 함께 제거한다. 보호 환경의 승인된 source 변수와 K1 서명·공증·immutable release 검증은 태그 게시 단계에서 유지한다.

- **v0.50.86 companion A15 릴리스 준비** (2026-07-23): 릴리스 진입점을 annotated tag `v0.50.86`으로만 옮기고 immutable `v0.50.85`를 직접 선행 릴리스로 검증한다. A15는 A14 source commit `4b8eb62200d253b46e022670c482e2f716a992a3`, tree `fbdc83287982899c3d6bfe5fdf7b88494e76bcb0`, annotated tag object `f005dd935dbbcec8c60052adcfda6632fe8831e1`, checksums SHA-256 `5bd11e327eab31c555f89298761e2d27bca2fadebfc3b7961cafb6a140539236`을 고정한다. Darwin amd64·arm64 archive SHA-256은 각각 `66834d509309cb09b84f78bb81a97e68a8d03434c9a37f239a2ae04677dbc10b`, `7fe10bc7b03b3df44f803622e3830e5e91f3ea12b47b706cf14f716b076b012e`이며, Linux amd64·arm64 archive SHA-256은 `187620011ce035f6bdb09f3f6d5b005f878463c3ba0fd805142cbd3e4f587698`, `654e42612a3f1ee670157cd461b3dff1270f2102b085984951975c0284356172`이다. 두 Darwin archive의 embedded manifest SHA-256은 `4265d3f18c7aaab779a720216c2f1dfc9a486c01be898290d4f56be31102008e`, `918c91d4bdee0c58e74e0068314d35463e094fef214986a550579bca08b2ef38`로 검증한다. Homebrew는 검증된 A14 tap commit `d0292d235fd351b1e5f2bcbf5aef213610587e3f`을 정확한 CAS 부모로 사용하고, Cask raw SHA-256 `90843baeadc6d8ae232016aefbbded547ccdc05d69979ead9c46900e2eb4f396`과 blob `adce0d92445ca7e39c5afa50c6636d06149cf5ea`을 선행 스냅샷으로 고정한다. Formula는 raw SHA-256 `6bc6a0fbf790ee144c74d802a2031ab61f57a2ebd0611b6f15e856c8ed3e8a7c`과 blob `4ebc6c38925002dec00759823d4dd847a499818a`를 그대로 동결하며, Cask만 non-force CAS로 갱신한다. 보호 환경의 승인된 source 변수와 K1 서명·공증·immutable release 검증은 태그 게시 단계에서 유지한다.

- **v0.50.85 companion A14 릴리스 준비** (2026-07-22): 릴리스 진입점을 annotated tag `v0.50.85`로만 옮기고 immutable `v0.50.84`를 직접 선행 릴리스로 검증한다. A14는 A13 source commit `2b7aa046bdb7861113dfa57b30489c11715582e9`, tree `95d1b00bcc1cb1bfcca3dd58e1e5e1b94575c367`, annotated tag object `de34e9c1a2a06b27f57235c81a59d1da180eab6d`, checksums SHA-256 `8f00d3b42d71c9e71346bf62cd72f8e1428600cb0795f703d90de64b3b9ba14e`, Darwin amd64·arm64 archive SHA-256 `fa60e03ecd39a5fa203be3cca3e8a7010e3af7854195f0e866ef80e7a0e82f0f`·`f4ed0ef8d6f0274389ada5cebdeb87a2899bf34b7a11bd99318b5914775d84f1`, embedded manifest SHA-256 `ba6f3e92d4a1c0a1a52b7b17e484961cb8640944eae24856652ebe6192210931`·`22660fc029bbcb9ffe312964d9f674ba2587440dba48790e28fb4f35b19dcc69`를 직접 고정한다. Homebrew는 검증된 A13 tap commit `d8dc4c78f42a7c5e30176334b607b036be3bd677`과 Cask blob `524ade82d6466da8ad6d5c173e0b4a214fdbc21f`에서 A14 Cask로만 CAS 갱신하며, Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 최종 A14 source pin, 보호 환경 승인, K1 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **실행 심사 고착 감지와 배포 경계 강화** (2026-07-22): 설치 직후와 자가 업데이트 교체 전에 `auto version --short`를 제한 시간 안에 실행하고, 요청한 버전과 출력이 정확히 일치할 때만 다음 단계로 진행한다. macOS 릴리스는 Developer ID 서명·공증을 검증한 최종 바이너리를 arm64와 amd64별로 직접 실행한 뒤 manifest를 생성하며, 설치기와 CI는 timeout 시 남은 프로세스 트리를 정리하고 복구 안내를 제공한다. POSIX K1 fingerprint 문법은 호출자의 `locale`에 의존하지 않고 명시적인 ASCII 소문자 16진수 집합으로 검사하며, cmux 오류 테스트가 실제 사용자 pane을 여는 격리 누락도 함께 막았다. ([PR #101](https://github.com/Insajin/autopus-adk/pull/101), [#100](https://github.com/Insajin/autopus-adk/issues/100))

- **v0.50.84 companion A13 릴리스 준비** (2026-07-22): 릴리스 진입점을 annotated tag `v0.50.84`로만 옮기고 immutable `v0.50.83`을 직접 선행 릴리스로 검증한다. A13은 A12 source commit `e6367b5375cd4cdf09cb1515877bc57323521364`, tree `6c9a22e85d5a8c5f23c0d9e1bb41de270cab85a4`, annotated tag object `080507fceb3b4bf31f0e0887e49013fd65645ac2`, checksums SHA-256 `7d871b077766f3a7dd6859427fa9b1333422312764820243d3bf7af5e935dee0`, Darwin archive와 embedded manifest digest를 직접 고정한다. Homebrew는 검증된 A12 tap commit `192cacd10d0c85d5cc0533356400e697152a551c`과 Cask blob `2ba9ab9caa381c68a276588a7d6ad77de46f1dd5`에서 A13 Cask로만 CAS 갱신하며, Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 최종 A13 source pin, 보호 환경 승인, K1 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **QAMESH Go 캐시 수명 격리와 정규화 취약점 해소** (2026-07-22): 각 QAMESH 명령에 전용 Go 빌드 캐시를 할당하고 명령이 끝나면 해당 캐시만 정리한다. 프로젝트별 모듈 캐시는 계속 공유하므로 재사용성은 유지하면서 동시 실행 간 캐시 오염과 누적을 막는다. 호출 가능한 정규화 경로에서 무한 루프를 일으킬 수 있는 GO-2026-5970을 해소하도록 `golang.org/x/text`도 수정 버전으로 올렸다.

- **멀티프로바이더 pane 인계와 세션 경계 강화** (2026-07-22): yield session 저장이 성공한 뒤에만 생성한 pane의 소유권을 이전하고, 저장에 실패하면 아직 소유 중인 pane을 정리한다. session ID의 경로 순회를 허용하지 않으며 symlink와 기존 session 덮어쓰기를 차단한다. provider의 원문 이름이나 대소문자를 정규화한 이름이 충돌하면 실행 전에 거부한다. debate 응답은 설정된 provider 순서로 결정화하되, 공용 fastest collector에는 실제 도착 순서를 그대로 보존한다.

- **v0.50.83 companion A12 릴리스 준비** (2026-07-21): 릴리스 진입점을 새 annotated tag `v0.50.83`으로만 옮기고 immutable `v0.50.82`를 직접 선행 릴리스로 검증한다. A12는 A11 source commit `a8558ccc36e04125de6b8d84c7ffc9e8ddb5a2c9`, tree `9545ed7437e6dfd7573952586a31964061e30e2d`, annotated tag object `c636f42a6e8dc65ef6500eb95dac4ef7d1faff9a`, checksums SHA-256 `a7973f9fa27d1e0ca1d1943adcfe5be0fa6807ba0517ff9066b2659fa6f4f01c`, Darwin archive와 embedded manifest digest를 직접 고정한다. Homebrew는 live A11 tap commit `624e317d0433fe0efc91efb5dc5e8708ed50a22d`과 Cask blob `7f760f85434457fa4cdc7da3718099e43980ce06`에서 검증된 A12 Cask로만 CAS 갱신하며, Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. Homebrew 토큰 발급 전 K1과 Sigstore/Rekor를 암호학적으로 검증하고, 취약한 Cosign 2.2.4 기본값 대신 installer v4.1.2와 Cosign v3.1.2를 exact pin으로 사용한다. 최종 A12 source pin, 보호 환경 승인, K1 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **v0.50.82 companion A11 릴리스 준비** (2026-07-21): 릴리스 진입점을 새 annotated tag `v0.50.82`로만 옮기고 immutable `v0.50.81`을 직접 선행 릴리스로 검증한다. A11은 A10 source commit `54536edc09c37a634532c2c9b51e62869d393db4`, tree `e9a30f4530e06c9b62933e7bf97e0056faed259c`, annotated tag object `8b37fccb57255fc24003dc3af2700334f4a8d3c4`, checksums SHA-256 `2e97c1f3c8d0cba0f93dd83c724c71eaa4966c79d4812a6a9cf034144c7b178d`, Darwin archive와 embedded manifest digest를 직접 고정한다. Homebrew는 live A10 tap commit `ab9a0e489ee34f8a075019c4acebb2a8ae61c290`과 Cask blob `c6edb108d821d88914e12d2c1bf943540c63351e`에서 검증된 A11 Cask로만 CAS 갱신하며, Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 최종 A11 source pin, 보호 환경 승인, K1 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **인증으로 보호된 metrics endpoint의 canary 판정 수정** (2026-07-21): `auto canary`가 `/metrics`의 HTTP 401 응답을 서비스 장애로 오판하던 문제를 해결했다. `/metrics`의 401은 보호된 endpoint에 도달한 정상 결과로 처리하되, `/health`의 401과 그 밖의 오류 응답은 계속 실패로 판정한다. 또한 각 endpoint의 상태와 HTTP 결과를 독립적으로 기록해 한 endpoint의 실패가 뒤따르는 정상 결과까지 오염시키지 않도록 했다.

- **Codex update preview와 적용 파일 집합 수렴** (2026-07-21): mixed Codex·OpenCode 하네스에서 실제 update가 유지하는 workflow compatibility skill 10개를 다음 preview가 반복해서 prune 대상으로 표시하던 불일치를 해결했다. Codex `Generate`와 `Update`가 동일한 skill mapping을 사용하므로 `auto update --plan`의 desired file set이 실제 transaction과 일치하며, 적용 직후 preview도 해당 파일을 모두 retain한다.

- **v0.50.81 companion A10 릴리스 준비** (2026-07-21): 릴리스 진입점을 새 annotated tag `v0.50.81`로만 옮기고 immutable `v0.50.80`을 직접 선행 릴리스로 검증한다. A10은 A9 source commit `c9c4f49d48022eb0c8d72ee7b520136a4f21f176`, tree `3a71fa56bd917f447a6b1705772b6ab99bbcfbc8`, annotated tag object `b7d05fa76eed41b1dfb4eddbd9873525e0aac15f`, checksums SHA-256 `9ed1f99d22a761abb7953c70aab3c7de5ab0b7ec3524cf3798fcd3815c53bde7`, Darwin archive와 embedded manifest digest를 직접 고정한다. Homebrew는 live A9 Cask blob `3f3a38e9a2ae556acc0f7d0974895d6189f266dd`에서 검증된 A10 Cask로만 CAS 갱신하고 Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 최종 A10 source pin, 보호 환경 승인, 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **cmux 멀티프로바이더 pane 입력 트랜잭션 직렬화** (2026-07-20): 여러 provider pane을 동시에 열 때 `SendLongText`와 `Enter`가 cmux의 비동기 입력 큐에서 서로 끼어들어 명령이나 prompt가 손상되던 경합을 process-global cmux transaction gate로 봉인했다. tmux와 plain backend의 병렬성은 유지하고, 대기 중 context 취소·전송/지연/Enter 실패 뒤 gate 해제·Enter 재시도를 명시적으로 처리한다. 구조화 session과 debate, retry, recovery, completion auto-approval, Round 2 환경 전환까지 같은 경계를 적용했으며, `AUTOPUS_ROUND` export가 Enter 없이 다음 입력과 이어지던 복구 결함도 함께 수정했다.

- **v0.50.80 companion A9 릴리스 준비** (2026-07-20): 릴리스 진입점을 새 annotated tag `v0.50.80`으로만 옮기고 immutable `v0.50.79`를 직접 선행 릴리스로 검증한다. A9은 A8 source commit `dd0c2759ed5435d4634011e349caad62ea3df414`, tree `4325913ba332c583dd573ccf9248b38497d76926`, annotated tag object `8c6dcef91407e3321704014559cfd929d14768d0`, checksums SHA-256 `1d0bdbfe50f85c381fde11c334c97a1b783dcfa4e12e0c4023152f38119a0bcd`, Darwin archive와 embedded manifest digest를 직접 고정한다. Homebrew는 live A8 Cask blob `979e62e34124b9f3c68bb2b8e1d0163047ea3ee3`에서 검증된 A9 Cask로만 CAS 갱신하고 Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 동결한다. 최종 A9 source pin, 보호 환경 승인, 서명·공증, immutable GitHub Release와 Homebrew 반영은 태그 게시 단계에서 완결한다.

- **멀티프로바이더 사전 검사 대기 문제 해결** (2026-07-20): `auto update`와 `auto init`이 설치된 프로바이더를 찾을 때 더 이상 `--version`을 실행하지 않는다. 버전 정보가 필요한 Claude Code, Codex, OpenCode, Antigravity 검사에는 제한 시간을 적용하고, 실패하면 기존처럼 기능을 축소해 계속 진행한다. POSIX에서는 별도 프로세스 그룹을 정리하고 Windows에서는 Job Object로 자식 프로세스 트리를 종료해, 래퍼가 표준 출력·오류 파이프를 상속한 손자 프로세스를 남겨도 업데이트나 pane 실행 준비가 멈추지 않는다.

- **v0.50.79 companion A8 핫픽스 릴리스 게시** (2026-07-20): source commit `dd0c2759ed5435d4634011e349caad62ea3df414`와 tree `4325913ba332c583dd573ccf9248b38497d76926`을 가리키는 annotated tag object `8c6dcef91407e3321704014559cfd929d14768d0`에서 변경 불가능한 최종 릴리스를 게시했다. `checksums.txt` SHA-256은 `1d0bdbfe50f85c381fde11c334c97a1b783dcfa4e12e0c4023152f38119a0bcd`이며, Darwin amd64·arm64 archive SHA-256은 각각 `19e317cdabc9dde976ca772d9ddbbf693b444dd44eefa70c8d0313a32de89a9b`, `41e29ae1c3c48dd6e3e5f4dfe8076472704d00a7d479b5cc8a90f53c0af6ef31`이다. 두 archive의 embedded manifest SHA-256은 `c5ac37874bac5de87152e781bd82a17c7705894f24be81657ccc907f15ba1f65`, `ebcf563c11f0836be2b2bd4423ea315283eeec12cfa200d479e1a56f5909f5f1`이다. Release 실행 `29743139223`은 11개 자산의 K1 publisher envelope, cosign OIDC bundle, Developer ID 서명·공증을 통과했고, Homebrew commit `2838951580d16348e12be39c09553cf6765504cb`은 Cask blob만 `979e62e34124b9f3c68bb2b8e1d0163047ea3ee3`으로 갱신하며 Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`를 유지했다.

- **v0.50.78 companion A7 릴리스 게시** (2026-07-20): source commit `51de6030a69a8e36fcf7e5790ef157eff6fedf00`와 tree `3cd00b17bd8bd6aa8def213de1c5765c3611765d`를 가리키는 annotated tag object `417a318fb6a11a720e2c4102e92e39ea9ed676e9`에서 변경 불가능한 최종 릴리스를 게시했다. `checksums.txt` SHA-256은 `322d2ef21dff55f02ca36944aba88ee5da92fdae6bcd16a89319f1697efb9733`, Darwin amd64·arm64 archive SHA-256은 `43018046ab37027b7fba3888d288961cb5abc136e478deaa9f878586bcce6629`, `e72653fd3094537caa60398e2017d409796d7ceef88a7662ca93b6299e9d00ec`입니다. 두 archive에서 독립 산출한 embedded manifest SHA-256은 `3f7c879c93dea0d119805987bef434b65c1a53684e80f78b5d9a0c9c2cd011d5`, `87ef2a30d6ee8c9abe9e679d597d0a4fbe9bb5cdee1266572476ad6a66aef975`입니다. Homebrew commit `700e0e544c3c774eb07a61dcaa68465c73a21cd3`은 Cask blob만 `a46b37d61bfd62a31fd5f4c6731d4f83fa1c868a`로 갱신했고 Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 유지했다.

- **멀티프로바이더 pane 실행 안정화** (2026-07-20): Codex와 Claude Code용 생성 명령이 사용하는 `--format`·`--no-detach` 옵션을 실제 CLI와 맞추고, 두 프로바이더의 Stop hook 결과를 모두 탐색하도록 응답 수집 경로를 정리한다. pane 라우팅은 설치 여부가 아니라 현재 활성화된 mux만 선택하며, cmux health 응답은 workspace 전체 출력에서 요청한 surface와 pane을 정확히 찾아 판정한다. 같은 surface의 split 요청을 직렬화하고, 일부 split만 성공한 경우 원인과 생성된 pane 증거를 보존한다. 복구 경로는 손상되거나 사라진 pane을 먼저 교체한 뒤 제한된 fallback을 적용하며, 선택한 backend와 전환 사유를 진단 정보에 남긴다.

- **v0.50.77 companion A6 릴리스 재수렴** (2026-07-19): 미게시 `v0.50.75`·`v0.50.76` 태그는 감사 이력으로 보존하고 릴리스 좌표를 `v0.50.77`로 옮겼다. `connect.NewClient`는 더 이상 전역 `http.DefaultTransport`를 공유하지 않고 기본 transport의 clone을 소유하므로, Go 1.26에서 병렬 `httptest.Server.Close()`가 다른 클라이언트의 진행 중 요청을 깨뜨리지 않는다. A6의 직접 선행 릴리스는 마지막으로 게시된 immutable `v0.50.74`이며, 기존 A5 계보 pin과 prior Cask blob `ceed648bfece4555e8310b6e894fedc847520960`을 그대로 검증한다. source commit `902f1acfa91f1d0a2ac9471d5cd79117031a2599`와 tree `a5a2f72495b0f25f4dedb80952d2a881377c5b64`에 고정한 Release 실행 `29682893087`은 annotated tag object `41feed7decafac33d8f7f43e06804e3c9bf37ef3`에서 변경 불가능한 최종 릴리스를 게시했다. 11개 자산의 GitHub 서버 digest와 checksum, K1 publisher envelope, cosign OIDC bundle, Darwin Developer ID `GP2PFA2PUV` 서명·공증, A0→A6 receipt/manifest 계보를 독립 검증했다. 검증된 Homebrew commit `a6adcd0ff7e0eff72f30dab9e9f7f0f73b8c9328`은 Cask blob만 `39b9b77eb51149ff87df7ad4f8fb3c5300b1302c`로 갱신했고, Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 그대로 유지했다.

- **v0.50.76 companion A6 릴리스 시도 실패(미게시)** (2026-07-19): annotated tag object `88b8b47dac32686ed7d343e815f6d5d36a42ff34`는 source commit `c4556c8b294c616b745d67c9fe418963deaed07f`에 고정해 보존한다. Release 실행 `29681010220`은 lint·보안·플랫폼 런타임을 통과했지만, 전체 race/integration coverage에서 `pkg/connect`의 전역 HTTP transport 공유가 `TestListWorkspaces_Unauthorized`를 깨뜨렸다. release job은 skipped됐고 GitHub Release 자산과 Homebrew 변경은 생성되지 않았으며, 같은 태그를 이동하거나 재사용하지 않고 `v0.50.77`로 재수렴한다.

- **v0.50.75 companion A6 릴리스 시도 실패(미게시)** (2026-07-19): annotated tag는 source commit `70b9feff75fa75da330fa4bc93b59507924c8447`에 고정해 보존한다. Release 실행 `29680368022`의 CI lint가 Codex 훅 정적 분석 부채 3건을 탐지해 release job이 실행되지 않았으며, GitHub Release 자산과 Homebrew 변경은 생성되지 않았다. 같은 태그를 이동하거나 재사용하지 않고 `v0.50.76`으로 재수렴한다.

- **Codex 구조화 리뷰 pane-first 부채 해소** (2026-07-19): `codex exec` provider만 사전에 subprocess로 바꾸던 예외를 제거해, pane-capable 터미널에서는 Codex와 Claude Code 어느 호스트에서도 선택된 primary pane backend를 최초 요청과 JSON 재요청에 그대로 사용한다. Codex adapter는 공식 `event → matcher group → hooks[]` 스키마로 hook을 생성하고, git root 기준 명령과 실행 가능한 Stop/SessionStart 자산을 직접 설치해 codex-only 하네스도 완결되게 했다. 기존 사용자 hook의 `description`, Windows command, `async`, 미래 필드와 혼합 matcher group의 사용자 handler를 보존하며, 잘못된 기존 JSON은 덮어쓰지 않고 중단한다. pane 수집은 marked response file 다음으로 round-scoped hook result를 사용하고 done을 먼저 기다리되, 아직 신뢰되지 않은 project hook은 완성된 response marker의 짧은 grace fallback으로 전체 제한 시간 대기를 피한다. 같은 provider/round 재요청 전에는 충돌 불가능한 session ID와 안전한 provider 이름을 사용해 해당 attempt의 done/result/ready/input/abort만 지우고 sibling provider와 다른 round를 보존한다. hook 설치와 result/done/ready 기록은 symlink를 거부하는 confined temporary-file + atomic replace로 바꿨으며, Stop hook은 빈·손상 payload에서도 result와 done을 순서대로 남기고 크기가 제한된 일반 `transcript_path`에서 마지막 assistant output을 best-effort로 회수한다.

- **v0.50.74 companion A5 릴리스 계보와 설치 권한 하드닝** (2026-07-18): 릴리스 워크플로를 정확한 `v0.50.74` 태그와 보호 환경에만 열고, A5가 변경 불가능한 `v0.50.73`의 commit, annotated tag object, checksums, Darwin archive와 manifest pin을 직접 검증하도록 확장했다. A0부터 이어진 공개키 receipt/signature/record 바이트는 그대로 유지하며, POSIX 설치기는 `umask 077`과 sudo 경로에서도 설치 디렉터리와 바이너리의 최종 권한을 `0755`로 보장한다. 정확한 source commit `b27252cb1148192a8ae1a95195c50e5f221453a4`와 tree `6c3790ee668b2d1c9f2f44a272144dd1106507d9`에 고정한 Release 실행 `29640813340`은 annotated tag object `c79f133f0108bf3f07cee0162c1abeecf9d379d1`에서 변경 불가능한 최종 릴리스를 게시했다. 11개 자산의 GitHub 서버 digest와 checksum, K1 publisher envelope, cosign OIDC bundle, Darwin Developer ID `GP2PFA2PUV` 서명·공증, A0→A5 receipt/manifest 계보를 독립 검증했다. Homebrew commit `9e3b9b4076b47b85218b14632c79a3d796e6769c`는 Cask blob만 `ceed648bfece4555e8310b6e894fedc847520960`으로 갱신했고, `v0.50.71` Formula blob `4ebc6c38925002dec00759823d4dd847a499818a`는 그대로 유지했다.

- **v0.50.73 companion A4 릴리스 계보 준비** (2026-07-17): 릴리스 워크플로를 정확한 `v0.50.73` 태그와 보호 환경에만 열고, A4가 immutable `v0.50.72`의 commit, annotated tag object, checksums, Darwin archive와 manifest pin을 직접 검증하도록 확장했다. A0부터 이어진 공개키 receipt/signature/record 바이트는 그대로 재게시하며, Homebrew는 고정된 `v0.50.72` Cask blob에서 canonical `v0.50.73` Cask로만 CAS 갱신하고 `v0.50.71` Formula는 호출하거나 변경하지 않는다. 이 항목은 릴리스 준비 코드이며 태그 생성, 환경 source pin 갱신, 실제 서명·공증·게시 완료를 뜻하지 않는다.

- **Codex SPEC 리뷰 응답 수집 안정화** (2026-07-17): 당시 pane 응답 수집 공백을 막기 위해 `codex exec` 프로바이더를 실행 전 subprocess 수집 경로로 선택하는 임시 호환 경계를 추가했다. 명시적 `--timeout`은 provider 실행 예산에도 동일하게 적용되고, timeout 상태는 원문 stdout·stderr·경로·비밀값 없이 source, budget, elapsed, collection mode, partial-output 여부만 구조화해 기록한다. 이 provider-level subprocess 예외는 2026-07-19의 pane hook-result 수집과 attempt 격리 변경으로 제거됐다.

- **Self-update 교체 트랜잭션 하드닝** (2026-07-17): 새 바이너리를 대상 파일시스템의 전용 stage에 준비하고 파일·디렉터리를 동기화한 뒤에만 교체하도록 변경했다. Darwin/Linux는 원자 교환 후 inode를 다시 확인하며, 동시 변경이나 동기화 실패 시 원자적으로 되돌리고 되돌리기마저 실패하면 복구 stage를 보존한다. 교환을 지원하지 않는 커널·파일시스템에서는 기존 바이너리를 유지한 채 안전하게 중단한다. Windows는 실행 중인 바이너리를 `target.old`에 보존하고 no-replace·write-through 이동으로 설치한다. 성공한 설치의 복구본에는 완료 marker를 남겨 다음 실행에서만 정리하고, marker가 없거나 유효하지 않은 복구본은 자동 삭제하지 않는다. Windows 런타임 CI와 모든 OS에서 실행되는 상태 머신 회귀 테스트를 추가했다. 임시 디렉터리 생성 실패, symlink·hardlink alias, target 변경, 부분 복사, chmod·xattr·sync 실패도 교체 전에 차단한다.

- **v0.50.72 macOS self-update 서명 보존** (2026-07-17): v0.50.72에 포함된 새 updater는 SHA-256 검증을 마친 macOS 릴리스 바이너리를 설치한 뒤 ad hoc 서명으로 다시 쓰던 동작을 제거했다. 이 updater가 수행하는 교체는 다운로드한 Mach-O 바이트와 Developer ID 서명, Team ID를 그대로 보존하며, Darwin 전용 회귀 테스트가 바이트 해시와 코드 서명 식별자의 일치를 검증한다. A3 릴리스 게이트는 immutable `v0.50.71`의 commit, annotated tag object, checksums, Darwin archive와 manifest를 고정 검증하고 A0 공개키 record의 연속성을 유지한다. Homebrew는 `v0.50.71` Formula 마이그레이션 브리지를 동결하고 canonical Cask만 `v0.50.72`로 갱신한다.

- **v0.50.72 macOS 기존 self-update의 릴리스 후 이행 안내** (2026-07-17): immutable v0.50.72 릴리스와 새 replacer는 변경하지 않았다. 격리 환경의 smoke test에서 v0.50.71 이하의 macOS 기존 updater가 수행하는 첫 `auto update --self`는 설치한 v0.50.72를 ad hoc 서명으로 다시 쓸 수 있음을 확인했다. 이 경로에서는 `auto update --self`, `auto update --self --force`, `auto update`를 순서대로 한 번 실행해야 한다. 두 번째 명령은 이미 설치된 v0.50.72의 수정된 updater가 릴리스와 정확히 같은 바이트를 다시 설치하여 Developer ID 서명과 `TeamIdentifier=GP2PFA2PUV`를 복원한다. v0.50.72 이상에서 시작하는 이후 self-update는 바이너리 단계에서 `auto update --self` 한 번만 필요하며 릴리스 바이트와 서명을 보존한다. Cask 신규 설치와 기존 Formula에서 Cask로의 이행은 서명된 릴리스 아티팩트를 직접 설치하므로 이 1회 이행 절차의 대상이 아니다.

### Added

- **멀티프로바이더 오케스트레이션 실행 계약 수렴 (SPEC-ORCH-024)** (2026-07-20): pipeline과 orchestra가 실제 provider dispatch, exact typed gate, requested/effective strategy, fallback·judge·quorum·dissent를 하나의 `orchestration_run_receipt.v1` 증거 계약으로 판정하도록 fail-closed 경계를 추가했다. Pipeline은 검증된 frozen SPEC 문서와 정제된 이전 phase 결과만 prompt에 전달하고, checkpoint identity/dependency closure·원자 저장·dashboard parity를 강제한다. Orchestra는 모든 participant/retry/fallback/judge attempt의 role·backend·artifact를 보존하고 post-dispatch partial failure, provider recovery, unresolved Critical veto, typed judge 및 idea 경로의 model-family separation을 감사 가능하게 기록한다. Codex와 Claude Code 생성 workflow는 동일한 `orchestration-contract.v1` 의미를 각 native worker 도구에 바인딩하고, current typed receipt에서 degraded promotion·review·idea·teardown을 판정하며 explicit provider forwarding과 five-field worker handoff를 유지한다. Gemini/OpenCode에는 지원하지 않는 Claude team primitive와 dangling team reference를 생성하지 않으며, concrete generated argv/receipt-consumption oracle로 semantic-only 패리티의 허점을 막았다.

- **릴리스 아티팩트 게시자 서명 완성 (SPEC-ADK-RELEASE-SIGNING-001)** (2026-07-18): v0.50.73부터 ECDSA P-256 다중 서명 envelope `checksums.txt.signatures`를 실제 게시하고, Go self-updater와 POSIX·Windows 설치기 세 소비자가 `checksums.txt`를 신뢰하기 전에 게시자 서명을 fail-closed로 검증하도록 완성했다. V1 envelope는 4 KiB·16레코드 상한, exact LF/header, full lowercase SPKI SHA-256 fingerprint, canonical base64/DER, duplicate 거부와 full-parse-before-crypto를 적용한다. known active K1/K2 중 하나도 통과하지 않거나 서명 asset·검증 도구가 없으면 checksum-only로 돌아가지 않으며, 설치기는 v0.50.73 미만 unsigned 릴리스를 거부한다. POSIX 검증기는 설치기에 SHA256으로 고정하고 OpenSSL을 사용하며, Windows PowerShell 5.1/7 경로는 CNG로 동일 계약을 검증한다. 보호 환경 K1 secret의 exact key pair와 source pin을 확인한 릴리스 run `29588526312`가 v0.50.73 assets를 게시했고, live `checksums.txt`·cosign bundle·publisher envelope와 K1 서명을 독립 검증했다. Stage 2 CI run `29618589360`은 정적 계약·전체 테스트/coverage·lint·Windows 5.1/7·macOS installer oracle을, Security Scan `29618589373`은 secret/dependency scan을 통과했으며 독립 리뷰 finding은 0건이다. offline-next K2는 public pin만 선배포하고 signing input에는 넣지 않았다. 별도 off-device 독립 매체 보관은 확인되지 않은 운영 잔여로 명시한다. 또한 신뢰된 설치기·업데이터 바이트가 유지될 때의 release-asset-only 공격만 방어하며, 저장소 `main`이나 raw-main 전달 경로 침해까지 방어한다고 주장하지 않는다.

- **멀티 리포 sync verify fail-closed 계획기 (SPEC-ADK-SYNC-VERIFY-001)** (2026-07-17): `auto sync verify [--spec SPEC-ID] [--strict]`가 optional Git lock 없이 NUL-delimited dirty 상태와 tracked-but-ignored 파일을 수집하고, canonical root workspace 정책에 따라 모든 경로를 Phase A/B 후보·blocked generated/runtime·미분류로 완전 분할한다. 출력 계획은 4개 셸에서 안전한 상대 경로만 `git -C <repo> add -- <paths>`로 제시한다. `--spec`은 워크스페이스 전체에서 일반 디렉터리이며 심볼릭 링크가 아닌 SPEC 호스트가 정확히 하나인지 확인한다. SPEC 문서 읽기 오류, 중복 호스트, 심볼릭 링크 이탈은 fail-closed로 거부하고 전체 리포에서 해당 SPEC이 소유한 파일만 계획에 남긴다. Git 오류의 stderr와 절대 경로는 진단에 노출하지 않으며, 회귀 테스트는 rename·특수 파일명·경로 구간 경계·generated/unclassified 혼입·index bytes/hash/mtime 불변성을 검증한다.

- **v0.50.71 RC 릴리스 계보 및 업데이트 경로 완성** (2026-07-16): 최신 `main`의 GPT Ultra 구현과 `v0.50.70`의 companion 릴리스 계보를 실제 merge ancestry로 통합했다. 릴리스 워크플로는 정확한 `v0.50.71`만 허용하고, A2가 immutable A1의 commit·annotated tag object·checksums·Darwin archive·manifest pin과 A0부터 이어진 공개키 receipt/signature/record를 모두 검증한 뒤 같은 key record를 재게시하도록 fail-closed로 확장했다. Homebrew Cask를 canonical 배포 경로로 유지하면서 기존 Formula 사용자는 한 번의 호환 릴리스로 갱신한 뒤 Cask로 옮기도록 CAS 기반 bridge와 설치 안내를 추가했으며, 바이너리 갱신 뒤 `auto update`를 실행해야 프로젝트의 생성 파일이 반영된다는 경계도 문서화했다. 이 항목은 RC 코드 준비 상태를 기록하며 태그 생성·실제 릴리스·정책 promotion·Ultra compact 활성화·Desktop B0/R1 완료를 뜻하지 않는다.

- **GPT/Codex 검증형 필수-context 전달** (2026-07-15): `auto workflow context`가 core/SPEC와 존재하는 architecture 문서를 전체 로드하고 secret redaction 및 injection neutralization을 적용해, 변환 전 raw source hash와 실제 delivered prompt hash를 complete body-free manifest에 함께 기록한다. `auto workflow binding`은 rollout receipt와 root/command/SPEC/hash 및 supervisor 추가 필수-ref 집합을 정확히 대조해 omission/replay를 거부하고 실패 시 canonical `full_ultra`를 유지한다. retained worker는 최종 worktree 배정 뒤 snapshot을 한 번 만들어 GPT/Codex direct 호출과 모든 pipeline phase에서 동일하게 재사용하고, planner 이후 phase에는 원 태스크를 한 번씩 보존한다. `context_ack`는 진단 신호이고 enforcement는 expected refs와 hash 검증이다. configured reviewer가 모두 codex/openai/gpt alias일 때만 `auto spec review`가 각 리비전에서 반복 가능한 `--required-document`와 `--conditional-profile`을 포함한 supervisor-held 옵션으로 `BuildContextDelivery`를 실행하고 같은 옵션으로 엄격하게 검증한다. 검증된 core, 존재하는 architecture, 추가 문서 전문과 spec/plan/research/acceptance 전문은 중복 없이 provider prompt에 들어가며, 누락·변조·ref 집합 불일치·stale·wrong-SPEC·128K 초과는 orchestra/provider 호출 전에 차단된다. mixed/Claude/Gemini review와 non-GPT runtime은 기존 동작을 유지한다. 토큰 budget은 optional recall에만 적용하며, 이 변경은 release·promotion·generated workspace 반영을 뜻하지 않는다.

- **Desktop 장치 설정 릴리스 handoff (SPEC-DESKTOP-DEVICE-SETUP-001)** (2026-07-14): 결정론적 companion manifest producer, detached Ed25519 서명, Darwin 릴리스 배선, 검증·롤백 계약은 코드로 구현됐으며 관련 집중 테스트가 통과했다. 다만 `T11`과 `AC-019`는 충족되지 않았으며 릴리스도 완료되지 않았다. Production Desktop 릴리스 정책의 `pinnedPublicKeys`와 `priorReleaseKeyIds`는 비어 있고, 실제 이전 릴리스 키 ID와의 중첩이 필요하다. 실제 key ID와 public key는 릴리스 custodian이 제공해야 하며 fixture 값을 사용할 수 없다. 서명·공증된 현재 ADK 아티팩트와 실제 릴리스 증거는 외부 blocker로 남아 있다.

- **Codex Ultra 역할별 worker effort 적용** (2026-07-11): Codex Ultra의 quality-managed supervisor와 orchestra는 Sol+`ultra`를 유지하고, 전략·보안 역할인 `planner`·`architect`·`security-auditor`만 Sol+`max`, 그 밖의 모든 관리형 에이전트와 unknown role은 Sol+`xhigh`를 사용하도록 중앙 profile resolver를 조정했다. `auto quality ultra --apply`와 fresh init이 같은 3개/나머지 역할 분리를 생성하며, 어떤 managed worker도 자동 task delegation이 있는 `ultra` effort를 받지 않는다.

- **Codex 사용자 기본 모델 상속 및 품질 모드 즉시 적용** (2026-07-11): 새 프로젝트는 `quality.supervisor_model_policy: inherit`를 사용해 `.codex/config.toml`에 주 세션 model/effort를 쓰지 않고 사용자의 Codex 기본값을 상속한다. 정책 필드가 없는 기존 프로젝트의 markerless root 설정은 보존 우선으로 이행하며, `auto quality supervisor inherit|quality --apply`로 소유권을 명시할 수 있다. Codex 설정 업데이트는 사용자 소유 키 목록을 기록해 해당 assignment만 반복 업데이트 후에도 보존하고, 비모델 checksum drift가 생성 model/effort를 고정하지 않도록 한다. `auto quality ultra|balanced --apply`는 설정을 원문 보존 방식으로 저장한 뒤 현재 프로젝트의 플랫폼 하네스를 갱신하고, 일부 플랫폼 실패 시 적용 수와 정확한 재시도 명령을 출력한다.

- **디자인 시스템 문서 provider preflight** (2026-07-10): `auto design docs`가 프로젝트의 Astryx, shadcn/Radix/Tailwind, 로컬 디자인 소스를 metadata-only로 감지하고 component/template/token 문서 preflight를 Markdown 또는 JSON으로 출력한다. `auto design pack`에도 같은 provider 보고서와 setup gap을 포함하며, `design.docs_providers`로 탐지 범위를 제한할 수 있다. Frontend executor, reviewer, verifier와 Claude/Codex/Gemini 템플릿은 감지된 provider의 실제 props/import/token 문서를 먼저 확인하고, Astryx가 없는 프로젝트에는 의존성을 추가하지 않도록 동기화했다.

- **GPT-5.6 기반 Codex 품질 프로필 통합 (SPEC-CODEXQUAL-001)** (2026-07-10): Codex supervisor, managed subagent/native multi-agent, orchestra의 모델·reasoning effort 결정을 하나의 quality resolver로 통합했다. Balanced는 supervisor/orchestra와 Opus-tier worker에 `gpt-5.6-sol+xhigh`, Sonnet-tier worker에 `gpt-5.6-terra+role effort`, Haiku-tier worker에 `gpt-5.6-luna+role effort`를 사용한다. Ultra는 depth-0 supervisor/orchestra에 자동 task delegation을 포함한 Sol+`ultra`, 이미 명시적으로 배치된 managed worker에 Sol+`max`를 사용한다. `codex debug models` structured catalog로 같은 모델의 effort downgrade를 먼저 적용하고, 모델 미지원 시 `gpt-5.5`, 호환 모델 부재 시 runtime default로 관측 가능하게 fallback한다. Orchestra provider에는 `model_policy: quality|pinned` 소유권을 도입해 exact historical canonical 설정만 이행하고 custom argv와 기존 사용자 root model/effort는 보존한다. Runtime `--quality`/`--effort`는 일반 orchestra, `orchestra run`, structured SPEC review에 동일하게 적용된다.

- **Worker redline 수정 지침 전달 배선 (SPEC-REDLINE-EDIT-WIRE-001)** (2026-07-09): ADK worker가 A2A payload의 `redline_instructions`를 block ID와 정제된 수정 지침만 포함하는 untrusted JSON section으로 만들어 prompt 끝에 추가한다. 빈 항목과 digest·approval binding 필드는 제외하며, carrier가 없으면 기존 prompt를 그대로 유지한다. 회귀 테스트는 허용 필드만 전달되고 신뢰 경계 문구가 유지되는지 검증한다.

- **라이브 실행 경로 방어 배선 (SPEC-ADK-LIVEPATH-DEFENSE-001, completed 2026-07-08)**: 설계 감사에서 발견된 "구현돼 있지만 라이브 경로가 우회하던" 3개 방어를 실제 실행 경로에 연결했다. 인터랙티브 debate/rebuttal/judge prompt builder가 subprocess 템플릿과 같은 `AUTOPUS_PART_<hex>-BEGIN/END` fence와 SECURITY NOTE를 적용해 forged header/ignore-instruction payload를 데이터 영역 안에 가둔다. wired `pkg/worker/parallel.WorktreeManager.Create`는 `refs.lock`/`packed-refs.lock`류 shared-lock 실패에 base 3s, factor 2, 최대 3회 retry를 수행하고, dead-in-production `pkg/pipeline.WorktreeManager` private retry duplicate는 제거하되 `NewWorktreeManager`/`Create`/`Remove`/`ActiveCount` public API는 보존했다. 신규 `pkg/experiment.Loop`와 `auto experiment run`은 `MaxIterations`, `CircuitBreakerN`, context cancellation, `ExperimentTimeout`을 in-process hard stop으로 강제하며 `stop_reason`/`total_iterations`를 출력한다. 추가 hardening으로 `pkg/worker/taskid`가 worktree task ID를 branch/path 생성 전에 검증하고, metric command validator가 `&` background operator를 거부한다. 검증: `go test ./pkg/orchestra/... ./pkg/worker/... ./pkg/pipeline/... ./pkg/experiment/... ./internal/cli/...` PASS, `auto spec validate .autopus/specs/SPEC-ADK-LIVEPATH-DEFENSE-001 --strict` PASS, review PASS. Completion Verdict: Outcome Lock satisfied, mandatory 12/12, Must acceptance 7/7, Completion Debt none.

- **route_team 안정성을 manual pipeline 수준으로 격상 (SPEC-HARNESS-WORKFLOW-STABILITY-001)** (2026-06-29): claude-code에서 `auto workflow doctor` 통과 시 `/auto go --team`이 서빙하는 결정적 `route_team` substrate의 네 안정성 격차를 닫음 — ①`gate_build_test` 실패가 즉시 abort가 아니라 `MaxRetry=3`로 bounded RALF remediation + no-progress circuit-break(`pkg/workflow/remediation.go::RunGateRemediation`, `AbortReason="circuit_break_no_progress"`), ②결정적 85% coverage gate(`[NEW] pkg/workflow/coverage_gate.go::EvaluateCoverageGate` — exit-code-only `CommandRunner`로는 stdout을 못 얻으므로 `CoverageRunner.RunOutput` stdout seam 신설, `GateResult`/`VerdictSourceExitCode` 재사용), ③security>code-quality review barrier(`RunReviewBarrier`/`ConsolidateReviewVerdict`, security FAIL → `Barrier=true`/`Reason="security_fail"`), ④phantom config key 제거 — `[NEW] pkg/config/schema_workflow.go::WorkflowConf{TeamDefault,CoverageThreshold}`를 `HarnessConfig`에 추가하고 `DefaultFullConfig` 기본 `TeamDefault=true`(현행 동작 보존) + `applyMissingDefaults` Load-path backfill(섹션 부재/부분 시 zero-value false 금지) + `Validate`/`ParseSchema` 0..100 범위 검증(named error). 안정성은 prose가 아니라 **실 dispatcher 재진입점**으로 보장: `deriveTeamWorkflowJS`를 multi-segment(A planning~gate / B annotation~testing / C review / D release_hygiene)로 확장해 coverage gate가 testing↔review 사이, review barrier가 review↔release_hygiene 사이에 결정적으로 끼어듦(`SEGMENT==='C'`/`'D'` guard). 결정 로직은 LLM-free 순수 Go 함수가 source of truth이고 JS는 verdict 없는 boundary marker 유지. dispatcher contract(`content/skills/harness-workflow.md`·`agent-teams.md`·`auto-router.md.tmpl`·gemini mirror) A→B→C→D 정합화, parity gate(`pkg/content/workflow_parity.go`)를 새 schema field로 fail-closed 확장. regression-0: route_a 2-segment·doctor version pin(2.1.154)·non-claude 플랫폼 불변. 검증: build/vet/gofmt clean, `go test -race -cover ./pkg/workflow/... ./pkg/config/... ./pkg/content/...` 전부 ok(89.2%/87.8%/94.4%, 전부 ≥85%), review.md PASS·6 findings(F-001~006) 전부 resolved, 모든 새 `.go` ≤300줄. **잔여(operational residual, Completion Debt 아님)**: 실 claude-code 세션 `/auto go --team` 라이브 클릭스루는 hermetic 증명 불가(로직은 S1–S12 hermetic oracle로 검증됨).

- **Autopus 기본 minimality discipline (SPEC-ADK-MINIMALITY-DISCIPLINE-001)** (2026-06-27): `@auto plan`, `@auto go`, `@auto fix`, `@auto review` guidance에 "필요한 만큼만 구현" 결정을 기본 discipline으로 배선. plan/spec-writer는 `Minimality Decision Matrix`와 신규 dependency/abstraction justification을 기록하고, go/agent-pipeline은 existing code/helper/pattern 우선 탐색과 minimum sufficient verification receipt를 요구하며, fix/debugger는 caller/shared root-cause 확인 없이는 symptom-only patch를 `revise-target`으로 남긴다. review/reviewer/shared orchestra reviewer는 `Correctness/Security Findings`와 `Complexity Findings`를 분리하고 complexity tag(`delete`, `stdlib`, `native`, `yagni`, `shrink`, `existing-helper`, `existing-dependency`)를 고정했다. `qualityloop`는 minimality reason code 반복 신호를 inactive skill/playbook candidate로 라우팅하고, `skillevolve` path policy는 generated/runtime/plugin-cache/root artifact 변형을 fail-closed로 막는다. 검증: `go test ./templates ./pkg/adapter/codex ./pkg/adapter/opencode ./pkg/adapter/gemini ./pkg/qualityloop ./pkg/skillevolve`, `go run ./cmd/auto spec validate .autopus/specs/SPEC-ADK-MINIMALITY-DISCIPLINE-001 --strict`.

- **Homebrew tap 자동 배포 활성화 (goreleaser `brews`)** (2026-06-22): 릴리즈 시 `auto` CLI formula를 `Insajin/homebrew-autopus` tap repo로 자동 publish하도록 배선. tap repo 신규 생성(public), `.goreleaser.yaml`의 `brews` 블록 활성화(`name: auto`·`repository: Insajin/homebrew-autopus@main`·`directory: Formula`·`install bin.install "auto"`·`test auto version`), `release.yaml`가 cross-repo 푸시 토큰 `HOMEBREW_TAP_TOKEN`을 goreleaser에 전달. `goreleaser check` 통과(brews는 향후 goreleaser v3에서 `homebrew_casks`로 마이그 필요 — deprecation 경고만, v2에서 동작). ⚠️**운영 선행조건**: tap repo에 contents:write 권한을 가진 PAT/fine-grained 토큰을 autopus-adk 저장소 시크릿 `HOMEBREW_TAP_TOKEN`으로 등록해야 다음 릴리즈에서 formula가 publish됨(기본 `GITHUB_TOKEN`은 동일 repo만 접근). 등록 후 `brew install Insajin/autopus/auto` 사용 가능.

- **route_team executor file-ownership 하드 강제 — `auto workflow merge --ownership` (SPEC-HARNESS-WORKFLOW-FIDELITY-001 improvement)** (2026-06-22): executor coordination을 확률적 prompt 유도에서 merge-time 하드 보장으로 격상. 생성된 segment A가 planner 산출(`plan`)을 **return**하고(생성기: top-level `let plan`+`return { plan }`), 디스패처가 이를 임시 JSON으로 persist해 `auto workflow merge --run <id> --ownership <plan.json>`로 전달한다. merge는 각 worktree를 수행한 task에 **1:1 global best-overlap 배정**(`assignWorktreesToTasks`: 최고 overlap pair부터 greedy 점유 → 두 worktree가 한 task를 공유하지 않음, 어긋난 executor도 실제 수행 task로 강제됨)하고 **그 task 소유 파일만** 머지한다. 소유 밖 파일(executor가 다른 task 파일로 overreach)은 `skipped_out_of_scope`로 보고하고 복사하지 않아 executor 오버랩 충돌을 원천 제거. planner 경로 정규화(absolute/prefixed LLM 경로 ↔ repo-relative suffix 매칭, `ownsFile`). `--ownership` 미제공 시 기존 conflict-skip 폴백 유지. `pkg/workflow/merge_ownership.go`(`TaskOwnership`·`ParsePlanOwnership`{tasks}/{plan.tasks}·`ownsFile`·`assignWorktreesToTasks`) + merge.go split(discovery → `merge_discover.go`로 300줄 한계 유지). 회귀 테스트 `merge_ownership_test.go`(parse·suffix-match·강제 overlap 시 stray 드롭+owner 콘텐츠 우선). ⭐**실 런타임 검증**: greeting(impl+test) SPEC로 segment A → planner가 **1 task로 그룹화**(coordination fix 실증, 설명에 "must never be split across worktrees") → segment A가 `{plan}` return(seam 실증) → 디스패처가 plan.json 기록 → `merge --ownership`이 owned 파일 둘 다 머지(exit 0). 게이트 green: build/vet/gofmt·`-race`(pkg/workflow)·golangci 0 issues·file-size≤300.

- **`auto workflow merge` — route_team executor worktree consolidation (SPEC-HARNESS-WORKFLOW-FIDELITY-001 live e2e 후속)** (2026-06-22): FIDELITY-001 executor 종단 e2e가 substrate-level blocker를 드러냄 — route_team 병렬 executor는 Workflow 런타임 `isolation:'worktree'`로 각자 격리 worktree(`.claude/worktrees/wf_<runid>-<N>`)에서 작업하고 **uncommitted 변경을 남기는데**(commit 아님, 실 런타임 실측), 이를 merge하는 단계가 없어 executor 산출이 orphan → `auto workflow gate`가 무변경 main tree를 vacuous pass → route_team 종단 비기능이었다. **신규 결정적 Go 단계** `auto workflow merge --run <runid> [--working-dir]`: runID에 속한 worktree를 `git worktree list --porcelain`으로 열거(`<workingDir>/.claude/worktrees/` 봉쇄), 각 worktree의 `git status --porcelain` 변경 파일을 workingDir로 복사(file-ownership 충돌은 감지·skip·report), `git add` 스테이징 후 worktree+브랜치 정리. `pkg/workflow/merge.go`(+`merge_copy.go`·`merge_links_{unix,other}.go`, GitOutputRunner stdout seam, `pkg/workflow`→`internal/cli` 미import 경계 유지) + `internal/cli/workflow_merge.go`. 디스패처 계약(`content/skills/harness-workflow.md ### Segmented Dispatch Contract`)을 **5-step**으로 갱신: launch A → **merge** → gate → launch B → hygiene. ⭐**실 런타임 live 통합 검증**: 2 executor가 격리 worktree에 disjoint 파일 생성 → merge가 둘 다 consolidate+stage+worktree 제거(exit 0). ⭐⭐**security-auditor 3-라운드 적대 감사로 실 취약점 4건 발견·수정·재실측 PASS**: H-2(과다선택 데이터손실 — `.claude/worktrees/` EvalSymlinks 봉쇄로 main/외부 worktree 제외), M-1(심링크 dst 탈출/비원자 쓰기 — `ensureWithin` EvalSymlinks 조상 해석 + temp+rename), H-1(심링크 src exfil — Lstat 거부 + `O_NOFOLLOW`), H-1-RESIDUAL(**하드링크 src exfil**, 실측 비밀 유출 확인 → `Nlink>1` 수집스킵 + fd `in.Stat()` 백스톱 이중방어; build-tagged unix/non-unix). 회귀 테스트 `pkg/workflow/merge_security_test.go`(symlink/hardlink/containment/deleted) + `merge_test.go`(disjoint/conflict/traversal/unrelated/empty). 최종 감사 Critical/High 0. 게이트 green: build/vet/gofmt·`-race`(pkg/workflow·internal/cli)·file-size≤300. 잔여 L-2(특수문자 파일명 무성 누락, 비차단). 이로써 FIDELITY-001 worktree-merge 종단 blocker 해소(남은 것은 단일 실 SPEC chained run).

### Fixed

- **공유 ADK의 visual snapshot 검증 호환성 복구** (2026-07-16): Desktop 채택 요구를 모든 프로젝트의 기본 hard failure로 확장하던 후보를 호환성 우선으로 재구성했다. 기존 `.autopus/design/verify/latest.json`과 Go report 타입은 v1 그대로 유지하고 상세 assertion/project/proof는 `latest.v2.json` 및 별도 V2 타입으로 분리한다. snapshot proof 누락·비활성·Playwright 1.58 공개 API 한계는 기본 실행에서 finding으로만 남고 `--strict-visual-gate`에서만 차단되며, 실제 Playwright 실행 오류는 계속 항상 실패한다. Reporter는 private `_fullProject` 대신 1.59+ 공개 API를 사용하고 `--update-snapshots=none`을 강제한다. custom project별 최종 PASS, retry/result pairing, 이미지 자원 한도, `os.Root` 경로 고정, `legacy_sha256` 세대 결합, 정제된 stderr 진단을 회귀 계약으로 고정했다. QAMESH ingestion은 실제 consumer가 없어 v2에서는 handoff 후보를 `WARN`으로 기록한다. v1의 기존 `qamesh_handoff` 상태와 check 순서는 공유 소비자 호환성을 위해 그대로 유지하며, ingestion 성공의 근거로 사용하지 않는다. 이 변경은 최신 `v0.50.70` 보호 릴리스 계보 위의 로컬 통합 후보이며 태그·릴리스는 포함하지 않는다.

- **기존 Codex 프로젝트의 모델 상속 이행** (2026-07-11): `auto update`가 Autopus에서 생성한 뒤 수정되지 않은 과거 `.codex/config.toml`의 `gpt-5.5+xhigh` 설정을 감지하면 `quality.supervisor_model_policy: inherit`를 명시하고 프로젝트의 model/effort override를 제거한다. 생성 헤더, manifest merge 정책, 전체 파일 checksum, 과거 관리 tuple이 모두 일치할 때만 자동 이행하며, 사용자 marker, checksum drift, custom tuple은 그대로 보존한다. 같은 릴리스에서 잘못 `pinned`로 기록한 정확한 v0.50.66 Codex orchestra provider는 `quality`로 복구하되 near-match와 명시적 최신 정책은 변경하지 않는다. `auto update --plan`은 쓰기 없이 예정된 이행을 표시한다. Codex 갱신이 실패하면 supervisor policy를 원복하고, workspace 후속 target이 실패하면 앞선 target과 현재 target의 generated transaction 및 원래 `autopus.yaml`을 함께 복원한다. `auto doctor`는 실제 merge와 같은 키 단위 ownership 규칙으로 legacy shadowing, 소유권이 모호한 설정, 적용되지 않은 explicit `inherit`를 읽기 전용 경고로 보고한다.

- **플랫폼별 스킬 제외 출력 명확화** (2026-07-11): Codex와 Gemini 하네스 업데이트에서 Claude 전용 스킬을 오류처럼 보이는 `incompatible`로 표시하던 문구를 `platform-skipped`로 바꾸고, 제외된 스킬 이름을 함께 표시한다. 플랫폼별 스킬 생성 동작은 그대로 유지한다.

- **Go 표준 라이브러리 TLS 취약점 대응** (2026-07-10): toolchain과 Security workflow를 Go `1.26.5`로 올려 `crypto/tls`의 Encrypted Client Hello privacy leak인 `GO-2026-5856`을 해소했다. Security Scan이 patch version을 명시적으로 설치하므로 runner의 `1.26` 해석이나 캐시 상태와 관계없이 수정된 표준 라이브러리로 `govulncheck`와 릴리즈 gate를 실행한다.

- **route_team executor coordination — planner가 상호의존 파일을 분리해 발생하던 merge conflict 예방 (SPEC-HARNESS-WORKFLOW-FIDELITY-001 chained run 발견)** (2026-06-22): chained run 관측 — planner가 impl(`greeting.go`)과 그 test(`greeting_test.go`)를 별도 task로 분리하면, test task의 executor가 격리 worktree에서 컴파일을 위해 impl을 재생성→두 executor가 같은 파일 소유→merge가 conflict로 skip→build 불가(fail-fast, 안전하나 run 재시도 필요). 근본 원인은 isolated 병렬 실행에 맞지 않는 task 분해. **수정**(`pkg/content/workflow_generate_team.go`): planner 프롬프트를 "병렬 isolated-worktree 실행용 disjoint task 분해 + 컴파일 상호의존 파일(impl+test, type+소비자)은 한 task로 그룹화·절대 분리 금지" 제약으로 enrich + executor 프롬프트에 "배정된 files만 소유/생성, 그 외 파일은 병렬 executor 소유라 손대지 말 것" 가드. **planner-only probe 실증**: 동일 impl+test SPEC→taskCount=1, greeting.go+greeting_test.go가 같은 task(grouped), planner가 "상호의존→단일 executor 소유 필수" 명시 추론. merge 무변경(conflict 정책 그대로 안전망).

- **`auto workflow merge`가 새 디렉터리 내 untracked 파일을 누락 (SPEC-HARNESS-WORKFLOW-FIDELITY-001 chained e2e 발견)** (2026-06-22): 단일 실 SPEC chained run(segment A→merge→gate→segment B) 중 발견. `changedFiles`가 `git status --porcelain`(기본)을 써서 **새 untracked 디렉터리를 `?? dir/` 한 줄로 collapse** → 코드가 이를 디렉터리(non-regular)로 보고 skip → executor가 **새 패키지 디렉터리**(흔한 경우: `pkg/greeting/`)에 만든 파일이 전부 merge에서 누락되고 worktree는 그대로 제거되어 산출 유실. **수정**: `git status --porcelain --untracked-files=all`로 중첩 파일을 개별 열거. 실-git 회귀 테스트 `pkg/workflow/merge_realgit_test.go::TestMerge_RealGit_NewDirectoryEnumerated`(temp repo에 새 디렉터리+중첩 파일 생성→개별 열거 단언; fake-runner 테스트는 CLI 플래그 누락을 못 잡으므로 실 git 필요)로 잠금. flat-file 단위/통합 테스트가 가렸던 버그 — 실 SPEC chained run(새 패키지 생성)이 적발.

- **생성 워크플로 JS의 `args` 전파 버그 — 실 런타임은 args를 JSON 문자열로 전달 (SPEC-HARNESS-WORKFLOW-FIDELITY-001 live e2e / SPEC-HARNESS-WORKFLOW-RUNTIME-001 후속)** (2026-06-22): FIDELITY-001 live e2e(실 Claude Code Workflow 런타임 v2.1.174 디스패치) 중 발견. **실 런타임은 `args` 글로벌을 parsed object가 아니라 JSON STRING으로 전달한다**(`typeof args === 'string'` 실측). 따라서 생성 JS의 `const SEGMENT = (args && args.segment) || 'A'`는 항상 'A'로 폴백(→ **segment B 영영 미실행 = segmented dispatch 무력화**)하고 `const ctx = args`는 `.spec` 부재로 빈 컨텍스트가 됐다. RUNTIME-001의 "launch PROVEN"은 args 없이 돌린 0-agent 실행이라 이 버그가 잠복(launch는 됐으나 args 실전 전달은 0회). **수정**: 두 생성기(`pkg/content/workflow_generate.go::deriveWorkflowJS`(route_a)·`workflow_generate_team.go::deriveTeamWorkflowJS`(route_team)) 공유 preamble에 `const ARGV = (typeof args === 'string') ? (args ? JSON.parse(args) : {}) : (args || {})` 정규화(공유 상수 `workflowArgvNormalizeJS`)를 추가하고 `ctx`/`RT`/`SEGMENT`를 ARGV에서 읽도록 변경(string·object·undefined 모두 수용). **재검증**: 수정 전 sentinel `segment:'Z'`는 planner를 잘못 spawn(SEGMENT 버그 'A')했으나 수정 후 동일 sentinel은 0 agents(SEGMENT 정상 'Z') → fix 실증. 추가로 실 planner agent(agentType:'planner')에 `schema: PLAN_SCHEMA` 디스패치 → 검증된 `{tasks:[{id,description,files}]}` 2-task 반환(file ownership 비충돌) 실증. `launch-contract` 오라클에 ARGV 정규화 단언 추가, route_a/route_team `.tmpl` 재생성(route_a golden 동반 갱신). 게이트 green: build/vet/gofmt·`-race`(content·workflow). 잔여: executor parallel/worktree 실 코드-write fan-out + 디스패처 segment-gate 종단 루프(파괴적·operational Completion Debt).

### Added

- **route_team 생성 JS를 충실한 전문 에이전트 팀 디스패치로 격상 (SPEC-HARNESS-WORKFLOW-FIDELITY-001, status: implemented)** (2026-06-22): `SPEC-HARNESS-WORKFLOW-RUNTIME-001`(launch 정합)의 후속. 생성 `route_team.workflow.js`는 launch는 되지만 디스패치가 thin skeleton(`agent(\`Execute <role> agent for spec ...\`, {model,effort})` — agentType 부재·얇은 프롬프트·index-only fan-out)이라 Route A 서브에이전트 파이프라인보다 충실도가 낮아 default-on 기본값으로 부적합했다. **격상**(`pkg/content/workflow_generate_team.go::deriveTeamWorkflowJS`): (1) phase별 등록된 `agentType` emit(planning→`planner`, test_scaffold→`tester`, implementation→`executor`, annotation→`annotator`, testing→`tester`, review→`reviewer`+`security-auditor`) → generic Workflow 에이전트 대신 전문 subagent 시스템 프롬프트(TRUST-5/TDD/OWASP/@AX) 적용; (2) planning이 inline `PLAN_SCHEMA`(id/description/files)로 structured-output 캡처(`const plan = await agent(..., {agentType:'planner', schema: PLAN_SCHEMA, ...})`); (3) implementation fan-out이 `plan.tasks`를 task별로 thread(`min(plan.tasks.length, fan_out_cap≤5)`, task id/description/file-ownership 프롬프트)하여 `parallel(executors)` + `isolation:'worktree'`로 실행; (4) task-focused 프롬프트 enrichment(bare "Execute <role> agent" skeleton 제거). ⭐**실 Workflow 런타임 API 정합(correctness)**: baseline의 `parallel(...executors)`(이미 호출된 promise를 spread)는 실 계약 `parallel(thunks: Array<() => Promise>)`과 어긋나 런타임 crash했을 형태 → `executors.push(() => agent(...))` thunk + `parallel(executors)` 배열로 수정. **0-서브에이전트 probe를 실 Workflow 런타임에 디스패치해 경험적 확인**(`parallel([()=>...])`→결과 배열·`parallel([])`→clean no-op·0 agents·25ms·에러 0). ⭐**F-001 fail-fast(feasibility)**: 생성 JS가 `parallel`/`isolation`을 hard-require하므로 `pkg/workflow/doctor.go`에서 둘을 AdvisoryPrimitives→**RequiredPrimitives 승격** — 미지원 런타임은 doctor fail → 안전한 Route A 폴백(launch 후 mid-crash 방지). liveProber는 primitive별 동일 `present` 반환이라 실 경로 불변. ⭐**F-002 degenerate floor(completeness)**: 빈/실패 `plan.tasks`의 zero-executor silent no-op → 전체-SPEC 단일 fallback executor floor. ⭐**F-004**: review synthesis/vote 호출 모두 `agentType:'reviewer'`(count==2)·audit는 `security-auditor`(count==1) 일관성 잠금. 신규 hermetic 오라클 `pkg/content/workflow_fidelity_contract_test.go`(`agentType`/`schema: PLAN_SCHEMA`/`parallel(`/`push(() => agent(`/`isolation:'worktree'`/`Math.min`+`plan.tasks`/floor 단언 + skeleton-prompt 음성 단언) + `workflow_generate_team_test.go`/`workflow_launch_contract_test.go` faithful 단언 갱신. **trust boundary**: planner task description(untrusted LLM 산출)은 런타임 `plan.tasks[i]` 데이터로만 소비(생성 텍스트 미보간), JS-injection whitelist(phase-id/model/effort/result_type) 불변, agentType는 고정 Go 리터럴. **회귀 0**: route_a 생성 표면 byte-unchanged(`TestS19_RouteARegressionGolden`)·비-claude `--team` 불변. 게이트 green: build/vet/gofmt/`-race`(content·workflow·cli)·file-size≤300·`.tmpl` 재생성 byte-stable·idempotent. SPEC review judge(claude) PASS(critical 0/security 0/major 1=F-001) + 후속 reviewer APPROVE(0 blocker) + security-auditor PASS(0 Critical/High/Medium). **Completion Debt(잔여)**: route_team 실 multi-agent real-LLM 종단 실행(specialized agentType spawn + task-threaded parallel/worktree 실 honor)은 hermetic 불가한 operational 잔여 → `implemented` 유지(운영 검증 후 completed 승격).

- **생성 워크플로 JS를 실제 Workflow 런타임 API에 정합 + segmented dispatch (SPEC-HARNESS-WORKFLOW-RUNTIME-001, status: implemented)** (2026-06-22): `SPEC-HARNESS-WORKFLOW-001`(route_a)·`SPEC-HARNESS-WORKFLOW-TEAM-001`(route_team)이 생성한 `.claude/workflows/route_{a,team}.workflow.js`는 실제 Claude Code Workflow 런타임에서 **`SyntaxError: Unexpected keyword 'export'`로 launch 불가**였다(실 디스패치로 실증). 근본 원인: 생성 JS가 런타임 미지원 API(`export default async function run()` 엔트리 + `env()`·`agent.exec()`·role-only `agent('executor')`·3-인자 `phase()`)를 가정. **수정**: 두 생성기(`pkg/content/workflow_generate.go::deriveWorkflowJS`·`workflow_generate_team.go::deriveTeamWorkflowJS`)가 실 API(단일 `export const meta` + top-level 본문 + `agent(prompt, opts)`(prompt=task 문자열·`${ctx.spec}` 보간) + `args` 글로벌, `export default`/`env(`/`agent.exec(` 0)를 방출하도록 재작성. **Segmented dispatch**(결정적 게이트를 실 barrier로): 단일 `workflow({scriptPath}, args)` launch가 전 phase를 무조건 실행하므로 외부 Go 게이트가 mid-launch를 못 막는다 → 생성 JS에 `const SEGMENT = (args && args.segment) || 'A'` 가드(A = …→`gate_build_test` 마커, B = `annotation`→…→`release_hygiene` 마커)를 두고, 디스패처가 segment A launch → `auto workflow gate`(exit-code) hard barrier → verdict=pass일 때만 segment B launch → `auto check --hygiene --arch --quiet --staged`. 게이트 phase는 `phase(id)+log()` 경계 마커이며 실행은 JS 밖 Go(`verdict_source: exit_code` 보존, "JS는 sequencing만" 경계 유지). 품질 binding 전달 채널 `env`→`args.quality`. 신규 `pkg/content/workflow_launch_contract_test.go`(S1/S2/S3·S11) anti-theater 오라클: 첫 토큰 `export const meta`·`export` 1개·`export default`/`env(`/`agent.exec(` 0·SEGMENT preamble·segment A 마지막 phase=`gate_build_test`·segment B 첫 phase=`annotation`. ⭐**보안(security-auditor V-1, High proven JS-injection)**: `verdict_source`(`PhaseDef.ResultType`)가 model/effort/phase-id와 달리 parse 경계 미검증 → newline이 생성 JS `//` 주석을 종료시켜 실행문 emit·parity 통과 → `pkg/workflow/schema_validate.go::isSafeResultType`(whitelist `""|"exit_code"`)를 `ParseSchema`에서 강제 + 회귀 `TestParseSchema_RejectsUnsafeResultType`. ⭐⭐**operational launch PROVEN**: 재생성 route_a를 실 Workflow 런타임 디스패치 → 완료(0 agents·SyntaxError 0); route_team은 구조동치 + hermetic contract test. 디스패처 계약 docs(`content/skills/harness-workflow.md`·`agent-teams.md`·`templates/claude/commands/auto-router.md.tmpl`)에 2-segment + args `{spec, workingDir, quality, segment}` 명세. 게이트 green: build/vet/gofmt/`-race`(content·workflow·cli)·file-size≤300. reviewer APPROVE(blocking 봉합)·security PASS(V-1 수정 후). 잔여: route_team 실 멀티에이전트 end-to-end 1회(operational, 본 commit 범위 밖).

- **`--team`을 claude-code 결정적 Workflow 기반층으로 대체 (SPEC-HARNESS-WORKFLOW-TEAM-001, status: implemented)** (2026-06-21): 부모 `SPEC-HARNESS-WORKFLOW-001`(route_a, 비-team `--workflow`)에 HARD 의존하며, claude-code 플랫폼에 한해 `/auto go --team`의 "parallel multi-agent" 의도를 **결정적 team Workflow 실행 기반층**(`route_team`)으로 해소한다. 정본(SoT) = `content/workflows/route_team.{md,schema.json}` 2파일(route_a를 재정의하지 않는 별도 8-phase 집합: planning → test_scaffold → implementation(병렬/worktree) → gate_build_test(Gate 2, exit-code) → annotation → testing → review(reviewer+security_auditor) → release_hygiene), JS는 `templates/claude/workflows/route_team.workflow.js.tmpl` → 설치 시 `.claude/workflows/route_team.workflow.js`(편집금지 generated-surface, manifest 파생). 품질 모드는 **모델 tier(기존 `pkg/cost/pricing.go::ModelForAgent`)·effort(기존 `internal/cli/effort_resolve.go::ResolveEffort`)·오케스트레이션 깊이(`pkg/workflow/depth.go::ResolveDepth`, bounded: MaxVerifyVotes=3/MaxFanOut=5/MaxRetry=3)** 세 축을 동시 구동한다. 아키텍처 경계 보존(`pkg/workflow`는 `internal/cli` 미import): 품질→(model,effort) 해석은 CLI 디스패치(`internal/cli/workflow_quality_binding.go`)가 수행하고 결과를 `pkg/workflow/binding.go::QualityBinding` 데이터로 주입하며, 생성 JS는 `RT = JSON.parse(env('AUTOPUS_WORKFLOW_QUALITY'))` override seam을 baseline 리터럴 fallback과 함께 읽는다(런타임 우선). model/effort 문자열은 생성 JS에 보간되므로 `pkg/workflow/schema_validate.go` whitelist/enum으로 parse 경계 fail-closed(JS-injection 방어). parity 게이트(`pkg/content/workflow_parity.go`)는 model/effort/depth 필드까지 확장·fail-closed. `auto workflow render --route team --quality <mode>`가 route 선택+overlay를 노출, claude adapter(`pkg/adapter/claude/claude_workflow.go`)가 route_a와 route_team JS를 함께 설치. routing/fallback taxonomy 1:1 보존(disable=`--no-workflow`/config `workflow.team_default=false` → 기존 Agent Teams; doctor fail → fail-fast Route A; 비-claude → `--team` 불변 = **회귀 0**). `--multi`는 직교(substrate 비결합). SPEC review PASS 69/69(claude·codex·gemini, F-001/F-002 suggestion resolved). sync 시점 게이트 재실행 green: `go build`/`vet`/`gofmt`/`-race`(pkg/workflow·pkg/content·internal/cli·pkg/adapter/claude·pkg/cost), file-size 전 신규 `.go` ≤144, `auto workflow doctor` overall=pass(v2.1.174), team render가 8-phase·ultra overlay(implementation model=claude-opus-4-8/effort=max·review votes=3/synthesis=true)·fan-out·env seam 노출(S16/S18/S19/S20). **Completion Debt NOT none**: live end-to-end `/auto go --team --quality ultra` 실행(claude-code Workflow 런타임이 설치된 route_team.workflow.js를 실제 실행, 실 LLM 트래픽으로 executor×N+reviewer+security_auditor 구동)은 결정적 hermetic 오라클로 불가한 operational 잔여이며 SPEC 설계상 **sync completion을 차단**한다 → status `completed` 미승격, `implemented` 유지(운영 검증 후 재-sync 필요). 부모 `SPEC-HARNESS-WORKFLOW-001`(route_a, 비-team `--workflow`)에 HARD 의존하며, claude-code 플랫폼에 한해 `/auto go --team`의 "parallel multi-agent" 의도를 **결정적 team Workflow 실행 기반층**(`route_team`)으로 해소한다. 정본(SoT) = `content/workflows/route_team.{md,schema.json}` 2파일(route_a를 재정의하지 않는 별도 8-phase 집합: planning → test_scaffold → implementation(병렬/worktree) → gate_build_test(Gate 2, exit-code) → annotation → testing → review(reviewer+security_auditor) → release_hygiene), JS는 `templates/claude/workflows/route_team.workflow.js.tmpl` → 설치 시 `.claude/workflows/route_team.workflow.js`(편집금지 generated-surface, manifest 파생). 품질 모드는 **모델 tier(기존 `pkg/cost/pricing.go::ModelForAgent`)·effort(기존 `internal/cli/effort_resolve.go::ResolveEffort`)·오케스트레이션 깊이(`pkg/workflow/depth.go::ResolveDepth`, bounded: MaxVerifyVotes=3/MaxFanOut=5/MaxRetry=3)** 세 축을 동시 구동한다. 아키텍처 경계 보존(`pkg/workflow`는 `internal/cli` 미import): 품질→(model,effort) 해석은 CLI 디스패치(`internal/cli/workflow_quality_binding.go`)가 수행하고 결과를 `pkg/workflow/binding.go::QualityBinding` 데이터로 주입하며, 생성 JS는 `RT = JSON.parse(env('AUTOPUS_WORKFLOW_QUALITY'))` override seam을 baseline 리터럴 fallback과 함께 읽는다(런타임 우선). model/effort 문자열은 생성 JS에 보간되므로 `pkg/workflow/schema_validate.go` whitelist/enum으로 parse 경계 fail-closed(JS-injection 방어). parity 게이트(`pkg/content/workflow_parity.go`)는 model/effort/depth 필드까지 확장·fail-closed. `auto workflow render --route team --quality <mode>`가 route 선택+overlay를 노출, claude adapter(`pkg/adapter/claude/claude_workflow.go`)가 route_a와 route_team JS를 함께 설치. routing/fallback taxonomy 1:1 보존(disable=`--no-workflow`/config `workflow.team_default=false` → 기존 Agent Teams; doctor fail → fail-fast Route A; 비-claude → `--team` 불변 = **회귀 0**). `--multi`는 직교(substrate 비결합). SPEC review PASS 69/69(claude·codex·gemini, F-001/F-002 suggestion resolved). sync 시점 게이트 재실행 green: `go build`/`vet`/`gofmt`/`-race`(pkg/workflow·pkg/content·internal/cli·pkg/adapter/claude·pkg/cost), file-size 전 신규 `.go` ≤144, `auto workflow doctor` overall=pass(v2.1.174), team render가 8-phase·ultra overlay(implementation model=claude-opus-4-8/effort=max·review votes=3/synthesis=true)·fan-out·env seam 노출(S16/S18/S19/S20). **Completion Debt NOT none**: live end-to-end `/auto go --team --quality ultra` 실행(claude-code Workflow 런타임이 설치된 route_team.workflow.js를 실제 실행, 실 LLM 트래픽으로 executor×N+reviewer+security_auditor 구동)은 결정적 hermetic 오라클로 불가한 operational 잔여이며 SPEC 설계상 **sync completion을 차단**한다 → status `completed` 미승격, `implemented` 유지(운영 검증 후 재-sync 필요).

- **결정적 `--workflow` opt-in 라우트 기반층 (SPEC-HARNESS-WORKFLOW-001)** (2026-06-19): `/auto go` Route A를 Claude Code의 Dynamic Workflows 위에서 결정적으로 실행하는 claude-code 전용 opt-in 라우트의 안전 기반층을 추가한다. **정본(SoT) = manifest 2파일**(`content/workflows/route_a.md` 사람 계약 + `route_a.schema.json` phase-id/retry/budget/result-type 권위)이며, JS(`templates/claude/workflows/route_a.workflow.js.tmpl` → 설치 시 `.claude/workflows/route_a.workflow.js`)는 manifest에서 파생되는 **편집금지 generated-surface**다(Workflow 저작 API가 무계약 내부 프리미티브라 고정 JS 정본 핀을 기각). `pkg/content/workflow_generate.go`가 정본에서 JS를 파생하고 `workflow_parity.go` parity 게이트가 md↔schema↔generated-js의 phase-id/retry/budget/result-type 집합 불일치를 **fail-closed**(exit≠0 + diverging 원소 보고, JS 미기록)로 차단한다. 신규 `pkg/workflow` 패키지: `doctor.go`(capability gate — Primary 프리미티브 agent/schema/phase만 hard-gate, parallel/isolation/budget/model-override는 advisory 비게이팅) + `doctor_version.go`(claude-code >= 2.1.154 핀) + `gate.go`(deterministic Gate — injectable `CommandRunner` seam이 build/test exit-code로 `{verdict, verdict_source:"exit_code", build_exit, test_exit}` 판정, LLM·PhaseBackend 비의존) + `render.go`(dry-run 렌더 + `pkg/promptlayer` 재사용 prompt-manifest 해시) + `fallback.go`(fallback taxonomy 전수 분류 — fail-fast/fail-closed/resumable/explicit, silent 금지) + `drift_gate.go`(release hygiene 종단 — generated-surface drift + `auto check --lore --message` + `auto check --arch --staged` 300줄 차단). `internal/cli/workflow.go`(+`workflow_gate.go`/`workflow_render.go`)가 `auto workflow doctor`/`render`/`gate` 커맨드를 제공하며 `gate`는 workflow JS→Go exit-code bridge다. 4-phase 결정적 실행: Planning → Implementation(worktree 변형은 기존 `pkg/pipeline.WorktreeManager`/`WorktreeSlotCap`=Go 소유, JS는 시퀀싱만) → deterministic Gate(exit-code) → release hygiene. 비-claude(codex/gemini/opencode)는 workflow JS·`--workflow` 라우트·harness-workflow 스킬 **0건으로 회귀**(skill_catalog_policy `claudeOnlySkillSet`으로 claude-scoped 설치) 후 Route A fail-fast 폴백. Outcome Lock satisfied · mandatory 12/12(REQ-001~012) · Must acceptance 14/14(S1-S11·S13·S16 hermetic green, S15 operational evidence) · Completion Debt none. sibling `SPEC-HARNESS-WORKFLOW-GATE-002`(결정적 게이트 엔진)는 Primary 비의존 approved. `go build`/`vet`/`gofmt`/`-race`(pkg/workflow·pkg/content·pkg/adapter·internal/cli) green, golangci-lint 0 issues, file-size 전 .go ≤300.

- **QAMESH-first QA policy and Codex QuestionGate transport** (2026-06-18): `auto qa full` now emits an explicit `qa_policy` payload and text summary that frames QAMESH as the project QA orchestration layer while treating Playwright/browser runners as Journey Pack adapters, not competing QA modes. Generated QA starters and Codex/Claude/Gemini testing guidance now ask for project, execution, environment/origin, credentials, mobile/cloud, or canary authority instead of asking users to choose between QAMESH and Playwright. Codex router, idea/plan/PRD clarification guidance now treats `request_user_input` as the preferred interactive transport whenever it is present in the active tool list, maps the same contract to Codex App Server `tool/requestUserInput`, and falls back to concise plain text only when no Codex question tool is exposed.

- **하네스 업데이트 트랜잭션 롤백 보강** (2026-06-16): `auto update --workspace`가 대상 저장소를 쓰기 전에 설정/플랫폼 preview를 선검증하고, Codex·Claude Code·Antigravity CLI·OpenCode 어댑터의 Update 경로를 공통 트랜잭션 journal 기반으로 묶어 중간 쓰기 실패 시 생성·수정·삭제된 managed surface와 manifest를 원상 복구한다. Claude/Gemini settings 후처리와 OpenCode stale surface prune도 트랜잭션 범위에 포함해 부분 업데이트와 workspace 다중 타깃 실패 전파를 막는다.

- **릴리스타임 크로스서피스 Journey 재생성 + diff 승인 게이트 (SPEC-QAMESH-011)** (2026-06-15): 사용자 호출 단일 명령 `auto qa release-readiness`를 추가해 현재 멀티서피스 코드베이스(web/desktop/mobile)를 분석→starter 템플릿 기반으로 `.autopus/qa/journeys/**` Journey Pack을 재합성→기존 팩과 구조적 필드 단위(added/changed/removed) 비교→정제된 결정적 diff(정확한 카운트·안정 정렬) 출력→**단일 승인 게이트에서 정지**(승인 전 영속/실행 0건, decline은 no-op)→승인 후에만 기존 `runCommand` exec 경로(`qarun.Execute`)로 크로스서피스 실행(present mobile 서피스에 `mobile-scripted` 레인 포함)→exit-code 파생 결정적 verdict + 정제된 `qamesh.evidence.v2` 매니페스트를 발행한다. CI/push/PR 자동트리거가 아닌 릴리스타임 user-invoked 전용(init·scheduler·hook·cron 등록 없음). 신규 패키지 `pkg/qa/regen`(analyze/synthesize/diff/redact/apply/ai-authority)·`pkg/qa/releasereadiness`(orchestrate/dispatch/execute) + CLI `internal/cli/qa_release_readiness.go`. ⭐핵심 설계: 공유 `release.ReleaseLanes()` 카탈로그를 **불변 유지**하고 release-readiness가 자체 레인셋(mobile-scripted 포함)을 합성(REQ-REG-01)·`qarun.Execute` 재사용으로 중복 실행엔진 없음. ⭐`journey.Validate`는 모바일 어댑터 정책에서만 `pass_fail_authority=="ai"`를 거부하므로 web/desktop을 커버하는 **surface-agnostic AI-authority guard**(`qa_regen_ai_authority_forbidden`)를 신설해 어떤 서피스도 AI 판정 권한을 못 갖게 한다(authoring·execution 양쪽 AI 권한 0). ⭐fail-closed: 미존재 도구는 `surface_tool_unavailable`, 부재 서피스는 `surface_absent`로 거짓 통과 금지(`exec.LookPath` 프로빙, GNU `timeout` 래퍼 금지) — reason code는 `pkg/qa/adapter` 와 dispatch 간 published 계약 상수. ⭐보안: diff·재합성 팩·증거 전부 `RedactDiff`+`AssertSafeText`로 정제 후 표시/영속, `apply.go`의 `pack.ID` 경로 traversal 하드닝(reviewer+security 수렴, reject 가드). hermetic 픽스처로 전 invariant 검증(실 디바이스/브라우저 불요). Must AC 15/15(AC-QAMESH11-001..010·012·013·014·015·016) + Should AC-011, 커버리지 89.7/93.4%, 라이브 `--approve` smoke=phase executed·verdict blocked(fail-closed 실증). GUI/mobile 행위 추출(code→flow)은 구조적 필드 diff 범위 밖 Evolution Idea, Appium 탐색(SPEC-QAMESH-009)·클라우드 디바이스랩(SPEC-QAMESH-010)은 reserved sibling. Completion Debt none.

- **모바일 로컬 실행엔진 — Maestro 스크립트 회귀 (SPEC-QAMESH-008)** (2026-06-14): planning-only였던 `mobile-readiness`를 실행 가능한 `mobile-scripted` 레인으로 종결한다(SPEC-QAMESH-006이 "future SPEC"으로 연기했던 실행 절반). `mobile.Assess`가 `ready`이면 `maestro-scripted` 팩을 `selected_adapters`/`selected_journeys`에 유지하고, 주입 가능한 `MobileDeviceRunner` seam(`mobile_lane`/`mobile_exec`/`mobile_runner`/`mobile_device`/`mobile_oracle`/`mobile_artifacts`)을 통해 기존 `runCommand` 단일 엔진으로 프로젝트-로컬 Maestro 플로우를 실행한다(중복 실행엔진 없음). 불투명 `device_ref`→런타임 핸들 해소는 프로세스 env로만 전달하고 published `device_ref`는 불투명 유지, 해소 실패는 `device_ref_unresolved`로 fail-closed; opt-in 관리형 모드는 `exec.LookPath`로 `maestro`/`adb`/`xcrun` 부재 감지(GNU `timeout` 래퍼 금지)·context 타임아웃 경계 부팅/설치를 수행하되 컴퓨티드 sha256이 `app_artifact_digest`와 일치할 때만 설치(불일치=`app_artifact_digest_mismatch`, 설치 0회). 오라클은 exit+선언 assertion으로 결정적 판정하고 `pass_fail_authority=="ai"`를 `validateMaestroPolicy`에서 거부한다(AI 권한 0). 증거는 `qamesh.evidence.v2`(surface `mobile`, 디바이스 메타, app digest, sanitized 로그, screenshot/video quarantine refs)로 발행하되 raw 미디어/서명 URL/raw 디바이스 id/비정제 경로는 `unsafe_mobile_artifact`로 최종 매니페스트 쓰기 전 차단한다. ⭐보안 HIGH 적출·봉합: 디바이스 핸들이 published `sanitized_log` stdout 본문으로 누출(maestro/adb가 `MAESTRO_DEVICE`를 echo, 게이트 regex가 `emulator-5554`·대시 UUID 미포착)→known-value `redactMobileHandle`(패턴 아닌 정확 치환, `WriteFinalManifest` 전)로 4포맷 독립 재검증. `HasAndroidSignals`/`HasIOSSignals` 감지와 리뷰 가능한 `maestro-scripted` 스타터 스캐폴드 추가. 전부 hermetic `fakeMobileDeviceRunner`로 검증(실 디바이스 불요), 실 device-exec seam은 의도적 미커버. AC-QAMESH8-001..010 + edge 012/013(Must 12/12), AC-011(Should). Appium 탐색(SPEC-QAMESH-009)·클라우드 디바이스랩(SPEC-QAMESH-010)은 sequenced sibling 로드맵.

- **SPEC 리뷰 파이프라인 정합성 보강 (SPEC-SPECREV-002)** (2026-06-12): `pkg/spec` provider 체크리스트 파서가 `N/A` 상태를 1급으로 파싱하고(`reChecklist` PASS|FAIL|N/A), self-verify가 빈 reason N/A를 fail-closed로 거부하며, review.md 렌더가 빈 reason N/A를 `reason missing` 마커로 구분 표기한다. inert였던 글로벌 `--loop` 플래그가 spec review 반복 한도 floor(5)로 실효 배선되고(`resolveSpecReviewMaxRevisions`), EARS 미인식 SHALL 라인이 `auto spec validate` warning으로 표면화되며, SPEC Load 실패가 "본문이 비어있습니다" 오진단 대신 원인 보존 메시지로 보고된다. S1~S13 oracle 회귀 잠금.

- **오케스트라·learn·worker 런타임 견고성 하드닝 (SPEC-ORCH-023)** (2026-06-12): cc21 완료 감지의 detector 에러 3중 묵살을 관측 가능(provider 로그 + ctx취소/I/O 구분 + completed=false 강제)으로 전환, learn 스토어 `UpdateReuseCount`/`Prune`의 무잠금 truncate-rewrite를 뮤텍스로 직렬화해 동시 Append 유실 race 봉인(-race oracle), 프로바이더 fast-fail/hook/prompt 패턴을 `ProviderConfig` 오버라이드로 선언화(기본값=기존 하드코딩, default-equivalence oracle), 디베이트/judge 프롬프트 참가자 출력을 라운드별 랜덤 sentinel(`AUTOPUS_PART_<hex>`) 펜스로 감싸 위조 구조 헤더 주입 무력화, reliability 영수증 영속화 실패 store당 1회 경고, unsigned 제어평면 진입 프로세스당 1회 경고(fail-open 정책 불변), surface tracker를 `~/.autopus/surfaces`(uid/0700 검증 + ref 형식 검증 + legacy read-only reap)로 하드닝.

- **플랫폼 어댑터 패리티 보강 (SPEC-PARITY-002)** (2026-06-12): Gemini/Antigravity 생성 규칙에 누락됐던 `deferred-tools`/`project-identity`/`spec-quality` 3종을 추가해 content/rules 14종 패리티를 달성하고, Gemini extended skill의 `.claude/skills/autopus/` 정규 참조를 네이티브 경로로 해소(generate/update 양 경로). `platform:` frontmatter 값을 어댑터 식별자로 정규화(`shell-portability` gemini→antigravity-cli)하고, source−exclusion 양방향 패리티 커버리지 게이트 테스트(`runCoverageGate` + synthetic probe)로 플랫폼 누락의 구조적 재발을 차단.

- **Hook-IPC headless multiprovider completion + pane orphan reaping (SPEC-ORCH-022)** (2026-06-11): Inside Claude Code (CLAUDECODE), `auto spec review` / `orchestra` now collect provider completion through the Stop-hook done-file IPC with no 0/N screen-scrape timeout, finishing SPEC-ORCH-022. The completion detector no longer gates `FileIPCDetector` behind the CC21 monitor feature flag (`resolveCompletionDetector`, `pkg/orchestra/cc21_monitor.go`): when a hook session is active it is selected first as a full-budget completion floor, so `Execute` blocks until the done file appears instead of letting a screen-poll fallback return early and race the deferred session-dir cleanup against the provider's Stop hook (the root cause of the done file landing in an already-removed directory and never being collected). `content/hooks/hook-claude-stop.sh` now writes the done signal unconditionally and guards `chmod`, so an empty assistant message can never suppress completion. Verified end-to-end in a trusted-ancestor cmux e2e (done file collected, session dir alive at Stop time, no screen-scrape fallback). Also adds killed-process pane orphan reaping (`pkg/orchestra/surface_tracker.go`): created cmux/tmux surfaces are tracked per owning orchestrator PID and reaped on the next run only when their owner process is no longer alive, so a SIGKILL/crash leak is cleaned up without ever closing a live concurrent run's panes (PID-liveness gated, with a conservative reap-later degrade on PID reuse).

- **QAMESH one-command full QA entrypoint and coverage/profile diagnostics** (2026-06-01): `auto qa full` now acts as the simple default for full project QA planning, with `--bootstrap` for safe starter generation and `--run` for explicit full gate execution. Meta workspace roots now return scored project candidates instead of writing root QA artifacts. New `auto qa coverage` summarizes latest run/release lane, journey, manifest, setup-gap, and domain-readiness coverage, and `auto qa profile check` compares Journey Pack capability requirements against `standalone/local/ci/prod` test profiles before execution. Domain-readiness starter catalogs now expand from project signals such as browser, auth, desktop, and build surfaces.

- **Interactive-pane orchestration as the default execution path, subscription-first (SPEC-ORCH-021)** (2026-05-30): The three structured orchestra entry points — `orchestra brainstorm`, structured `spec review`, and structured `orchestra run` — now default to the interactive cmux/tmux pane backend, with `-p` headless subprocess demoted to a best-effort fallback (most users run subscription sessions that only authenticate through a logged-in interactive CLI, not the `-p` API path). A real per-provider pane `ExecutionBackend` (`pkg/orchestra/pane_backend.go`, `pane_backend_collect.go`, `pane_fallback.go`) reuses the existing session-ready / `waitForCompletion` (monitor→poll, bounded) / screen-sanitize mechanisms without inventing a new detector, and degrades gracefully when completion hooks are absent. Backend selection is unified behind one shared `paneCapable(term, subprocessMode)` predicate (`pane_capable.go`) consumed by both the legacy `RunOrchestra` guard and `SelectBackend`, fixing F-001 where a non-nil `"plain"` terminal returned a fake pane backend. On pane failure the system attempts `-p` best-effort, records the executed backend in `ProviderResponse.ExecutedBackend`, and surfaces an actionable both-failed error (naming the subscription-vs-API reality and a recovery step) instead of a raw API error. Provider argv correctness: gemini subprocess delivers the prompt as the `--print` value (eliminating the `flag needs an argument: -print` crash) and drops `--print` in interactive pane mode; codex standardizes on `exec --sandbox workspace-write … --output-schema` (no deprecated `--full-auto`); and `review_gate.providers` now includes codex so it is no longer silently dropped from structured review. 16 requirements (REQ-001~016) / 22 Must acceptance scenarios (S1~S20). Verified with `go build ./...`, `go vet`, and `go test ./pkg/orchestra/... ./internal/cli/... ./pkg/config/...`.

- **Claude Opus 4.8 model adoption + ultra effort mapping fix** (2026-05-29): Default premium/ultra tier, cost pricing table, worker routing, and skill docs/templates now use `claude-opus-4-8` (pricing verified at $5/$25 input/output per MTok against official docs). Opus 4.7 pricing is retained as a still-available legacy model. Fixed `resolveUltraMode` hardcoding `opus-4-7` as the only `max`-effort branch, which silently demoted Opus 4.8 to `high` in ultra mode; 4.8 is now in the max branch with a regression test (TC3b). The harness remains `opus`/`sonnet` alias-based, so only model-ID literals changed; `probeOpus47`/`HasOpus47` are preserved as legacy 4.7-availability probes.

- **CodeOps ADK supervised delivery local contract (SPEC-CODEOPS-ADK-001)** (2026-05-25): `auto delivery` now exposes source-owned dry-run planning and strict phase-result envelope validation for PM-owned CodeOps delivery.
  - `pkg/delivery/**` — canonical workflow mode, provider modes, phase order, generated/runtime deny-list checks, dry-run plan schema, and `codeops.phase_result.v1` validation.
  - `internal/cli/delivery.go` + `internal/cli/root.go` — public `auto delivery plan|validate` namespace with JSON output and fail-closed validation errors.
  - Tests passed with `go test ./pkg/delivery ./internal/cli -run 'TestDelivery'`.

- **Codex `/goal` wrapper and native team profile support** (2026-05-25): Codex harness generation now enables `goals` alongside `multi_agent`, exposes `@auto goal` / `$auto goal` as a thin wrapper over Codex `get_goal` / `create_goal` / `update_goal` thread state, and treats `--team` as a native Codex multi-agent Lead/Builder/Guardian profile rather than a Claude Team API compatibility shim. Generated Codex/OpenCode router surfaces, AGENTS guidance, workflow skills, and regression tests now preserve goal handoff semantics without creating separate ADK-persisted goal state.

- **Workspace folder profile policy in memindex/setup guidance (SPEC-WORKSPACE-FOLDER-PROFILE-001)** (2026-05-21): `pkg/memindex` now mirrors workspace folder policy includes/excludes so human-managed project/spec docs remain indexable, `.autopus/inbox/**` remains candidate-only, sanitized learning rows remain projection-only, and generated/runtime/harness paths such as `.autopus/runtime/**`, `.autopus/qa/**`, `.autopus/context/signatures.md`, `.autopus/*-manifest.json`, `.autopus/plugins/**`, `.codex/**`, `.claude/**`, `.gemini/**`, `.opencode/**`, `.agents/plugins/**`, and `config.toml` are skipped with reason codes. Source-owned setup guidance/templates now describe ADK as an execution harness inside a Platform/Desktop-owned workspace folder profile, not the folder identity owner.

- **Visual Brief guidance for `auto idea` and `auto plan`** (2026-05-17): idea and planning guidance now ask agents to explain outcomes with an appropriate visual aid: Mermaid flowcharts for workflows/state, low-fi wireframes for UI/UX, or sequence/data-flow/command-flow sketches for CLI/API/backend work. Planner/spec-writer guidance preserves these visuals as explanation and planning context without promoting visual-only elements into requirements unless they map to the Outcome Lock or Must acceptance.

- **QAMESH readiness projection and repair handoff (SPEC-QAMESH-007)** (2026-05-16): `auto qa readiness` now validates QAMESH run/release indexes and redacted evidence manifests, rejects unsafe raw refs before rendering or prompt handoff, emits a generic `qamesh.readiness_projection.v1` model with lane status taxonomy, setup gaps, audit/evidence/feedback refs, and safe repair actions, and includes a non-Autopus fixture proving the projection is not product-bound.

- **Deep Interview clarification gate for `auto idea` (SPEC-ADK-IDEA-CLARIFY-001)** (2026-05-15): `auto idea` source guidance and Claude/Codex/Gemini/OpenCode templates now require a five-row `Clarification Ledger` before orchestra fan-out, select the single highest-gain unresolved question in interactive mode, keep `--auto` non-blocking with `assumed`/`deferred` rows, record external `deep-interview` provenance as untrusted evidence, and teach `auto plan --from-idea` / spec-writer guidance to map ledger rows into requirements, non-goals, risks, acceptance seeds, open questions, and reviewer focus.

- **QAMESH Journey Pack init flow** (2026-05-15): `auto qa init` now creates a project-local `.autopus/qa/journeys/desktop-gui-explore.yaml` starter when desktop GUI signals are detected, preserves existing packs, validates the generated pack before returning, and documents that generated Journey Packs require human review before execution.

### Changed

- **릴리스 게이트에 보안 워크플로 게이팅** (2026-06-12): `security.yml`(gitleaks+govulncheck)이 release 경로에 게이팅되지 않아 태그 푸시가 보안 검사를 우회할 수 있던 구멍을 `workflow_call` + `needs: [ci, security]`로 봉인.
- **300줄 경계 파일 선제 분할** (2026-06-12): `pkg/worker/compress/tool_pairs.go`(300)→types/prune 2파일, `pkg/qa/evidence/manifest.go`(300)→types 분리, `pkg/adapter/codex/codex_workflow_custom.go`(300)→bodies 분리. 전부 동작 불변(body byte-identical 검증).
- **테스트 커버리지 보강 80.7%→83.9% + CI 임계값 80→83 ratchet** (2026-06-12): 7개 레인 헤르메틱 테스트 보강(+약 1,250 covered 문장, 신규 테스트 70+파일·~7,900줄)으로 domainreadiness 51.7→96.0%, internal/cli 69.2→73.0%, content 84.8→94.8%, setup 85.6→89.7%, orchestra 86.4→88.2% 등 달성. CI 게이트는 실측(83.9%) 아래 0.9%p 여유의 83으로 ratchet. 85 목표 잔여 갭은 hermetic 한계(실 프로세스/PTY/임베디드 FS 에러 경로) — 인터페이스 주입 리팩토링이 선행돼야 하며 별도 작업으로 기록.

- **Project-scoped SQL migration numbering guidance** (2026-05-26): Source-owned database, executor, validator, pipeline, router, and worktree guidance now treats each owning repo's migration directory as a serialized numbering lane. New paired SQL migrations must use 6-digit zero-padded numbers, compute `max(existing)+1` inside the target directory only, keep same-stem up/down pairs, avoid parallel number reservation, and validate affected directories before deploy.

- **QA 대상 리포 자동 해석 및 workspace 문서화** (2026-05-23): `auto qa init`이 기본 실행에서 meta workspace를 감지하면 nested git repo의 Go/Node/Python/Rust/Playwright/desktop 신호를 점수화해 Journey Pack을 제품 리포에 생성합니다. `auto setup`/`auto sync` source guidance와 multi-repo 렌더링은 QA/Journey Pack 대상 리포, `auto qa init --project-dir <repo>` 명령, root `.autopus/qa/**` runtime/generated 경계를 명시하도록 갱신되었습니다.

- **`auto go` QAMESH scope budget** (2026-05-15): go-stage guidance now limits QAMESH execution to affected/fast/smoke lanes and defers full GUI/native/release matrices to explicit `auto qa ...` or `auto canary` runs.
- **QAMESH harness/project-local Journey Pack contract** (2026-05-15): `auto qa plan` and `auto qa explore --dry-run` now expose a `harness_contract` declaring ADK as the harness and project-local `.autopus/qa/journeys/**` as the owner of concrete Journey Packs. Desktop GUI signals now produce non-blocking `project_hints` on fast plans and explicit `setup_gaps` on `gui-explore` requests when the target project has not declared a GUI Journey Pack, while `gui-explore` no longer falls back to generic detected Node/Vitest/Playwright adapters.

### Fixed

- **Windows self-update GitHub API 403 진단 보강** (2026-06-18): `auto update --self`의 릴리스 확인 요청이 명시적인 GitHub REST API 헤더(`User-Agent`, `Accept`, API version)를 보내도록 수정하고, `AUTOPUS_GITHUB_TOKEN`/`GITHUB_TOKEN`/`GH_TOKEN` 기반 인증 요청을 지원한다. GitHub API가 403을 반환하면 응답 본문과 rate-limit reset 정보를 포함해 토큰 설정 후 재시도할 수 있도록 안내한다.

- **worktree gitfile 대상 update 실패** (2026-06-16): 연결 worktree처럼 `.git`이 디렉터리가 아니라 `gitdir:` 파일인 저장소에서 Codex/OpenCode fallback git hook 경로 `.git/hooks/*`를 transaction write/prune 대상으로 잡아 `lstat ... .git/hooks/pre-commit: not a directory`로 `auto update --workspace`가 실패하던 문제를 수정했다. native hook surface(`.codex/hooks.json`, OpenCode plugin)는 계속 갱신하되 root-local fallback git hook은 해당 형태에서 건너뛴다.

- **Claude Code Stop/SessionStart 훅 상대경로 실패** (2026-06-12): 설치된 settings.json의 훅 명령이 상대경로(`.claude/hooks/autopus/hook-claude-stop.sh`)라 훅 spawn cwd가 settings 루트와 다른 서브에이전트/하위 디렉토리 세션에서 매 Stop마다 "No such file or directory"로 실패했다(하루 27회 실측). 생성기(`pkg/content/hooks_completion.go`)가 `"${CLAUDE_PROJECT_DIR:-.}"/` 프리픽스로 앵커하도록 수정하고 회귀 테스트로 고정. 설치된 워크스페이스 복사본 7개는 동일 값으로 로컬 패치됨(다음 `auto update` 재생성과 일치).

- **Gemini SPEC review subprocess timeout backfill** (2026-06-04): Default `agy`/Gemini orchestra provider config now declares a 480s subprocess execution timeout, matching the structured SPEC review budget used by Claude, and in-memory orchestra config migration backfills existing `autopus.yaml` entries where `orchestra.providers.gemini.subprocess.timeout` was missing. This prevents Gemini review runs from falling back to the 240s global `orchestra.timeout_seconds` and failing at exactly 4 minutes.

- **OpenCode shared workflow skill metadata regression** (2026-05-23): `auto update` no longer lets extended `content/skills` entries overwrite `.agents/skills/auto-*` workflow skills, preventing empty `description` frontmatter such as `.agents/skills/auto-setup/SKILL.md` from being emitted and skipped by Codex/OpenCode skill loaders.

- **SPEC review issue #55 migration gap** (2026-05-20): `auto spec review` now applies orchestra provider migrations in-memory before building review providers, so existing configs with legacy Claude `--effort max` adopt `--effort high` and the 480s per-provider timeout during review. Legacy generated `context_max_lines: 500` is treated as unset for review execution so the adaptive 500/1500/3000-line context budget is not accidentally capped back to 500.

- **QAMESH profile capability resolution** (2026-05-16): `auto qa run` / `auto qa explore` now resolve required Journey Pack capabilities from the effective test profile, including project-local `autopus.yaml` profile additions. The local profile also advertises `auth-state`, and QAMESH runtime/cache/gui/feedback artifacts are ignored as generated local evidence.


## [v0.50.10] — 2026-05-20

### Added

- **Official Antigravity CLI harness surface** (2026-05-20): `antigravity-cli` now generates an Antigravity plugin-compatible `.agents/plugins/autopus/` surface with `plugin.json`, skills, rules, agents, and command mappings, while preserving the legacy `.gemini/**` compatibility surface. Generated `GEMINI.md` imports rules from the Antigravity plugin surface, and `.agents/hooks.json` uses official `PreToolUse`/`PostToolUse` hook structure with `run_command` matchers and JSON stdout wrappers.

### Fixed

- **Antigravity AGY worker invocation** (2026-05-20): worker and orchestra defaults now invoke local `agy` through supported non-interactive `--print` mode instead of obsolete Gemini CLI flags such as `--output-format`, `--resume`, and `--model`. Plain-text `agy --print` output is parsed as task results and multiline output is preserved.

## [v0.47.5] — 2026-05-12

### Added

- **Provider transport smoke diagnostics** (2026-05-12): `auto doctor --provider-smoke` now runs a bounded text transport smoke against configured spec-review providers and reports per-provider pass/warn/fail status in both terminal and JSON doctor output. The default `auto doctor` path keeps this probe skipped so routine diagnostics remain non-blocking.

- **Orphaned orchestra provider process detection** (2026-05-12): `auto doctor` now identifies orphaned headless provider commands from orchestra/spec-review runs and includes them in stale runtime process warnings and `--fix` cleanup.

- **Codex bundled browser plugin enablement** (2026-05-12): generated `.codex/config.toml` now enables `browser-use@openai-bundled` by default so frontend verification sessions can load the in-app Browser plugin without manual project setup. Codex validation now warns when that bundled browser plugin toggle is missing.

- **Executable canary CLI baseline (SPEC-CANARY-001)** (2026-05-10): `auto canary` is now a real Cobra subcommand in addition to generated workflow guidance.
  - `internal/cli/{canary,canary_helpers,canary_browser}.go` — dry-run JSON planning, root workspace build targets, `auto test run --scenario version`, `auto doctor`, URL endpoint/page checks, local frontend Playwright smoke, latest-result persistence, and PASS/WARN/FAIL summary output
  - `internal/cli/root.go` — public command registration
  - `internal/cli/canary_test.go` — dry-run JSON contract and fail-closed persistence error regression
  - `--watch` and `--compare` are accepted and reported in result metadata; active loop and commit snapshot diff remain follow-up hardening

- **Delegation Safety Rails (SPEC-ADK-SAFE-RAILS-001)** (2026-05-06): ADK-managed delegation, worktree, provider-timeout, reclaim, and hard-interrupt paths now emit bounded safety evidence instead of silently continuing.
  - `pkg/pipeline/{safety,runtime_safety,worktree_scheduler,reclaim,interrupt}.go` — shared `DegradedEvidence`, `DelegationContext`, depth-cap checks, workflow authenticity preflight, FIFO worktree slot scheduling, reclaim terminal states, and hard-interrupt evidence contracts
  - `pkg/pipeline/{engine,runner}.go` and `internal/cli/pipeline_run.go` — default subagent pipeline authenticity, delegation depth metadata, worktree slot cap decisions, and safety event collection are wired into pipeline execution
  - `pkg/orchestra/{failure_result,pipeline_execute,runner,types}.go` — failed-provider diagnostics now include timeout source, configured/elapsed duration, role, continuation status, failure class, remediation, and redacted previews
  - `pkg/worker/{worktree_safety,loop_audit,loop_exec,loop_runtime,loop_subprocess,pipeline,pipeline_phase}.go`, `pkg/worker/host/resolve.go`, `pkg/worker/parallel/semaphore.go`, and `pkg/worker/security/emergency.go` — required worktree isolation fails closed unless an explicit fallback override reason is present, worktree reclaim emits terminal audit states, and emergency stop records SIGTERM/SIGKILL evidence
  - `content/skills/{agent-pipeline,worktree-isolation}.md` and `templates/**` — source-owned Claude/Codex/Gemini/OpenCode guidance now requires `subagent_dispatch_count`, `degraded_mode`, delegation-depth metadata, worktree slot caps, and reclaim evidence
  - Acceptance coverage exercises depth-cap blocking, workflow authenticity blockers, FIFO slot scheduling, provider timeout evidence, worktree fallback refusal, reclaim sanitization, emergency stop evidence, and source-template safety wording

- **Structured Context Compression (SPEC-CONTEXT-COMPRESS-001)** (2026-05-06): phase handoff compression now preserves long-running agent context as a replayable compaction contract instead of a lossy short summary.
  - `pkg/worker/compress/{summarizer,compressor,events,pruner,tool_pairs,tool_payload}.go` — seven-section summaries (`Goal`, `Constraints`, `Progress`, `Decisions`, `Relevant Files`, `Next Steps`, `Critical Context`), summary continuity metadata, redacted-derived index eligibility, pair-aware tool call/result pruning, safe provider-payload omission, source-ref extraction, and fail-closed context-budget blockers
  - `pkg/pipeline/{engine,events}.go` and `pkg/worker/pipeline.go` — compaction events are recorded before the next phase/model handoff, and context-budget blockers abort instead of silently dropping constraints or decisions
  - `pkg/orchestra/context_compaction.go` — orchestra-side context summarization now reuses the structured compressor contract
  - Acceptance coverage now exercises schema preservation, tool-pair integrity across XML/fenced/JSON-style traces, repeated compaction continuity, redaction of secrets/local paths/provider payloads, event source-ref safety, and pipeline/worker blocker handling

- **FTS5 Decision/Quality Index (SPEC-AUTO-MEM-001)** (2026-05-06): `auto mem` now provides a local, rebuildable quality recall projection over human-managed project docs, SPEC docs, learning JSONL entries, and redacted QAMESH summaries.
  - `pkg/memindex/**` — SQLite FTS5 projection schema, source scanner, deterministic source hashes, redaction/source-root admission guards, QAMESH and learning importers, top-k search, stale/corrupt fail-closed handling, status output, and bounded prompt context rendering
  - `pkg/memindex/driver` — `modernc.org/sqlite` backed FTS5 startup probe before projection writes
  - `internal/cli/mem.go` and `internal/cli/root.go` — public `auto mem rebuild|search|context|status` command namespace with JSON envelopes
  - `internal/cli/init.go` — generated gitignore patterns now include `.autopus/runtime/` so projection files stay runtime-only
  - `pkg/worker/a2a/{heartbeat.go,heartbeat_test.go}` — resolved the stale `@AX:TODO` heartbeat branch-test note by adding non-ok response coverage and removing the annotation during sync lifecycle management

### Fixed

- **Spec review and orchestra provider failure convergence** (2026-05-12): provider-only review failures now stop the spec-review loop without burning all revision retries, empty provider output is classified separately from generic execution errors, pane stdin commands use valid pipeline grouping before `tee`, and provider timeout evidence now reports execution timeout provenance instead of pane startup timeout.

## [v0.44.0] — 2026-05-05

### Added

- **Adaptive SPEC review context limit + Provider Health labeling** (2026-05-04, [SPEC-SPECREV-001](.autopus/specs/SPEC-SPECREV-001/spec.md), issue [#55](https://github.com/Insajin/autopus-adk/issues/55)): multi-provider spec review now scales the citation context budget per SPEC and surfaces provider infrastructure failures as a structured verdict label so operators can distinguish content concerns from timeouts.
  - `pkg/spec/context_limit.go` — new `AdaptiveContextLimit(citedFileCount, ceiling)` mapping (`0~2 → 500`, `3~5 → 1500`, `6+ → 3000`); honors optional `autopus.yaml` ceiling (REQ-CTX-1, REQ-CTX-4)
  - `pkg/spec/metadata.go` — new `ParseReviewContextOverride` reads optional `review_context_lines` SPEC frontmatter override; rejects values ≤0 or >10000 with explicit error (REQ-CTX-2, REQ-CTX-3)
  - `internal/cli/spec_review_context.go` — new `resolveSpecReviewContextLimit` orchestrates cited count → adaptive map → frontmatter override → ceiling cap, emitting `SPEC review context: cited=N applied=M [override=frontmatter] [ceiling=K]` to stderr
  - `pkg/spec/provider_health.go` — new `BuildProviderStatuses`, `RenderProviderHealthSection`, `DegradedLabel`, `ShouldLabelDegraded`; classifies orchestra responses into success/timeout/error and renders `## Provider Health` table (REQ-VERD-1, REQ-VERD-2). Provider Note column is sanitized (control chars stripped, length capped at 200) so committed review.md never embeds raw provider stderr
  - `pkg/spec/merge.go` — new `MergeVerdictsWithDenomMode` adds optional `excludeFailed` denom mode plus AC-VERD-1 fix (dropped providers without supermajority → REVISE not silent PASS); existing `MergeVerdicts` delegates with `excludeFailed=false`
  - `pkg/spec/review_persist.go` — `formatReviewMd` now renders `## Provider Health` after the verdict line and appends `(degraded — N/M providers responded)` when failure ratio ≥ 50% (REQ-VERD-2/4)
  - `pkg/config/schema_spec.go` — new `ExcludeFailedFromDenom bool` yaml field (default false, backward-compatible) (REQ-VERD-3)
  - `internal/cli/spec_review_loop.go` — wires orchestra responses into `BuildProviderStatuses` and switches to denom-mode merge
  - **Behavior change**: `MergeVerdicts` now treats any single REVISE vote as REVISE even when the supermajority math would otherwise pass (AC-VERD-BACKCOMPAT). Existing `TestMergeVerdictsSupermajorityPass` was renamed to `TestMergeVerdicts_AnyReviseWins` to reflect this. External tooling that grepped `**Verdict**: PASS` should be updated to handle the new optional `(degraded — N/M …)` suffix.
  - **Follow-up hardening (2026-05-04)**:
    - `pkg/spec/provider_health.go::sanitizeNote` now uses rune-aware truncation (200 runes + ellipsis) instead of byte slicing, so multi-byte UTF-8 in provider stderr never lands as malformed runes in committed `review.md`.
    - `pkg/spec/metadata.go` split into 3 files (`metadata.go`, `metadata_status.go`, `metadata_frontmatter.go`) — each ≤100 lines, fully out of the 200-line warning band.
    - `internal/cli/spec_review_loop.go` now skips ParseVerdict for failed providers (`TimedOut || ExitCode != 0 || Error != ""`). A failed provider's partial stdout containing `VERDICT: REJECT` no longer triggers the REJECT short-circuit (S-005 hardening).
    - `pkg/orchestra/output_parser.go::ParseReviewer` accepts `PASS | FAIL | N/A` checklist statuses (was `PASS | FAIL`).
- **Checklist Summary section in review.md** (2026-05-04, SPEC-SPECREV-001 follow-up): `formatReviewMd` now renders a `## Checklist Summary` section between `## Provider Health` and `## Findings` whenever `ReviewResult.ProviderStatuses` carries checklist outcomes. The section follows the same column-aligned table pattern as Provider Health.
  - Section structure: heading `## Checklist Summary`, columns `| ID | Status | Provider | Reason |`, terminal totals line `Total: N (PASS: P, FAIL: F, N/A: A)`.
  - `pkg/spec/types.go` — new `ChecklistStatusNA ChecklistStatus = "N/A"` constant; `ChecklistOutcome.Reason` is now required for FAIL **and** N/A (see `content/rules/spec-quality.md` § "N/A Status Guidance" for usage).
  - `pkg/spec/checklist_render.go` [NEW] — `CountChecklistStatuses` (per-status totals) and `RenderChecklistSection` (markdown table, reason sanitization via shared `sanitizeNote`).
  - `internal/cli/spec_review_output.go::printChecklistSummary` now prints `체크리스트 결과: N건 (PASS: P, FAIL: F, N/A: A)` — the N/A count is a new field. Tooling that grepped the previous 2-tuple format must be updated.
  - `internal/cli/spec_self_verify.go` `auto spec self-verify --status` flag now accepts `PASS | FAIL | N/A` (was `PASS | FAIL`); error string is `expected PASS, FAIL, or N/A`.
  - `pkg/spec/selfverify.go::AppendSelfVerifyEntry` accepts `N/A` and writes it verbatim to `.self-verify.log` JSONL entries.
  - **External grep contract**: tools that consume `review.md` should expect either `## Provider Health` immediately followed by `## Findings`, or with `## Checklist Summary` interposed when checklist data is present. Section order is: verdict → Provider Health → Checklist Summary → Findings → Provider Responses.

### Changed

- **Spec review claude provider defaults relaxed for stability** (2026-05-04, issue [#55](https://github.com/Insajin/autopus-adk/issues/55)): default claude orchestra entry now uses `--effort high` (was `max`) and a per-provider subprocess timeout of 480s, exceeding the 240s global timeout to prevent the 4-minute cutoff observed on opus reasoning during multi-provider spec review.
  - `pkg/config/defaults.go` — new `ClaudeOrchestraTimeoutSeconds = 480` constant; claude provider entry sets `Subprocess.Timeout` and switches `--effort` to `high`
  - `pkg/config/defaults_test.go` — regression coverage for claude provider timeout and effort defaults
  - Existing installs are migrated in-memory when `auto spec review` resolves providers; `auto update` can still rewrite `autopus.yaml` to persist the new defaults.

## [v0.43.0] — 2026-05-01

### Changed

- **UX skills now include platform-neutral design-system reasoning** (2026-05-01): `frontend-skill` now performs a compact UX Intelligence pass before UI implementation, and `frontend-verify` / UX agents use the same matrix for visual verification across Claude, Codex, Gemini, and OpenCode surfaces.
  - `content/skills/{frontend-skill,frontend-verify}.md`, `content/agents/{frontend-specialist,ux-validator}.md` — design discovery matrix, UX Intelligence synthesis, viewport matrix, state/accessibility checks, and pattern/style mismatch detection
  - `templates/{codex,gemini}/**/{frontend-skill,frontend-verify,frontend-specialist,ux-validator}*` — regenerated Codex/Gemini surfaces from canonical content
  - `pkg/content/ux_skill_parity_test.go` — regression coverage that the UX Intelligence sections transform for Claude, Codex, Gemini, and OpenCode

- **DESIGN.md starter now participates in init/update** (2026-04-30): `auto init` creates a non-destructive starter `DESIGN.md`, and `auto update` backfills missing `design:` config plus the starter file for older harness installs.
  - `internal/cli/{init.go,update.go,design.go,update_preview.go}` — starter creation/preservation, update backfill, and `--plan` preview visibility
  - `pkg/config/loader.go` — top-level config key detection for safe migration decisions
  - `internal/cli/{init_test.go,update_test.go,update_preview_test.go}`, `pkg/config/defaults_design_test.go` — regression coverage for init, update, disabled design, and dry-run behavior

## [v0.42.1] — 2026-04-30

### Fixed

- **Orchestra degraded run diagnostics are now persisted** (2026-04-30): `auto orchestra brainstorm` and related successful-but-degraded runs now preserve structured failed-provider diagnostics in Markdown artifacts, terminal summaries, and sidecar JSON reports.
  - `internal/cli/{orchestra.go,orchestra_output.go,orchestra_failure_output.go}` — degraded success artifacts now include provider failure class, stderr/stdout previews, timeout provenance, remediation hints, and `degraded-*.json` sidecar reports
  - `pkg/orchestra/{runner.go,pipeline.go,pipeline_execute.go}` — partial provider failures now mark results as degraded and pass through shared failed-provider classification
  - `internal/cli/orchestra_timeout_test.go`, `pkg/orchestra/pipeline_execute_test.go` — regression coverage for degraded Markdown/JSON diagnostics and subprocess pipeline failure preservation

## [v0.42.0] — 2026-04-29

### Added

- **Semantic invariant acceptance gate hardening (SPEC-ACCGATE-002)** (2026-04-29): SPEC generation and implementation guidance now preserve original task semantic invariants through research inventory, oracle acceptance, behavioral tests, validator coverage, and observable subagent pipeline evidence.
  - `content/rules/spec-quality.md`, `content/agents/{spec-writer,tester,validator}.md` — `Q-COMP-05`, `Semantic Invariant Inventory`, oracle acceptance, and structural-only test rejection guidance
  - `content/skills/agent-pipeline.md`, `templates/{claude,codex,gemini}/**`, `pkg/adapter/opencode/opencode_test.go` — `subagent_dispatch_count`, dispatched-role evidence, degraded-mode blocker language, and cross-platform regression coverage
  - `templates/template_test.go` — source-of-truth template assertions for semantic-invariant and workflow-authenticity contracts

- **Project-local DESIGN.md context support (SPEC-DESIGN-001)** (2026-04-29): UI-sensitive ADK workflows can now discover safe local design context, inject compact `## Design Context` evidence into verify/review surfaces, and import external design references only through explicit sanitized generated artifacts.
  - `pkg/design/**`, `internal/cli/design.go` — safe path policy, source-of-truth frontmatter selection, deterministic summary trimming, UI file detection, public-HTTPS URL fetch guard, sanitizer, import artifact writer, and `auto design init/context/import`
  - `internal/cli/{verify.go,orchestra_helpers.go}`, `pkg/adapter/opencode/opencode_workflow_custom.go` — shared UI detector and design-context reporting/injection for `auto verify`, `auto orchestra review`, and OpenCode verify surfaces
  - `content/**`, `templates/**`, `README.md`, `docs/README.ko.md` — platform prompt parity and user docs for optional DESIGN.md, non-blocking skip semantics, read-only review checks, and generated-surface ownership

### Docs

- **Desktop runtime ownership boundary synced to desktop repo (SPEC-DESKTOP-014)** (2026-04-23): packaged `autopus-desktop-runtime` 의 source/build/release provenance 가 `autopus-desktop/runtime-helper/` 로 이동했음을 문서에 반영하고, ADK의 `connect` / `desktop` / `worker` 표면을 harness 또는 compatibility 범위로 재정의
  - `README.md`, `docs/README.ko.md` — desktop runtime source-of-truth 와 ADK compatibility boundary 안내 추가

## [v0.40.51] — 2026-04-25

### Changed

- **Plan workflow now requires complete feature coverage or sibling SPEC decomposition** (2026-04-25): `auto plan` 이 단일 스캐폴드 SPEC으로 멈추지 않도록 completion outcome, Feature Coverage Map, sibling SPEC 세트 분해 계약을 Codex/Claude/Gemini plan surface와 spec-writer/planner agent 지침에 반영
  - `content/agents/{planner.md,spec-writer.md}` — 사용자 요청의 최종 기능 결과를 먼저 정의하고 단일 SPEC 충분성 또는 sibling SPEC 세트를 판단하도록 기획/작성 절차 보강
  - `content/rules/spec-quality.md` — `Q-COMP-04` / `Q-COH-03` 품질 게이트를 추가해 스캐폴드-only SPEC과 vague future work를 self-verify/review 실패로 분류
  - `templates/{codex,gemini,claude}/...` — plan workflow prompt/router/skill surface에 primary/sibling SPEC 추출, Feature Coverage Map, 필수 follow-on SPEC 교차 참조 계약 추가

## [v0.40.45] — 2026-04-23

### Fixed

- **Orchestra multi-provider timeout semantics and config-backed provider resolution hardened** (2026-04-23): pane startup timeout과 실제 실행 timeout을 분리하고, `spec review --multi` 및 subprocess `orchestra run` 경로가 config/CLI timeout 우선순위를 일관되게 사용하도록 정리
  - `internal/cli/{orchestra.go,orchestra_brainstorm.go,orchestra_config.go,orchestra_file_cmds.go,orchestra_helpers.go,spec_review.go,spec_review_runtime.go,orchestra_run.go,orchestra_run_runtime.go}` — command timeout precedence, config-backed provider resolution, subprocess run timeout wiring 추가
  - `pkg/orchestra/{types.go,runner.go,pipeline.go,runner_timeout_config_test.go,pipeline_subprocess_test.go}` — `ExecutionTimeout` 분리, subprocess debater/judge request timeout 전달, 회귀 테스트 보강
  - `internal/cli/{orchestra_provider_timeout_test.go,spec_review_test.go,spec_review_result_ready_test.go,orchestra_run_test.go}` — CLI/config timeout precedence와 review/run wiring regression 추가

- **Debate prompt growth and pane round-2 readiness failures no longer silently drop providers** (2026-04-23): Round 2 rebuttal과 judge prompt에 공통 budget cap을 적용하고, prompt-ready가 되지 않은 pane은 명시적으로 skip/timed-out 처리해 긴 3-provider debate에서 Gemini 등 일부 provider가 조용히 탈락하는 경로를 줄임
  - `pkg/orchestra/{prompt_budget.go,debate.go,crosspolinate.go,interactive_debate_round.go}` — rebuttal/judge prompt budget cap, anonymized subprocess prompt cap, Round 2 prompt-ready guard 추가
  - `pkg/orchestra/{debate_test.go,crosspolinate_test.go,interactive_debate_test.go}` — long-output truncation, judge cap, prompt-ready skip 회귀 테스트 추가

## [v0.40.44] — 2026-04-23

### Added

- **Worker execution lane advertisement surfaced in runtime metadata** (2026-04-23): worker 런타임이 제공 가능한 execution lane 정보를 status/setup 경로에서 기계적으로 노출해 desktop / orchestration consumer가 lane-safe routing 가능 여부를 사전 판정할 수 있도록 확장
  - `pkg/worker/{loop.go,setup/status.go}`, `pkg/worker/a2a/{types.go,server_runtime.go}` — worker config/runtime payload에 `execution_lanes` metadata를 연결하고 server runtime surface에 반영
  - `pkg/worker/{setup/status_test.go,a2a/server_runtime_test.go}` — lane advertisement 회귀 테스트 추가

### Fixed

- **Provider capability fixtures and orchestra timeout expectations aligned with current runtime contracts** (2026-04-23): 최근 orchestration/runtime contract 변경 이후 흔들리던 테스트 기대값을 실제 provider capability / startup timeout 규칙에 맞춰 재정렬
  - `internal/cli/{doctor_json_platforms_test.go,orchestra_provider_timeout_test.go}` — installed CLI capability surface와 provider timeout 회귀 기대값 보정

- **Codex hooks empty categories now serialize as arrays instead of null** (2026-04-23): `.codex/hooks.json` 의 `SessionStart` / `Stop` 빈 카테고리가 `null`로 직렬화되어 Codex CLI가 `invalid type: null, expected a sequence`로 실패하던 문제를 복구
  - `pkg/adapter/codex/{codex_hooks.go,codex_internal_test.go}` — empty hook slice를 `[]`로 내보내는 marshal contract와 회귀 테스트 추가

## [v0.40.43] — 2026-04-23

### Added

- **Claude statusLine 선택 UX** (2026-04-23): 설치/업데이트 시 statusLine 동작을 명시적으로 선택할 수 있도록 CLI surface와 adapter wiring을 확장
  - `internal/cli/{init.go,statusline_mode.go,update.go,update_preview.go,update_preview_test.go,update_statusline_test.go}` — statusLine mode 선택, preview, 회귀 테스트 추가
  - `pkg/adapter/claude/{claude.go,claude_generate.go,claude_settings.go,claude_statusline.go,claude_hooks_test.go}` — 선택된 mode를 실제 Claude settings/statusline surface에 반영
  - `pkg/config/{runtime.go,schema.go}` — runtime 설정 스키마와 adapter 전달 경로 보강

### Fixed

- **기존 사용자 관리 Claude `statusLine` 설정 보존** (2026-04-23): workspace가 이미 사용자 정의 `statusLine`을 가지고 있을 때 하네스 업데이트가 이를 덮어쓰지 않고, Autopus statusline을 쓰는 경우에만 안전하게 갱신하도록 정리
  - `pkg/adapter/claude/{claude.go,claude_files.go,claude_prepare_files.go,claude_settings.go,claude_statusline.go}` — 기존 `statusLine` 감지/보존과 Autopus-managed 갱신 경계 추가
  - `pkg/adapter/claude/claude_hooks_test.go`, `internal/cli/update_statusline_test.go` — preserve/update 분기 회귀 테스트 추가

### Changed

- **Self-hosted generated/runtime artifact ignore 정리** (2026-04-23): self-hosting 과정에서 생기는 backup/context/docs/telemetry, split-mode `.opencode/skills`, demo/internal CLI 하위 `.autopus` 산출물이 작업트리를 오염시키지 않도록 ignore 규칙을 보강
  - `.gitignore` — self-host generated/runtime 경로를 release 이전 기본 ignore set에 포함

## [v0.40.42] — 2026-04-22

### Fixed

- **Spec review non-interactive verdict completion no longer waits for lingering provider processes** (2026-04-22): provider가 `VERDICT:`를 출력한 뒤 tail output 때문에 subprocess가 더 살아 있어도, review flow가 의미 있는 결과를 idle grace 이후 성공으로 수집하고 정리하도록 수정
  - `pkg/orchestra/{types.go,provider_runner.go,provider_result_ready.go,runner_timeout_test.go}` — semantic result-ready pattern/grace contract, non-interactive terminate monitor, regression test 추가
  - `internal/cli/{spec_review.go,spec_review_test.go}` — spec review provider에 `VERDICT:` completion hint를 주입하고 orchestration config 회귀 테스트를 보강

## [v0.40.41] — 2026-04-22

### Added

- **Skill registry + split surface compiler contract (SPEC-SKILLSURFACE-001)** (2026-04-22): 100+ skill / mixed Codex+OpenCode workspace 를 giant shared surface 없이 수용할 수 있도록 canonical catalog, split compiler mode, manifest diff/prune contract 를 도입
  - `pkg/content/{skill_catalog.go,skill_catalog_distribution.go,skill_catalog_policy.go,skill_catalog_test.go,skill_transformer_refs.go}` — canonical skill metadata, bundle/visibility/compile target, dependency extraction, `registered / compiled / visible` state 분리, registry-driven reference rewrite 추가
  - `pkg/config/{schema.go,schema_skill_compiler.go}` — `skills.compiler.mode`, explicit skill, OpenCode/Codex long-tail target validation 추가
  - `pkg/adapter/{manifest_diff.go,manifest_prune.go}`, `internal/cli/update_preview.go`, `internal/cli/update_preview_test.go` — emit/retain/prune preview, checksum diff, stale artifact prune contract 추가
  - `pkg/adapter/codex/*`, `pkg/adapter/opencode/*`, `README.md`, `docs/README.ko.md` — shared/core vs platform-local long-tail ownership split 과 사용자 문서를 split compiler model 에 맞게 정렬

## [v0.40.40] — 2026-04-21

### Added

- **Desktop sidecar contract metadata surfaced for supervision preflight (SPEC-DESKTOP-005)** (2026-04-21): desktop가 retained ADK source of truth를 strict parsing으로 소비할 수 있도록 runtime contract / sidecar protocol metadata를 worker status/session과 shared contract package에 고정
  - `pkg/worker/{setup/status.go,setup/desktop_session.go,sidecarcontract/contract.go}` — `runtime_contract_*`, `sidecar_protocol_*` metadata를 machine-readable bootstrap/session surface에 추가
  - `pkg/worker/host/sidecar.go` — same contract metadata를 sidecar runtime stream에 맞춰 정렬

### Changed

- **Desktop supervision approval correlation and launch parity (SPEC-DESKTOP-005)** (2026-04-21): `auto worker sidecar` 가 desktop launch nonce 플래그를 수용하고, approval request/response 경로가 `approval_id` / `trace_id` correlation metadata를 A2A → worker loop → sidecar NDJSON까지 유지하도록 정리
  - `internal/cli/worker_sidecar.go` — `--desktop-launch-nonce` 플래그를 sidecar entrypoint에 추가해 desktop supervision launch command parity를 맞춤
  - `pkg/worker/a2a/{types.go,server_approval.go,server_approval_test.go}` — approval payload/request-response에 correlation metadata를 추가하고 A2A round-trip 회귀 테스트를 보강
  - `pkg/worker/{loop.go,loop_runtime.go,loop_task.go,loop_approval_state.go,loop_approval_test.go,host_observer.go}` — pending approval state를 task별로 보존하고 response/resolution/task cleanup 시 correlation metadata를 유지
  - `pkg/worker/host/{sidecar.go,resolve_test.go}` — sidecar NDJSON approval payload에 `approval_id` / `trace_id`를 노출하고 unknown host event를 explicit degraded signal로 처리

### Fixed

- **Codex auto skill duplicate surface cleanup** (2026-04-21): generated plugin/local skill surface가 동시에 남을 때 중복 라우팅 흔적과 README drift가 발생하던 문제를 정리
  - `pkg/adapter/codex/{codex.go,codex_standard_skills.go,codex_surface_cleanup.go,codex_surface_test.go,codex_update_test.go}` — duplicate skill cleanup 경로와 회귀 테스트를 추가
  - `pkg/adapter/integration_test.go`, `README.md`, `docs/README.ko.md` — surface cleanup 동작과 사용자 문서를 현재 Codex contract에 맞춤

### Docs

- **SPEC-SETUP-003 planning/status sync** (2026-04-21): preview-first setup/connect truth-sync 이후 SPEC 문서를 구현 상태 기준으로 갱신
  - `.autopus/specs/SPEC-SETUP-003/{spec,plan,acceptance}.md` — 구현/검증 상태와 follow-up 범위를 실제 완료 기준에 맞춰 정리

## [v0.40.39] — 2026-04-21

### Added

- **Preview-first bootstrap planning and connect truth-sync (SPEC-SETUP-003)** (2026-04-21): `auto update` 와 `auto setup generate/update` 가 no-write preview를 먼저 계산하고, `auto connect` 는 deterministic verify surface와 실제 구현 기준 안내 문구를 제공하도록 정리
  - `internal/cli/{setup.go,preview_output.go,setup_preview.go,setup_preview_test.go,update.go,update_preview.go,update_config_preview.go,update_preview_test.go}` — `--plan`/`--preview`/`--dry-run` preview 출력, tracked/generated/runtime/config 분류, no-write regression test 추가
  - `pkg/config/loader.go`, `pkg/setup/{engine.go,engine_docs.go,meta.go,scenarios.go,sigmap_integration.go,types.go,change_plan.go,change_apply.go,change_plan_test.go,workspace_hints.go,sigmap_helpers_test.go}` — reusable change-plan 모델, stale preview revalidation, repo-aware workspace hint, preview/apply shared helpers 추가
  - `internal/cli/{connect.go,connect_status.go,connect_truth_sync_test.go}`, `README.md`, `docs/README.ko.md` — `auto connect status` surface와 onboarding wording truth-sync, README/help drift regression test 추가

- **Stable machine-readable CLI JSON envelopes (SPEC-CLIJSON-001)** (2026-04-21): phase-1 상태/진단 명령과 기존 JSON surface를 공통 envelope로 정렬해 CI, desktop, agent chaining이 text scraping 없이 재사용할 수 있도록 정리
  - `internal/cli/{output_json.go,doctor_json.go,doctor_json_platforms.go,doctor_json_checks.go,status_json.go,setup_json.go,telemetry_json.go,test_json.go,worker_status_json.go}` — shared envelope writer, redaction/home-path masking, command별 payload/check helper 추가
  - `internal/cli/{doctor.go,status.go,setup.go,telemetry.go,permission.go,test.go,worker_commands.go,root.go}` — `--json`/`--format json` rollout, warn/error payload contract, fatal JSON path cleanup 반영
  - `pkg/connect/headless_event.go`, `internal/cli/json_contract_test.go` — `connect --headless` NDJSON compatibility metadata와 contract/redaction/fatal-path regression test 추가

- **Multi-repo workspace detection and cross-repo setup rendering (SPEC-SETUP-002)** (2026-04-21): `auto setup` / `auto arch` 가 root+nested repo topology를 1급 모델로 인식하고 repo boundary/workflow/scenario 문서를 생성하도록 확장
  - `pkg/setup/{multirepo.go,multirepo_deps.go,multirepo_types.go,multirepo_render.go,scanner.go,types.go}` — `MultiRepoInfo` 모델, immediate-child repo discovery, Go/NPM cross-repo dependency mapping, aggregate scan wiring 추가
  - `pkg/setup/{renderer_arch.go,renderer_docs.go,scenarios.go}` — Workspace / Development Workflow / Repository Boundaries 섹션과 path-aware language-specific cross-repo scenario 생성 추가
  - `pkg/setup/{multirepo_test.go,multirepo_render_test.go,multirepo_scenarios_test.go}` — topology, rendering, scenario synthesis acceptance 회귀 테스트 추가

- **Desktop bootstrap session surface for the approval-only shell (SPEC-DESKTOP-004)** (2026-04-21): desktop handoff/session restore가 ADK source of truth를 재사용하도록 `auto worker session` 과 status readiness contract를 추가
  - `internal/cli/{worker_commands.go,worker_session.go}` — `worker session` command 등록, desktop-oriented machine-readable help/command boundary 정리
  - `pkg/worker/setup/{status.go,desktop_session.go}` — `credential_backend`, `secure_storage_ready`, `desktop_session_ready` 를 `worker status --json` 에 노출하고 fail-closed desktop session payload 구현
  - `pkg/worker/setup/desktop_session_test.go` — desktop bootstrap readiness/reason contract 회귀 테스트 추가

- **Orchestra reliability receipts, failure bundles, and run correlation (SPEC-ORCH-020)** (2026-04-21): pane/hook/detach orchestration에 provider preflight, prompt transport, collection receipt와 compact failure bundle contract를 추가
  - `pkg/orchestra/reliability_{receipt,preflight,bundle}.go`, `pkg/orchestra/{types.go,detach.go,job.go}` — schema v1, `run_id`, fallback mode, sanitized artifact, runtime artifact root/retention wiring 추가
  - `pkg/orchestra/{interactive_debate.go,interactive_debate_helpers.go,interactive_debate_round.go,interactive_collect.go}` — hook timeout structured event, partial collection receipt, degraded summary, remediation hint 연결
  - `internal/cli/{orchestra.go,orchestra_output.go}` — degraded 상태, run id, artifact dir를 CLI 결과물에 표면화
  - `pkg/orchestra/reliability_{core,collection}_test.go` — secret redaction, preflight receipt, retention, timeout bundle 회귀 테스트 추가

### Fixed

- **Worker status/session credential source mismatch** (2026-04-21): secure storage backend와 auth validity 판정이 command마다 달라질 수 있던 문제를 단일 credential snapshot 경로로 정리
  - `pkg/worker/setup/{credential_snapshot.go,credentials_store.go}` — keychain/encrypted/plaintext credential payload를 하나의 snapshot loader로 통합
  - `pkg/worker/setup/{auth_test.go,status_coverage_test.go,desktop_session_test.go}` — status/session이 같은 credential backend와 readiness를 반환하는지 회귀 검증 추가

- **pkg/orchestra full-suite timeout regression** (2026-04-21): reliability work 이후에도 `go test -timeout 120s ./pkg/orchestra`가 다시 통과하도록 interactive polling/backoff와 fixture sequencing을 결정적으로 정리
  - `pkg/orchestra/{completion_poll.go,interactive.go,interactive_collect.go,interactive_surface.go,surface_manager.go,interactive_debate_round.go}` — polling interval, retry/backoff, submit/empty-output wait를 짧고 결정적으로 조정
  - `pkg/orchestra/{pane_mock_test.go,interactive_pane_debate_test.go,interactive_surface_test.go,interactive_surface_round_test.go,interactive_edge_test.go,surface_manager_test.go,warm_pool_test.go,cc21_monitor_test.go}` — pane-aware mock sequencing과 stale/idle recovery fixture를 정리하고 runtime expectation을 현재 detector contract에 맞춤

## [v0.40.38] — 2026-04-21

### Added

- **Worker shared host assembly and machine-readable sidecar entrypoint (SPEC-DESKTOP-003)** (2026-04-20): desktop supervision이 launch logic를 fork하지 않도록 shared host runtime과 NDJSON sidecar surface를 추가
  - `internal/cli/worker_sidecar.go`, `internal/cli/worker_commands.go` — `auto worker sidecar` command 등록 및 machine-oriented help surface 추가
  - `pkg/worker/host/{errors.go,resolve.go,runtime.go,sidecar.go,resolve_test.go}` — typed host input, resolved runtime config, structured host errors, sidecar protocol/event contract 구현
  - `pkg/worker/host_observer.go`, `pkg/worker/{loop.go,loop_runtime.go,loop_task.go,loop_subprocess.go,loop_lifecycle.go,loop_approval_test.go}` — runtime/task/approval observer bridge와 degraded/progress/completion signal wiring 추가

### Changed

- **Legacy worker start path now reuses the shared host runtime** (2026-04-20): `auto worker start`가 duplicated assembly를 버리고 compatibility shim으로 축소되고, explicit credentials path override가 desktop sidecar용 실제 auth source로 동작
  - `internal/cli/worker_start.go`, `internal/cli/worker_start_test.go` — start command를 shared runtime shim으로 정리하고 기존 local resolver 테스트를 host package로 이동
  - `pkg/worker/setup/{apikey.go,status.go,credentials_override.go,apikey_coverage_test.go}` — `LoadAPIKeyFromPath`, `LoadAuthTokenFromPath`, path-backed CredentialStore, custom credentials path coverage 추가

### Fixed

- **Worker setup device auth now honors deadline boundaries** (2026-04-21): Windows에서 `auto worker setup` 승인 직후 polling deadline 경계에 걸리면 stale token 요청이 한 번 더 나가 backend의 `expired_token`을 그대로 surfacing하던 문제를 수정
  - `pkg/worker/setup/auth.go` — poll interval 대기를 context-aware `select`로 바꾸고 token exchange HTTP request에 context를 전달해 deadline 이후 추가 poll과 hanging request를 차단
  - `pkg/worker/setup/auth_device_test.go`, `pkg/worker/setup/auth_deadline_test.go` — 새 context-aware exchange signature 반영 및 deadline 경계 회귀 테스트 2건 추가

## [v0.40.37] — 2026-04-19

### Changed

- **Residual golangci-lint cleanup sweep across ADK** (2026-04-19): 남아 있던 `staticcheck`/`ineffassign`/test-style 경고를 일괄 정리해 현재 `golangci-lint run --max-issues-per-linter=0 --max-same-issues=0` 기준 0 issue 상태로 수렴
  - `.golangci.yml`, `internal/cli/**`, `pkg/orchestra/**`, `pkg/setup/**`, `pkg/worker/**` — 빈 에러 브랜치, 비효율 할당, 루프/append 패턴, 테스트 fixture/헬퍼 표현을 정리
  - `pkg/adapter/opencode/opencode_router_contract.go`, `pkg/content/agent_transformer_condense.go`, `internal/cli/issue_auto.go` — 더 이상 쓰이지 않는 보조 경로와 dead code를 제거
  - 광범위한 테스트/헬퍼 파일에서 lint 친화적 표현으로 정렬해 release gate를 통과하도록 회귀 범위를 동기화

## [v0.40.36] — 2026-04-19

### Fixed

- **Install bootstrap now separates install from init** (2026-04-19): installer가 `auto init`/`auto update`를 자동 실행하지 않고, 필수 도구만 점검한 뒤 `auto init`, `auto update --self`, `auto update`의 역할을 명시적으로 안내하도록 정리
  - `install.sh`, `install.ps1` — post-install 단계에서 required dependency만 자동 설치하고, 자동 project init/update 분기 제거
  - `internal/cli/doctor.go`, `internal/cli/doctor_fix.go` — `--required-only` 플래그와 required dependency filter 추가
  - `pkg/detect/detect.go` — `gh`를 필수 도구로 승격하고 Gemini CLI npm 패키지를 `@google/gemini-cli`로 정정
  - `README.md`, `docs/README.ko.md`, `internal/cli/doctor_fix_runtime_test.go`, `internal/cli/doctor_fix_test.go`, `pkg/detect/fullmode_deps_test.go` — 설치 가이드/회귀 테스트 동기화 및 테스트 파일 분할로 300-line limit 유지

- **E2E scenario runner backend submodule path correction** (2026-04-19): Backend build 시나리오가 `Autopus/`를 cwd로 잡아 존재하지 않는 `cmd/server` 경로를 참조하던 문제를 실제 backend 소스 경로인 `Autopus/backend/`로 정렬
  - `pkg/e2e/build.go`, `pkg/e2e/build_test.go` — default submodule map을 canary H2/H3 build cwd와 일치시키고 회귀 테스트 추가

- **Permission detection tests now use injected process-tree stubs** (2026-04-19): `--dangerously-skip-permissions`가 걸린 세션에서 `pkg/detect` 테스트가 실제 부모 프로세스 트리에 오염되던 문제를 제거
  - `pkg/detect/permission.go`, `pkg/detect/permission_test.go` — `checkProcessTreeFn` 주입 지점과 결정적 stub helper 추가

- **CC21 monitor runtime flake removed via Claude version injection hook** (2026-04-19): `claude --version` subprocess timeout으로 인해 `TestResolveCC21MonitorRuntime_Enabled`가 간헐적으로 실패하던 문제를 테스트 전용 version injector로 제거
  - `pkg/platform/claude.go`, `internal/cli/orchestra_cc21_test.go` — `claudeVersionFn`/`SetClaudeVersionForTest` 추가 및 monitor runtime 회귀 테스트 보강

## [v0.40.35] — 2026-04-19

### Fixed

- **Release workflow bootstrap ordering** (2026-04-19): `goreleaser-action@v7`가 `cosign`이 PATH에 있을 때 GoReleaser 다운로드 자체의 sigstore bundle을 추가 검증하는데, upstream bundle 검증 실패로 `v0.40.34` release workflow가 즉시 중단되던 문제를 우회
  - `.github/workflows/release.yaml` — action을 `install-only`로 먼저 실행해 checksum 검증만 수행하고, 이후 `cosign` 설치와 `goreleaser release --clean` 직접 실행으로 실제 checksum signing 단계만 유지하도록 순서 조정

## [v0.40.34] — 2026-04-19

### Added

- **Test Profile 기반 시나리오 요구조건 스킵** (2026-04-19): `auto test run`에 `--profile` capability 집합을 도입해 시나리오의 `Requires` 조건이 충족되지 않으면 FAIL 대신 SKIP으로 처리
  - `internal/cli/test.go`, `internal/cli/test_profile_test.go` — `--profile` 플래그, SKIP 집계, JSON 출력 회귀 테스트 추가
  - `pkg/config/test_profiles.go`, `pkg/config/test_profiles_test.go`, `pkg/config/schema.go` — profile별 capability 기본값 및 `autopus.yaml` 확장
  - `pkg/e2e/requires.go`, `pkg/e2e/scenario.go`, `pkg/e2e/scenario_requires_test.go` — `Requires` 파싱 및 capability mismatch 계산 로직 추가
  - `templates/shared/scenarios-*.md.tmpl` — 시나리오 템플릿에 `Requires` 필드 추가

### Fixed

- **SPEC review finding status breakdown summary** (2026-04-19): `auto spec review` 최종 요약이 단순 unique count 대신 `open/resolved/out_of_scope` 상태별 집계를 함께 출력하도록 개선해 운영자가 `review-findings.json`을 별도로 집계하지 않아도 열린 finding 수를 바로 확인 가능
  - `pkg/spec/findings_summary.go`, `pkg/spec/findings_test.go` — `ReviewFinding` slice를 상태별로 집계하는 `SummarizeFindings` / `FindingsSummary.Format` 로직과 회귀 테스트 추가
  - `internal/cli/spec_review.go` — 최종 CLI 요약을 status breakdown 표면으로 교체

- **Pipeline worktree remove canonical path fallback** (2026-04-19): macOS의 `/tmp` → `/private/tmp`, `/var` → `/private/var` symlink 환경에서 `git worktree remove`가 symlink path를 실제 worktree로 인식하지 못해 release gate의 `pkg/pipeline` 테스트가 실패하던 문제를 수정
  - `pkg/pipeline/worktree.go` — remove 시 원본 path와 canonical path를 순차 재시도하고, 실제 git worktree가 아닌 fallback 디렉터리는 안전하게 `os.RemoveAll`로 정리하도록 보강
  - `pkg/pipeline/worktree_internal_test.go` — symlink alias로 생성한 실제 worktree를 remove 하는 회귀 테스트 추가

- **SPEC 리뷰 체크리스트 런타임 주입 및 self-verify 기록 경로 복구 (SPEC-SPECWR-002)** (2026-04-19): `auto spec review`가 `content/rules/spec-quality.md`를 실제 런타임 프롬프트에 주입하고, `CHECKLIST:` 응답을 구조화 파싱하며, `auto spec self-verify`로 결정적 JSONL 기록을 남길 수 있도록 동기화.
  - `pkg/spec/checklist.go`, `pkg/spec/prompt.go` — embed 우선 + 디스크 fallback 체크리스트 로더, `## Quality Checklist` 주입, checklist response examples 추가
  - `pkg/spec/types.go`, `pkg/spec/reviewer.go`, `internal/cli/spec_review_loop.go`, `internal/cli/spec_review.go` — `ChecklistOutcome` 타입, `CHECKLIST:` 파싱, provider outcome 집계, 최종 요약 출력 연결
  - `pkg/spec/selfverify.go`, `internal/cli/spec.go`, `internal/cli/spec_self_verify.go`, `.gitignore` — `auto spec self-verify` 서브커맨드, 100라인 retention, `.self-verify.log` ignore 규칙 추가
  - `pkg/spec/checklist_test.go`, `pkg/spec/reviewer_checklist_test.go`, `pkg/spec/selfverify_test.go`, `internal/cli/spec_review_checklist_test.go`, `internal/cli/spec_self_verify_test.go` — checklist injection/parser/CLI/self-verify 회귀 테스트 추가

- **SPEC 리뷰 수렴성 재구축 (SPEC-REVFIX-001)** (2026-04-19): `auto spec review --multi`가 대부분의 SPEC에서 PASS에 도달하지 못하고 REVISE 루프를 소진한 뒤 circuit breaker로 종료되던 7개 복합 결함 제거.
  - **REQ-01 Supermajority verdict**: `MergeVerdicts`가 `spec.review_gate.verdict_threshold`(기본 0.67) 기준 supermajority를 적용. 1 REJECT 단독 override는 유지(security gate). `pkg/spec/reviewer.go`
  - **REQ-02 Revision 루프 내 재로드**: `runSpecReview`가 iteration마다 `spec.Load(specDir)` 재호출. 외부 수정이 다음 round에 반영됨. `internal/cli/spec_review_loop.go`
  - **REQ-03 다중 문서 주입**: `BuildReviewPrompt`가 plan.md / research.md / acceptance.md 본문을 별도 섹션으로 주입. `doc_context_max_lines`(기본 200)로 trim. `pkg/spec/prompt.go`
  - **REQ-04 Verdict 판정 기준 명문화**: 프롬프트에 `critical==0 && security==0 && major<=2 → PASS` 규칙 포함. `pass_criteria` override 지원.
  - **REQ-05 FINDING 포맷 강제 + empty RawContent guard**: structured FINDING few-shot(positive 2 + negative 1), `doc.RawContent == ""` 시 early error.
  - **REQ-06 DeduplicateFindings / MergeSupermajority 프로덕션 통합**: REVCONV-001이 구현했으나 호출되지 않던 dead code를 `runSpecReview` 경로에 연결. critical/security는 supermajority 우회.
  - **REQ-07 Finding ID 전역 유니크**: `parseDiscoverFindings`가 ID 비어있게 두고 `DeduplicateFindings`가 global `F-001..` 재발급. `ApplyScopeLock` 오동작 해결.
  - 신규: `pkg/spec/merge.go`, `pkg/config/schema_spec.go`, `internal/cli/spec_review_loop.go`, `pkg/spec/prompt_test.go`, `pkg/spec/reviewer_supermajority_test.go`, `internal/cli/spec_review_scaffold_test.go`
  - `autopus.yaml` 샘플에 `verdict_threshold`, `pass_criteria`, `doc_context_max_lines` 주석 예시 추가

### Changed

- **Claude Code 2.1 CC21 경로 연결 및 precedence 정렬 (SPEC-CC21-001)** (2026-04-19): effort frontmatter, TaskCreated hook, initial prompt 검사, monitor 기반 완료 감지를 source-of-truth와 CLI/runtime 경로에 연결
  - `internal/cli/effort*.go`, `internal/cli/check_initial_prompt*.go`, `internal/cli/orchestra_cc21.go`, `internal/cli/check_cc21.go`, `internal/cli/cc21_runtime.go` — CC21 전역 플래그, runtime precedence, check 명령, orchestra wiring 추가
  - `pkg/orchestra/cc21_monitor.go`, `pkg/platform/claude.go`, `pkg/platform/claude_test*.go` — Claude Code 2.1 capability 감지와 monitor contract 연결
  - `content/hooks/task-created-validate.sh`, `content/hooks/README.md`, `pkg/content/hooks.go`, `pkg/adapter/claude/claude_task_created_test.go` — TaskCreated generated default와 runtime override precedence 정렬
  - `content/skills/monitor-patterns.md`, `content/embed.go`, `content/skills/adaptive-quality.md`, `content/skills/idea.md`, `content/skills/agent-pipeline.md` — CC21 monitor/effort 규칙과 문서 표면 동기화
  - `pkg/adapter/claude/claude_generate.go`, `pkg/adapter/claude/claude_prepare_files.go`, `pkg/adapter/claude/claude_update.go` — Claude adapter 파일 생성/업데이트 경로를 300줄 제한에 맞게 분리 정리

- **Claude deferred-tools 선로딩 규칙 추가** (2026-04-18): Claude Code의 지연 로드 도구(`AskUserQuestion`, `TaskCreate`, `TeamCreate` 등)가 스키마 미로드 상태로 호출될 때 생기던 평문 downgrade / validation error를 줄이기 위해 전역 규칙을 추가
  - `content/rules/deferred-tools.md` — `/auto triage`, Gate 1 승인, `--team` 진입 시 `ToolSearch`로 스키마를 먼저 로드하도록 trigger point 규칙 추가

- **Claude Code Agent Teams + mode 파라미터 동기화** (2026-04-18): Agent Teams 공식 스펙(https://code.claude.com/docs/en/agent-teams)을 반영하고, Agent() 호출 파라미터 이름을 `permissionMode` → `mode` 로 통일. 플랫폼별 `--team` 플래그 동작 명시.
  - `content/skills/agent-pipeline.md`, `content/skills/worktree-isolation.md` — 본문 `Agent(... permissionMode=)` 10건 → `mode=`
  - `templates/codex/skills/agent-pipeline.md.tmpl`, `templates/codex/skills/worktree-isolation.md.tmpl`, `templates/gemini/skills/agent-pipeline/SKILL.md.tmpl`, `templates/gemini/skills/worktree-isolation/SKILL.md.tmpl` — 동일 변경 (각 4-6건)
  - `content/skills/agent-teams.md` — Prerequisites 섹션(v2.1.32+ 버전 요구) + Team Constraints 섹션(nested 금지, leader-only cleanup, 3-5명 권장, 영속 경로) 신설. Team Creation Pattern의 `Teammate()` → `Agent(team_name=..., name=...)` 공식 문법으로 교정
  - `templates/claude/commands/auto-router.md.tmpl` — Route B preflight 2단계(버전 + 환경변수) 추가, 에러 메시지 개선
  - `templates/codex/skills/agent-teams.md.tmpl` — 상단 ⚠️ Platform Note: Claude Code 전용 명시, Codex는 `spawn_agent` fallback
  - `templates/gemini/commands/auto-router.md.tmpl`, `templates/gemini/skills/agent-teams/SKILL.md.tmpl` — Platform Note 배너 + Route B 비활성화 + `--team` 경고 후 Route A fallback, 스테일 "Gemini CLI Agent Teams" 참조 제거
  - **Subagent frontmatter `permissionMode:` 필드는 공식 스펙이므로 그대로 유지** (Agent() 호출 파라미터와 별개 레이어)

### Docs

- **spec-writer 자체 품질 체크리스트 도입 문서 동기화 (SPEC-SPECWR-001)** (2026-04-19): `content/rules/spec-quality.md` 신규 체크리스트, `content/skills/spec-review.md`의 pre-review self-check, `content/agents/spec-writer.md`의 자체 검증 루프를 실제 산출물 기준으로 정렬하고 SPEC 문서를 completed 상태로 동기화
  - `content/rules/spec-quality.md`, `content/skills/spec-review.md`, `content/agents/spec-writer.md` — 체크리스트, pre-review self-check, 자체 검증 루프 source-of-truth 반영
  - `.autopus/specs/SPEC-SPECWR-001/{spec,plan,acceptance,research}.md` — completed 상태 동기화, validator/review 기준 정렬
  - 후속 보강: `research.md`의 `Self-Verify Summary` 관측 지점과 구조화된 `Open Issues` 스키마를 문서 규약으로 추가해 reviewer가 retry 경로를 문서 안에서 추적 가능하도록 보강

- **`/auto go --team` Route B 실행 절차 공백 수정** (2026-04-18): `--team` 플래그로 실행해도 core 4명 중 lead 1명만 spawn되어 멀티에이전트 협업이 작동하지 않던 문제를 수정. 실측 증거: `~/.claude/teams/spec-waitux-001/config.json` 의 members 배열에 team-lead 1명만 등록. 근본 원인: Route B 문서가 TeamCreate 호출 주체·시점, ToolSearch 선행 의존성, 4명 병렬 spawn 규칙, members 검증 게이트, phase별 SendMessage 디스패치를 명시하지 않음
  - `templates/claude/commands/auto-router.md.tmpl` — Route B에 **Team Orchestration Procedure (B1~B5)** 신설: ToolSearch → TeamCreate → 4명 병렬 Agent() spawn → `.members | length == 4` HARD GATE → SendMessage 오케스트레이션
  - `content/skills/agent-teams.md` — Lead 책임에서 "Creates the team" 문구 제거(teammates MUST NOT call TeamCreate), Team Creation Pattern을 top-level session 주체 + ToolSearch 선행 + verification gate 구조로 재작성
  - `templates/codex/skills/agent-teams.md.tmpl`, `templates/gemini/skills/agent-teams/SKILL.md.tmpl` — 플랫폼 비지원 명시를 유지한 채 Lead 문구와 코드 주석 정정

- **Route B 실측 smoke-test 기반 절차 정정** (2026-04-18): 1차 패치의 Route B 절차를 실제 `TeamCreate` + 3명 `Agent()` 호출로 smoke-test 한 결과, 공식 Claude Code Agent Teams API와 어긋난 4가지 세부 사항을 확인하고 정정. 실측 증거: `~/.claude/teams/team-probe-001/config.json` members=4 (team-lead + builder-1 + tester + guardian) 정상 생성 후 `SendMessage({type:"shutdown_request"})` ×3 + `TeamDelete()` 사이클 E2E 통과
  - **TeamCreate 파라미터명 정정**: `TeamCreate(name=...)` → `TeamCreate(team_name=..., agent_type="planner")` — 공식 스키마 파라미터는 `team_name` (기존 `name`은 오타)
  - **Lead 자동 등록 명시**: `TeamCreate`는 호출 시점에 메인 세션을 자동으로 `name: "team-lead"`, `agentType: <agent_type>`로 등록한다. Step B3은 **lead 제외 3명만 spawn**(builder-1 / tester / guardian)으로 축소 — lead Agent() 중복 spawn 방지
  - **SendMessage 주소 교정**: phase 오케스트레이션 매핑 표의 `to="lead"` → `to="team-lead"`. Phase 1 Planning은 메인 세션이 직접 담당하므로 SendMessage 불필요
  - **Step B6: Teardown 신설**: 구조화된 `{type:"shutdown_request"}`는 **per-teammate** 발송 필수 (broadcast `to:"*"`는 plain text 전용, structured payload rejected). `TeamDelete()`는 active members 남아 있으면 실패하므로 shutdown_request 후 `sleep 8` 대기 필수
  - 수정 파일: `templates/claude/commands/auto-router.md.tmpl`, `content/skills/agent-teams.md`, `templates/codex/skills/agent-teams.md.tmpl`, `templates/gemini/skills/agent-teams/SKILL.md.tmpl`

### Chore

- **SPEC review 산출물 ignore 정리** (2026-04-19): review 실행이 생성하는 `review.md`, `review-findings.json`을 runtime artifact로 간주하고 git 추적 대상에서 제외
  - `.gitignore` — `**/.autopus/specs/**/review.md`, `**/.autopus/specs/**/review-findings.json` 패턴 추가

## [v0.40.32] — 2026-04-17

### Changed

- **Claude Opus 4.7 Alignment**: 2026-04-16 Anthropic Opus 4.7 공식 출시에 맞춰 하네스 모델 ID/가격을 전면 동기화. 기존 cost estimator가 Opus 가격을 $15/$75로 과대 산정하던 오류도 함께 보정
  - `pkg/cost/pricing.go` — 모델 ID를 `claude-opus-4-7` / `claude-sonnet-4-6` / `claude-haiku-4-5`로 버전 명시, Opus 입력/출력 가격을 공식가 $5/$25로, Haiku를 $1/$5로 정정 (이전 $15/$75, $0.80/$4)
  - `pkg/cost/pricing_test.go`, `pkg/cost/estimator_test.go`, `pkg/cost/estimator_extra_test.go` — 모델명 assertion과 실제 달러 기대값(ultra/executor 4k 토큰 시 $0.04 등) 재계산
  - `pkg/worker/routing/config.go`, `pkg/worker/routing/{config,router}_test.go`, `pkg/worker/routing_integration_test.go` — Complex tier를 `claude-opus-4-7`로 승격
  - `pkg/config/defaults.go`, `autopus.yaml`, `configs/autopus.yaml` — Full 모드 기본 router tier `premium` / `ultra` 를 Opus 4.7로 갱신
  - `demo/simulate-claude.sh` — welcome banner 모델 표기를 `claude-opus-4-7`로 교체

### Docs

- **using-autopus Router Tier 예시 동기화**: `auto init` 이 생성하는 `configs/autopus.yaml` 기본값이 이미 `claude-opus-4-7` / `claude-sonnet-4-6` 버전 명시형인데, 가이드 문서의 예시 블록은 unversioned alias 로 남아 있어 사용자 혼란을 유발하던 불일치 제거
  - `content/skills/using-autopus.md`, `templates/codex/skills/using-autopus.md.tmpl`, `templates/gemini/skills/using-autopus/SKILL.md.tmpl` — router.tiers 예시 블록 통일

## [v0.40.29] — 2026-04-16

### Fixed

- **Codex Auto-Go Completion Handoff Gate Recovery**: Codex `@auto go ... --auto --loop` 가 구현/검증 요약만 남기고 종료하지 않도록 completion handoff contract를 source-of-truth와 회귀 테스트에 고정
  - `templates/codex/skills/auto-go.md.tmpl`, `templates/codex/prompts/auto-go.md.tmpl` — `Completion Handoff Gates` 와 `Final Output Contract` 를 추가해 `current_gate`, `phase_4_review_verdict`, `next_required_step`, `next_command`, `auto_progression_state` 가 비면 success-style completion summary로 닫지 못하게 보강
  - `pkg/adapter/codex/codex_surface_test.go`, `pkg/adapter/codex/codex_prompts_test.go` — generated Codex skill/prompt surface가 workflow lifecycle 뒤에 next-step handoff contract를 유지하는지 회귀 테스트 추가

## [v0.40.28] — 2026-04-16

### Fixed

- **Legacy SPEC Status Sync Recovery**: `auto spec review` 가 PASS 후 `approved` 상태를 새 scaffold SPEC뿐 아니라 기존 legacy SPEC 형식에도 안전하게 반영하도록 메타데이터 파서와 상태 갱신 경로를 복구
  - `pkg/spec/metadata.go` — `# SPEC: ...` + `**SPEC-ID**:` / `**Status**:` legacy metadata를 읽도록 보강하고, frontmatter 탐지를 문서 상단으로 제한해 본문 `---` 구분선을 잘못된 frontmatter로 오인하지 않도록 수정
  - `pkg/spec/metadata_test.go` — legacy ID/status 파싱, legacy status rewrite, 본문 separator 보호 회귀 테스트 추가

- **Status Dashboard Legacy Title Recovery**: `status` 대시보드가 legacy `# SPEC: ...` 헤더를 쓰는 SPEC에서도 ID, 상태, 제목을 다시 함께 표시하도록 회귀를 보강
  - `internal/cli/status_legacy_test.go` — `# SPEC: ...` + `**SPEC-ID**:` 형식의 legacy SPEC가 대시보드에서 제목과 상태를 유지하는지 검증

## [v0.40.27] — 2026-04-16

### Fixed

- **Auto Sync Completion Gate Recovery**: Codex `auto sync` 가 더 이상 컨텍스트/주석/커밋 게이트를 빠뜨린 채 완료를 선언하지 않도록 completion discipline을 source-of-truth와 테스트에 고정
  - `templates/codex/skills/auto-sync.md.tmpl`, `templates/codex/prompts/auto-sync.md.tmpl` — `Context Load`, `SPEC Path Resolution`, `@AX Lifecycle Management`, `Lore commit hash 또는 blocked reason`, `2-Phase Commit decision` 을 `Completion Gates` 로 승격하고, 암묵적 subagent 제한 시 사용자 opt-in 또는 `--solo` 확인을 먼저 요구하도록 보강
  - `pkg/adapter/codex/codex_prompts_test.go`, `pkg/adapter/codex/codex_surface_test.go` — generated Codex prompt/skill surface가 `@AX: no-op`, `commit hash`, completion gate 문구를 유지하는지 회귀 테스트 추가

- **OpenCode Runtime Wording Parity**: OpenCode generated `auto sync` skill에 Codex 전용 런타임 문구가 새지 않도록 변환기와 회귀 테스트를 보강
  - `pkg/adapter/opencode/opencode_util.go` — `task(...)` 문맥에서 `Codex 런타임 정책` 잔여 문구를 `OpenCode 런타임 정책` 으로 정규화
  - `pkg/adapter/opencode/opencode_test.go`, `pkg/adapter/opencode/opencode_sync_gate_test.go` — shared `.agents/skills/auto-sync/SKILL.md` 에 completion gate와 OpenCode wording parity가 유지되는지 검증

## [v0.40.26] — 2026-04-16

### Fixed

- **Workspace Policy Context Propagation**: `auto setup` 이 루트 저장소 역할과 nested repo 경계, generated/runtime 추적 정책을 별도 `workspace.md` 문서로 기록하고 이후 라우터가 공통 컨텍스트로 다시 읽도록 정렬
  - `templates/codex/skills/auto-setup.md.tmpl`, `templates/codex/prompts/auto-setup.md.tmpl` — `workspace.md` 를 `.autopus/project/` 핵심 산출물로 승격하고 meta workspace / source-of-truth / generated-runtime 경로 기록 규약 추가
  - `templates/codex/skills/auto-go.md.tmpl`, `templates/codex/prompts/auto-go.md.tmpl`, `templates/codex/skills/auto-sync.md.tmpl`, `templates/codex/prompts/auto-sync.md.tmpl` — 구현/동기화 단계가 `.autopus/project/workspace.md` 를 공통 프로젝트 컨텍스트로 로드하도록 보강
  - `pkg/adapter/codex/codex_context_docs.go`, `pkg/adapter/codex/codex_skill_render.go`, `pkg/adapter/opencode/opencode_router_contract.go`, `pkg/adapter/opencode/opencode_util.go`, `templates/claude/commands/auto-router.md.tmpl` — Codex prompt/plugin router, OpenCode shared router/alias command, Claude router가 모두 동일한 workspace policy context load 및 canonical router hand-off 계약을 따르도록 정렬
  - `pkg/adapter/codex/codex_workspace_context_test.go`, `pkg/adapter/opencode/opencode_workspace_context_test.go`, `pkg/adapter/claude/claude_workspace_context_test.go` — `workspace.md` 전파 회귀 테스트를 추가해 플랫폼별 contract drift를 다시 통과하지 못하게 보강

## [v0.40.25] — 2026-04-16

### Fixed

- **Codex Router Prompt Contract Recovery**: Codex `@auto` 메인 prompt surface가 workflow skill 쪽에만 있던 브랜딩/실행 계약을 prompt에도 동일하게 주입하고, 대형 프로젝트 문서가 잘리지 않도록 기본 project doc budget을 상향
  - `pkg/adapter/codex/codex_prompts.go`, `pkg/adapter/codex/codex_skill_render.go` — generated `.codex/prompts/auto*.md` 에 canonical branding block과 `Router Execution Contract` 를 주입
  - `templates/codex/config.toml.tmpl`, `pkg/adapter/codex/codex_lifecycle.go` — `project_doc_max_bytes` 기본값을 `262144` 로 상향하고, router prompt / config drift를 `validate` 에서 탐지하도록 보강
  - `pkg/adapter/codex/codex_*_test.go` — branding, router contract, Context7 rule, doc budget 회귀 테스트 추가

- **Context7 Web Fallback Contract Recovery**: 외부 라이브러리 문서 조회 규칙이 이제 `Context7 MCP 우선 → 실패 시 web search fallback` 계약을 공통 rule, pipeline skill, Codex/OpenCode generated surface 전반에서 일관되게 유지
  - `content/rules/context7-docs.md`, `content/skills/agent-pipeline.md`, `pkg/adapter/codex/codex_extended_skill_rewrites_agents.go` — Context7 실패 시 official docs / release notes / API reference 중심 web fallback 절차를 문서화
  - `pkg/content/skill_transformer_replace.go` — non-Claude platform surface에서 `mcp__context7__*` references를 단순 `WebSearch` 치환이 아니라 Context7-first / web-fallback 의미가 보존되는 안내로 변환
  - `pkg/adapter/opencode/opencode_lifecycle.go`, `pkg/adapter/opencode/opencode_test.go`, `pkg/content/*test.go` — OpenCode/Codex validate와 content transformer 회귀 테스트로 fallback 계약 누락을 다시 통과하지 못하게 보강

## [v0.40.24] — 2026-04-16

### Fixed

- **Acceptance Gate Lifecycle Recovery**: `spec validate` 와 pipeline validate/review 경로가 더 이상 `acceptance.md` 를 무시하지 않고, scaffold 기본 시나리오 형식도 실제 Gherkin 파서와 일치하도록 복구
  - `pkg/spec/template.go`, `pkg/spec/gherkin_parser.go` — `spec.Load()` 가 `acceptance.md` 를 함께 로드해 `AcceptanceCriteria` 를 채우고, `### Scenario 1:` / `### Edge Case 1:` scaffold 헤더를 파싱하도록 정렬
  - `pkg/pipeline/phase_prompt.go`, `pkg/spec/template_test.go`, `pkg/pipeline/phase_prompt_test.go`, `internal/cli/cli_extra_test.go` — `test_scaffold` / `implement` / `validate` / `review` 프롬프트에 acceptance context를 주입하고, scaffolded SPEC validate 회귀를 추가

- **Codex Shared Skill Branding Recovery**: Codex 에서 `@auto` 브랜드 배너가 간헐적으로 사라지던 문제를, 실제 우선 선택되던 shared `.agents/skills/` 경로에도 canonical branding block을 주입하도록 보강
  - `pkg/adapter/opencode/opencode_util.go`, `pkg/adapter/opencode/opencode_skills.go`, `pkg/adapter/opencode/opencode_workflow_custom.go` — OpenCode가 소유하는 shared skill surface에도 `## Autopus Branding` 과 canonical banner injection을 적용
  - `pkg/adapter/opencode/opencode_test.go` — generated `.agents/skills/auto*.md` 가 branding header를 유지하는지 회귀 테스트 추가

## [v0.40.20] — 2026-04-15

### Fixed

- **OpenCode Router SPEC Path Resolution Contract Recovery**: OpenCode `auto` command/skill 생성물이 shared router contract의 `SPEC Path Resolution` 섹션을 다시 포함하고, OpenCode 표면에 Codex 전용 wording이 새지 않도록 정렬
  - `pkg/adapter/opencode/opencode_router_contract.go`, `pkg/adapter/opencode/opencode_commands.go`, `pkg/adapter/opencode/opencode_skills.go` — Claude canonical router에서 SPEC path resolution block을 추출해 OpenCode `auto` surfaces에 재주입하고, `TARGET_MODULE` / `WORKING_DIR` / `Available SPECs` 계약을 복원
  - `pkg/adapter/opencode/opencode_test.go` — 생성된 `.opencode/commands/auto.md` 와 `.agents/skills/auto/SKILL.md` 가 `SPEC Path Resolution` 을 유지하고 Codex wording leak이 없는지 회귀 테스트 추가

- **Workspace-Root Submodule SPEC Resolution Regression Coverage**: workspace root에서 실행되는 OpenCode SPEC 워크플로우가 `Autopus/.autopus/specs/...` 같은 실제 서브모듈 SPEC를 놓치지 않도록 회귀 케이스를 보강
  - `pkg/spec/resolve_test.go` — `SPEC-OPCOCK-001` 이 workspace root 기준으로 `Autopus` 서브모듈에서 정확히 resolve 되는지 검증

## [v0.40.18] — 2026-04-14

### Fixed

- **Codex `@auto` Branding Injection**: Codex local plugin skill surface가 router/prompt에는 있던 문어 배너 지시를 실제 `@auto` plugin workflow skill에도 동일하게 주입하도록 정렬
  - `pkg/adapter/codex/codex_skill_render.go`, `pkg/adapter/codex/codex_workflow_custom.go` — router skill과 workflow/custom workflow skill 생성 경로 모두에 canonical Autopus branding block을 삽입
  - `pkg/adapter/codex/codex_surface_test.go` — `.agents` / `.autopus/plugins` Codex skill surfaces가 branding header를 유지하는지 회귀 테스트 추가

## [v0.40.17] — 2026-04-14

### Added

- **OpenCode Strategic Skill Canonical Sources**: OpenCode가 더 이상 Claude 전용 산출물에 의존하지 않도록 `product-discovery`, `competitive-analysis`, `metrics`를 canonical `content/skills/`에 추가
  - `content/skills/product-discovery.md`, `content/skills/competitive-analysis.md`, `content/skills/metrics.md` — platform-agnostic source로 승격하여 OpenCode `.agents/skills/`에도 동일하게 배포되도록 정렬

### Fixed

- **Codex Workflow and Rule Parity Recovery**: Codex 하네스가 Claude Code 기준 workflow surface와 규칙 패키징을 다시 충족하도록 정렬
  - `pkg/adapter/codex/codex_workflow_specs.go`, `pkg/adapter/codex/codex_workflow_custom.go`, `pkg/adapter/codex/codex_prompts.go`, `templates/codex/prompts/auto.md.tmpl` — `@auto` router와 workflow generation이 `status`, `map`, `why`, `verify`, `secure`, `test`, `dev`, `doctor`를 포함한 전체 helper flow surface를 생성하도록 복구
  - `pkg/adapter/codex/codex_rules.go`, `pkg/adapter/codex/codex_skill_render.go`, `pkg/adapter/codex/codex_skill_template_mappings.go`, `pkg/adapter/codex/codex_standard_skills.go` — Codex rule/skill rendering이 stub `@import` 대신 canonical content와 Codex-native semantics를 사용하고 `branding`, `project-identity` rule parity를 회복
  - `pkg/adapter/codex/codex_*_test.go`, `pkg/adapter/parity_test.go`, `pkg/adapter/integration_test.go` — prompt/rule count와 cross-platform parity 회귀 테스트를 추가해 workflow 누락과 규칙 드리프트를 다시 통과하지 못하게 보강

- **OpenCode Helper Flow Surface Recovery**: OpenCode router와 command surface가 `setup` 외 helper flow도 노출하고, Codex prompt 단일 의존 없이 OpenCode 전용 contract를 사용하도록 정리
  - `pkg/adapter/opencode/opencode_specs.go`, `pkg/adapter/opencode/opencode_router_contract.go`, `pkg/adapter/opencode/opencode_workflow_custom.go` — `status`, `map`, `why`, `verify`, `secure`, `test`, `dev`, `doctor` helper flow inventory와 custom skill/command body 추가
  - `pkg/adapter/opencode/opencode_commands.go`, `pkg/adapter/opencode/opencode_skills.go` — router/command generation이 OpenCode-native helper semantics와 상세 스킬 목록을 사용하도록 갱신

- **OpenCode Plugin Wiring Diagnostics**: hook plugin이 파일만 생성되고 `opencode.json`에는 연결되지 않던 결손을 수정하고, registration 누락을 validation에서 탐지하도록 보강
  - `pkg/adapter/opencode/opencode_config.go`, `pkg/adapter/opencode/opencode.go`, `pkg/adapter/opencode/opencode_lifecycle.go`, `pkg/adapter/opencode/opencode_util.go` — managed plugin 경로를 기본 등록하고 plugin array parsing/validation을 보강
  - `pkg/adapter/opencode/opencode_runtime_test.go`, `pkg/adapter/opencode/opencode_test.go` — helper flow surface, plugin registration, strategic skill generation 회귀 테스트 추가

- **Queued Task Deadline Guard**: 이미 만료된 worker task가 semaphore 슬롯을 선점하거나 subprocess를 시작하지 않도록 acquire 단계의 cancellation 우선순위를 보강
  - `pkg/worker/parallel/semaphore.go`, `pkg/worker/loop_runtime_fix_test.go` — 만료된 context는 즉시 거절하고 queued-task expiry 회귀 테스트 기대를 다시 만족하도록 정렬
  - `pkg/adapter/integration_test.go` — Codex prompt surface 확장에 맞춰 E2E prompt count 기대치를 갱신

- **Worker MCP Startup Compatibility**: Codex가 worker MCP 서버를 startup 단계에서 타입 오류 없이 수용하도록 초기 lifecycle, tool schema, resource 응답 형식을 최신 MCP 계약에 가깝게 정렬
  - `pkg/worker/mcpserver/server.go`, `pkg/worker/mcpserver/server_test.go` — `initialize` protocol negotiation, `tools/list` schema metadata, `tools/call` structured result envelope, `resources/templates/list`, `resources/read` contents wrapper 추가
  - `pkg/worker/mcpserver/resources.go`, `pkg/worker/mcpserver/resources_test.go` — resource title/template metadata를 추가해 execution URI template discovery를 노출
  - `templates/codex/config.toml.tmpl` — Codex generated config가 `autopus` MCP를 다시 기본 등록해도 startup validation을 통과하도록 정렬

## [v0.40.13] — 2026-04-14

### Fixed

- **OpenCode Workflow Surface Alignment**: OpenCode가 `auto` workflow를 얇은 prompt entrypoint가 아니라 실제 skill 템플릿과 맞는 표면으로 생성하도록 정렬
  - `pkg/adapter/opencode/opencode_specs.go`, `pkg/adapter/opencode/opencode_skills.go` — workflow별 prompt와 skill source를 분리하고, `auto`는 thin router / 하위 workflow는 실제 skill 템플릿으로 생성되도록 조정
  - `pkg/adapter/opencode/opencode_util.go` — OpenCode `task(...)` / command entrypoint semantics에 맞는 body normalization과 예제 치환 보강
  - `pkg/adapter/opencode/opencode_test.go` — workflow skill / command surface 회귀 테스트 추가

- **Codex Router Thin-Skill Stabilization**: Codex router skill이 더 이상 Claude router rewrite에 의존하지 않고 Codex thin router semantics로 생성되도록 정리
  - `pkg/adapter/codex/codex_standard_skills.go`, `pkg/adapter/codex/codex_skill_render.go`, `pkg/adapter/codex/codex_plugin_manifest.go` — router rendering과 plugin metadata를 분리하고 300-line limit를 만족하도록 파일 분할
  - `pkg/adapter/codex/codex_test.go` — `.agents/.autopus/.codex` 전 surface 회귀 테스트 추가

- **Gemini Canary Workflow Parity**: Gemini `canary` command가 참조하던 `auto-canary` skill 누락을 보완해 command-skill 정합성을 복구
  - `templates/gemini/skills/auto-canary/SKILL.md.tmpl` — Gemini 전용 `auto-canary` skill 추가
  - `pkg/adapter/gemini/gemini_test.go` — workflow command와 대응 skill 생성 정합성 회귀 테스트 추가

## [v0.40.12] — 2026-04-14

### Fixed

- **`auto update` New Platform Detection**: 바이너리 업데이트 후 새로 설치한 OpenCode 같은 supported CLI가 기존 프로젝트의 `auto update` 경로에서 자동 반영되지 않던 문제 수정
  - `internal/cli/update.go`, `internal/cli/init_helpers.go` — `update`가 현재 설치된 supported platform을 다시 감지해 `autopus.yaml`에 누락된 플랫폼을 추가하고, 같은 실행에서 해당 하네스를 생성하도록 정렬
  - `internal/cli/update_test.go` — 기존 `claude-code` 프로젝트에서 `opencode` 설치 후 `auto update`가 `opencode.json`과 `.opencode/` 하네스를 생성하는 회귀 테스트 추가

## [v0.40.11] — 2026-04-14

### Fixed

- **Worker Queue Timeout Separation**: worker 실행 대기와 provider 세마포어 대기를 분리해, 혼잡 상황에서도 queue starvation과 잘못된 타임아웃 해석이 줄어들도록 정리
  - `pkg/worker/loop.go`, `pkg/worker/loop_exec.go`, `pkg/worker/loop_test.go` — worker loop가 queue wait / execution timeout을 구분해 처리하고 직렬화 경로를 더 명확히 검증하도록 보강
  - `internal/cli/worker_start.go`, `internal/cli/worker_start_test.go` — worker start 경로가 새 timeout semantics와 직렬화 보강을 반영하도록 조정

- **Codex Worker Concurrency Stabilization**: Codex worker 동시 실행 시 output artifact와 setup 경로가 더 안정적으로 유지되도록 보강
  - `internal/cli/worker_setup_wizard.go`, `internal/cli/worker_setup_wizard_test.go` — setup wizard가 최신 worker concurrency 흐름과 일치하도록 조정

## [v0.40.10] — 2026-04-14

### Added

- **OpenCode Native Harness Generation**: `auto init/update`가 이제 OpenCode를 정식 하네스 설치 플랫폼으로 지원하여 `.opencode/` 네이티브 산출물과 `.agents/skills/` 표준 스킬을 함께 생성
  - `pkg/adapter/opencode/*` — OpenCode 어댑터를 stub에서 실제 generate/update/validate/clean 구현으로 확장하고 `AGENTS.md`, `opencode.json`, `.opencode/rules/`, `.opencode/agents/`, `.opencode/commands/`, `.opencode/plugins/`를 생성
  - `internal/cli/init_helpers.go`, `internal/cli/update.go`, `internal/cli/doctor.go`, `internal/cli/platform.go`, `internal/cli/init.go` — OpenCode를 init/update/doctor/platform add-remove 및 gitignore 경로에 연결
  - `pkg/adapter/opencode/opencode_test.go`, `pkg/content/opencode_transform_test.go` — OpenCode 산출물 생성, 설정 병합, CLI 연결, 변환 규칙 회귀 테스트 추가

### Fixed

- **OpenCode Content Mapping**: Claude 중심 helper 문서와 agent source가 OpenCode native surface에 맞게 치환되도록 정렬
  - `pkg/content/skill_transformer.go`, `pkg/content/skill_transformer_replace.go`, `pkg/content/agent_transformer_opencode.go` — `.claude/*` 경로를 `.opencode/*` / `.agents/skills/*`로 치환하고, subagent/tool references를 OpenCode `task`, `question`, `todowrite` 중심 semantics로 재해석

### Fixed

- **JWT-Only Worker / No-Bridge Cleanup**: worker setup, connect wizard, runtime lifecycle가 더 이상 bridge source provisioning이나 bridge-based file sync를 전제로 하지 않도록 정리
  - `internal/cli/worker_setup_wizard.go`, `internal/cli/connect.go`, `internal/cli/worker_start.go` — setup/connect가 JWT-only auth 및 authenticated provider 우선 선택으로 정렬되고 bridge source 자동 생성 제거
  - `pkg/worker/loop.go`, `pkg/worker/loop_lifecycle.go`, `pkg/worker/setup/config.go` — runtime이 legacy bridge sync source를 더 이상 사용하지 않고 local knowledge search만 유지하도록 조정
  - `pkg/e2e/build.go`, `README.md` — user-facing build/docs 표면에서 deprecated bridge target 설명 제거

## [v0.40.5] — 2026-04-13

### Fixed

- **Worker Launch Readiness Alignment**: worker setup이 knowledge source provisioning, worktree isolation, runtime launch 경로를 실제 실행 계약과 맞추도록 정리
  - `internal/cli/worker_setup_wizard.go`, `internal/cli/worker_start.go`, `pkg/worker/loop_lifecycle.go` — setup wizard에서 받은 knowledge/worktree 설정이 런칭 직전 lifecycle과 source provisioning에 실제 연결되도록 보강
  - `pkg/worker/setup/config.go`, `pkg/worker/setup/config_test.go` — worker config가 knowledge source 및 isolation 필드를 안정적으로 유지하도록 회귀 보강

- **Knowledge Sync / MCP Path Contract Repair**: knowledge sync와 MCP 검색 경로가 현재 서버 계약 및 테스트 기대와 다시 일치
  - `pkg/worker/knowledge/syncer.go`, `pkg/worker/knowledge/syncer_test.go` — knowledge sync 입력/출력 경로와 에러 처리 흐름을 서버 계약 기준으로 복구
  - `pkg/worker/mcpserver/tools.go`, `pkg/worker/mcpserver/tools_test.go` — MCP search tooling이 sync된 knowledge location을 기준으로 검색하도록 정렬

- **Claude Worker Session Resume Recovery**: Claude worker 재개 경로가 현재 런타임/테스트 기대와 맞게 복구
  - `pkg/worker/adapter/claude.go` — resumed Claude worker session wiring을 현재 adapter contract에 맞게 조정

## [v0.40.4] — 2026-04-13

### Fixed

- **Codex Team Mode Semantics**: Codex `--team` 문서와 생성 스킬이 이제 Claude Team API가 아니라 하네스가 생성한 `.codex/agents/*` 역할 정의를 사용하는 멀티에이전트 오케스트레이션으로 정렬
  - `pkg/adapter/codex/codex_extended_skill_rewrites.go` — `agent-teams` / `agent-pipeline` Codex rewrite가 harness-defined agents와 `spawn_agent(...)` coordination을 기준으로 설명되도록 갱신
  - `templates/codex/skills/agent-teams.md.tmpl`, `templates/codex/skills/auto-go.md.tmpl`, `templates/codex/prompts/auto-go.md.tmpl` — generated Codex docs now explain `--team` as `.codex/agents/` role orchestration and `--multi` as extra review/orchestra reinforcement

- **`--multi` Runtime Activation**: 루트 전역 플래그 `--multi`가 더 이상 단순 노출에 그치지 않고 SPEC review / pipeline run에서 실제 멀티 프로바이더 리뷰 흐름을 확장
  - `internal/cli/spec_review.go` — `--multi` 시 review provider set을 review gate + orchestra config + default providers로 확장하고, 설치된 provider가 2개 미만이면 명확히 실패
  - `internal/cli/pipeline_run.go` — `auto pipeline run --multi` 완료 후 실제 `runSpecReview(...)`를 호출해 다중 프로바이더 검증을 수행
  - `internal/cli/spec_review_test.go`, `internal/cli/pipeline_run_test.go`, `pkg/adapter/codex/codex_coverage_test.go` — provider expansion 및 Codex multi/team semantics regression coverage 추가

## [v0.40.3] — 2026-04-13

### Fixed

- **Codex Harness Hook Drift**: Codex 훅 생성이 더 이상 깨진 템플릿 명령에 의존하지 않고, 실제 훅 생성 로직과 같은 소스에서 `.codex/hooks.json`을 만들도록 정리
  - `pkg/adapter/codex/codex_hooks.go` — Codex hook rendering now marshals `pkg/content/hooks.go` output directly, so `PreToolUse`/`PostToolUse` stay aligned with real CLI support
  - `pkg/adapter/codex/codex_internal_test.go`, `pkg/adapter/codex/codex_coverage_test.go` — invalid `SessionStart`/`Stop` expectations 제거, unsupported `auto check --status`, `auto session save`, `auto check --lore --quiet` 회귀 방지

- **Lore Guidance Alignment**: Lore 문서와 생성 스킬이 현재 프로토콜과 실제 검사 범위를 기준으로 정리
  - `content/rules/lore-commit.md`, `content/skills/lore-commit.md` — legacy `Why/Decision/Alternatives` 중심 설명을 `Constraint` 계열 프로토콜과 `auto check --lore` / `auto lore validate` 실제 역할 기준으로 갱신
  - `templates/codex/skills/lore-commit.md.tmpl`, `templates/gemini/skills/lore-commit/SKILL.md.tmpl` — 생성되는 Codex/Gemini Lore 스킬도 동일한 프로토콜로 정렬

## [v0.40.2] — 2026-04-13

### Fixed

- **Release Workflow Action Drift**: GitHub Release workflow의 deprecated Node 20 / floating version 경고를 줄이기 위해 action 버전과 GoReleaser 버전 범위를 최신 기준으로 정리
  - `.github/workflows/release.yaml` — `actions/checkout@v6`, `actions/setup-go@v6`, `goreleaser/goreleaser-action@v7` 로 갱신
  - `.github/workflows/release.yaml` — GoReleaser 실행 버전을 `latest` 대신 `~> v2`로 고정해 릴리즈 시 경고를 제거
  - `.github/workflows/release.yaml` — 더 이상 필요 없는 `FORCE_JAVASCRIPT_ACTIONS_TO_NODE24` 환경 변수 제거

## [v0.40.1] — 2026-04-13

### Fixed

- **Codex Harness Flag Parity**: Codex `@auto` router와 하위 스킬이 Claude 전용 가정을 덜어내고 Codex 실행 모델에 맞게 정규화됨
  - `pkg/adapter/codex/codex_standard_skills.go` — `AskUserQuestion`, `TeamCreate`, `SendMessage`, legacy `/auto` 예시를 Codex의 `spawn_agent(...)`, `send_input(...)`, plain-text 확인 흐름으로 재해석
  - `templates/codex/skills/auto-*.md.tmpl`, `templates/codex/prompts/auto-*.md.tmpl` — `--team`, `--loop`, `--auto`, `--quality`, `--continue` 등 핵심 플래그 의미와 `@auto ...` 표기를 보강
  - `templates/codex/skills/auto-canary.md.tmpl` — `auto-canary`를 prompt fallback이 아닌 전용 skill 템플릿 기반으로 생성

- **Codex Helper Skill Rewrite Layer**: 깊은 helper 문서가 더 이상 Claude Code Team/permission/worktree 전제를 직접 요구하지 않도록 Codex 전용 body rewrite 추가
  - `pkg/adapter/codex/codex_extended_skill_rewrites.go` — `agent-teams`, `agent-pipeline`, `worktree-isolation`, `subagent-dev`, `prd` 문서를 Codex orchestration semantics로 재작성
  - `pkg/adapter/codex/codex_extended_skills.go`, `codex_skills.go`, `codex_prompts.go`, `codex_agents.go` — helper path 및 invocation 정규화를 생성 파이프라인 전반에 적용
  - `pkg/adapter/codex/codex_coverage_test.go` — Codex 전용 rewrite 회귀 테스트 추가

## [v0.40.0] — 2026-04-13

### Added

- **Codex Standard Skills + Local Plugin Bootstrap**: Codex 최신 표준에 맞춰 repo skill 및 local plugin 진입점을 자동 생성
  - `pkg/adapter/codex/codex_standard_skills.go` — `.agents/skills/*` 표준 스킬과 `.autopus/plugins/auto` 로컬 플러그인 번들 생성
  - `pkg/adapter/codex/codex.go` — Codex generate/update 시 `.agents/skills`, `.agents/plugins`, `.autopus/plugins/auto` 출력 경로 생성
  - `pkg/adapter/codex/codex_lifecycle.go` — validate/clean이 `.agents/skills/*`, `.agents/plugins/marketplace.json`, `.autopus/plugins/auto`를 인식하도록 확장
  - `pkg/adapter/codex/codex_skills.go` — AGENTS.md에 Agent Skills / Plugin Marketplace 경로 노출
  - `internal/cli/init.go` — Codex 다음 단계 안내를 `$auto ...` / `@auto ...` 기준으로 갱신하고 `.agents/plugins/`를 gitignore에 추가
  - `pkg/adapter/codex/codex_test.go`, `pkg/adapter/integration_test.go`, `pkg/adapter/parity_test.go`, `internal/cli/*_test.go` — 표준 스킬/플러그인 생성 회귀 테스트 추가

- **Codex Invocation Normalization**: Codex generated skill examples and chaining messages now prefer `@auto plan`, `@auto go`, `@auto idea` syntax while preserving `$auto ...` fallback
  - generated Codex skills normalize legacy `/auto` and `@auto-foo` references into Codex-compatible `@auto foo` forms

- **Codex Brainstorm / Multi-Provider Parity**: `auto idea` workflow is now exposed through Codex standard entrypoints without dropping multi-provider discussion or flag-based chaining
  - generated `auto-idea` Codex skills preserve `--strategy`, `--providers`, `--auto` and `@auto plan --from-idea ...` chaining semantics

### Added

- **Gemini CLI Harness Parity**: Gemini CLI 어댑터에 Claude Code 및 Codex 수준의 기능 패리티 구현
  - `/auto` 라우터 명령어 지원 (`auto-router.md.tmpl`)
  - 상태 업데이트를 위한 `statusline.sh` 복사 로직 추가
  - 테스트 코드에 Gemini 템플릿 포함 및 검증 추가

### Fixed

- **macOS Self-Update Crash (zsh: killed)**: `auto update --self` 실행 시 macOS 커널 보호(SIGKILL) 및 Linux ETXTBSY 에러 우회
  - 실행 중인 바이너리를 덮어쓰지 않고 `.old`로 이동(Rename) 후 새 바이너리로 교체하도록 `replacer.go` 수정
  - Cross-device 링크 시 fallback (io.Copy) 로직 추가


- **Init Platform Auto-Detection**: `auto init` without `--platforms` now scans PATH for supported installed coding CLIs and installs all detected supported platforms
  - `internal/cli/init.go` — default platform selection now delegates to PATH-based detection when `--platforms` is omitted
  - `internal/cli/init_helpers.go` — `detectDefaultPlatforms()` filters detected CLIs to ADK-supported init targets (`claude-code`, `codex`, `gemini-cli`) with Claude fallback
  - `internal/cli/init_test.go` — auto-detect and no-CLI fallback regression tests
  - `pkg/detect/detect.go` — orchestra provider detection now tracks `codex` instead of stale `opencode`
  - `pkg/detect/detect_test.go` — provider detection expectations updated to Codex
  - `README.md`, `docs/README.ko.md` — docs aligned to 3 auto-generated platforms and supported-CLI wording

- **Worker 프로세스 안정화** (SPEC-WKPROC-001):
  - `pkg/worker/pidlock/` — PID lock 패키지 (advisory flock, stale detection, auto-reclaim)
  - `pkg/worker/reaper/` — Zombie 프로세스 reaper (30초 주기, Unix Wait4, build-tag 분리)
  - `pkg/worker/mcpserver/sse.go` — MCP SSE transport (/mcp/sse 엔드포인트)
  - `pkg/worker/mcpserver/config.go` — MCP config 구조체 + JSON 검증
  - `pkg/worker/mcpserver/server.go` — NewMCPServerFromConfig, StartSSE 메서드
  - `pkg/worker/loop.go` — Start/Close에 PID lock 획득/해제 통합
  - `pkg/worker/loop_lifecycle.go` — startServices에 reaper goroutine 추가
  - `pkg/worker/daemon/launchd.go` — ProcessType=Background, ThrottleInterval=10
  - `pkg/worker/daemon/systemd.go` — StandardOutput/StandardError 로그 경로
  - `internal/cli/worker_commands.go` — worker status에 PID 표시

## [v0.37.0] — 2026-04-07

### Added

- **Pipeline-Learn Auto Wiring** (SPEC-LEARNWIRE-002): 파이프라인 gate 실패 시 자동 학습 기록
  - `pkg/learn/store.go` — AppendAtomic 동시성 안전 메서드 (sync.Mutex)
  - `pkg/pipeline/learn_hook.go` — nil-safe hook wrapper 4개 (gate fail, coverage gap, review issue, executor error) + 출력 파싱
  - `pkg/pipeline/runner.go` — SequentialRunner/ParallelRunner에 learn hook 와이어링 (R2-R6, R9)
  - `pkg/pipeline/phase.go` — DefaultPhases()에 GateValidation/GateReview 할당 (R10)
  - `pkg/pipeline/engine.go` — EngineConfig.RunConfig 필드 추가
  - `internal/cli/pipeline_run.go` — .autopus/learnings/ 조건부 Store 초기화 (D4)

- **SPEC Review Convergence** (SPEC-REVCONV-001): 2-Phase Scoped Review로 REVISE 루프 수렴성 보장
  - `pkg/spec/types.go` — FindingStatus, FindingCategory, ReviewMode 타입, ReviewFinding 확장 (ID/Status/Category/ScopeRef/EscapeHatch)
  - `pkg/spec/prompt.go` — Mode-aware BuildReviewPrompt (discover: open-ended, verify: checklist + FINDING_STATUS 스키마)
  - `pkg/spec/reviewer.go` — ParseVerdict 확장 (priorFindings 기반 scope filtering), ShouldTripCircuitBreaker, MergeFindingStatuses (supermajority merge)
  - `pkg/spec/review_persist.go` — PersistReview 분리 (reviewer.go 300줄 리밋 준수)
  - `pkg/spec/findings.go` — review-findings.json 영속화, ScopeRef 정규화, ApplyScopeLock, DeduplicateFindings
  - `pkg/spec/static_analysis.go` — golangci-lint JSON 파싱, RunStaticAnalysis graceful skip, MergeStaticWithLLMFindings dedup
  - `internal/cli/spec_review.go` — REVISE 루프 (discover→verify 전환, max_revisions, circuit breaker, static analysis 통합)
  - 테스트 커버리지 93.7% (convergence_test, findings_test, static_analysis_test, coverage_gap_test, coverage_merge_test)

- **resolvePlatform Unit Tests** (SPEC-AXQUAL-001): PATH 의존 플랫폼 감지 로직 단위 테스트 추가
  - `internal/cli/pipeline_run_test.go` — `TestResolvePlatform` table-driven 테스트 (explicit platform, PATH 탐색 우선순위, 빈 PATH 폴백)
  - `internal/cli/pipeline_run.go` — `@AX:TODO` 태그 제거, `@AX:NOTE` 추가
  - `internal/cli/agent_create.go`, `skill_create.go` — 템플릿 TODO 마커에 `@AX:EXCLUDE` 문서화

- **ADK Worker Approval Flow** (SPEC-ADKWA-001): Backend MCP → A2A WebSocket → Worker TUI 승인 플로우 구현
  - `pkg/worker/a2a/types.go` — `MethodApproval`, `MethodApprovalResponse` 상수, `ApprovalRequestParams`, `ApprovalResponseParams` 타입 정의
  - `pkg/worker/a2a/server.go` — `ApprovalCallback` 콜백 필드, `handleApproval` 핸들러 (input-required 상태 전환)
  - `pkg/worker/a2a/server_approval.go` — `SendApprovalResponse` (tasks/approvalResponse JSON-RPC 전송, working 상태 복원)
  - `pkg/worker/tui/model.go` — `OnApprovalDecision` / `OnViewDiff` 콜백, a/d/s/v 키 바인딩
  - `pkg/worker/loop.go` — WorkerLoop A2A 콜백 → TUI program 브릿지 와이어링

- **Multi-Platform Harness Integration** (SPEC-MULTIPLATFORM-001): Codex/Gemini 어댑터를 Claude Code 수준 하네스 패리티로 확장
  - Codex: 커스텀 프롬프트 (`codex_prompts.go`), 에이전트 정의 (`codex_agents.go`), 훅 설정 (`codex_hooks.go`), MCP/권한 설정 (`codex_settings.go`), 규칙 인라인 (`codex_rules.go`), 전체 스킬 변환 (`codex_skills.go`), 라이프사이클/마커 관리 (`codex_lifecycle.go`, `codex_marker.go`)
  - Gemini: 커스텀 커맨드 (`gemini_commands.go`), 에이전트 정의 (`gemini_agents.go`), 훅/설정 통합 (`gemini_hooks.go`, `gemini_settings.go`), 규칙+@import (`gemini_rules.go`), 전체 스킬 변환 (`gemini_skills.go`), 라이프사이클/마커 관리 (`gemini_lifecycle.go`, `gemini_marker.go`)
  - Shared: 크로스 플랫폼 템플릿 헬퍼 (`pkg/template/helpers.go` — TruncateToBytes, MapPermission, SkillList), 공유 테스트 유틸 (`pkg/adapter/testutil_test.go`)
  - Templates: `templates/codex/` (agents, prompts, skills, hooks.json.tmpl, config.toml.tmpl), `templates/gemini/` (commands, rules, settings, skills)

- **Permission Detect** (SPEC-PERM-001): `auto permission detect` 서브커맨드 및 agent-pipeline 동적 권한 상승
  - `pkg/detect/permission.go` — DetectPermissionMode: 부모 프로세스 트리에서 `--dangerously-skip-permissions` 감지, 환경변수 오버라이드, fail-safe 반환
  - `pkg/detect/permission_test.go` — 환경변수 오버라이드, invalid 값 폴백, 프로세스 검사 실패 시 safe 반환 테스트
  - `internal/cli/permission.go` — `auto permission detect` Cobra 서브커맨드, `--json` 출력 모드 지원
  - `content/skills/agent-pipeline.md` — Permission Mode Detection 섹션 추가, 동적 mode 할당 규칙
  - `templates/claude/commands/auto-router.md.tmpl` — Step 0.5 Permission Detect 및 조건부 mode 파라미터

- **Brainstorm Multi-Turn Debate Protocol** (SPEC-ORCH-009): brainstorm 커맨드에서 멀티턴 debate 활성화 및 ReadScreen 출력 정제 강화
  - `internal/cli/orchestra_brainstorm.go` — `resolveRounds()` 호출 추가로 brainstorm debate 기본 2라운드 적용, `--rounds N` 플래그 추가
  - `pkg/orchestra/screen_sanitizer.go` — SanitizeScreenOutput: ANSI/CSI/OSC/DCS 이스케이프, 상태바, trailing whitespace 제거하는 순수 함수
  - `pkg/orchestra/interactive_detect.go` — cleanScreenOutput()에서 SanitizeScreenOutput() 호출로 rebuttal 프롬프트 품질 개선

- **Interactive Multi-Turn Debate** (SPEC-ORCH-008): interactive pane에서 N라운드 핑퐁 토론 실행
  - `pkg/orchestra/interactive_debate.go` — runInteractiveDebate: 멀티턴 debate 루프 (Round1 독립응답 → Round2..N 교차 반박)
  - `pkg/orchestra/interactive_debate_helpers.go` — collectRoundHookResults, runJudgeRound, consensusReached, buildDebateResult
  - `pkg/orchestra/round_signal.go` — RoundSignalName: 라운드 스코프 시그널 파일명, CleanRoundSignals, SendRoundEnvToPane
  - `pkg/orchestra/hook_signal.go` — WaitForDoneRound/ReadResultRound: 라운드별 hook 결과 수집 (하위 호환)
  - `internal/cli/orchestra.go` — `--rounds N` 플래그 (1-10, debate 전략 전용, 기본값 2)
  - `content/hooks/` — AUTOPUS_ROUND 환경변수 인식 (라운드 스코프 파일명 분기, 정수 검증)
  - 조기 합의 감지 (MergeConsensus 66% 임계값), Judge 라운드 interactive 실행
  - hook-opencode-complete.ts sessId path traversal 검증 추가 (보안 수정)

- **Orchestra Hook-Based Result Collection** (SPEC-ORCH-007): 프로바이더 CLI의 hook/plugin 시스템을 활용하여 구조화된 JSON 파일 시그널로 결과 수집
  - `pkg/orchestra/hook_signal.go` — HookSession: 세션 디렉토리 관리, done 파일 200ms 폴링 감시, result.json 파싱, 0o700/0o600 보안 권한
  - `pkg/orchestra/hook_watcher.go` — Hook 모드 waitForCompletion: 프로바이더별 hook/ReadScreen 혼합 분기, 타임아웃 graceful degradation
  - `content/hooks/hook-claude-stop.sh` — Claude Code Stop hook: `last_assistant_message` 추출 → result.json 저장
  - `content/hooks/hook-gemini-afteragent.sh` — Gemini CLI AfterAgent hook: `prompt_response` 추출 → result.json 저장
  - `content/hooks/hook-opencode-complete.ts` — opencode plugin: `text` 필드 추출 → result.json 저장
  - `pkg/adapter/opencode/opencode.go` — opencode PlatformAdapter: plugin 자동 주입, opencode.json 생성/머지
  - `pkg/adapter/claude/claude_settings.go` — Stop hook 자동 주입 (기존 사용자 hook 보존)
  - `pkg/adapter/gemini/gemini_hooks.go` — AfterAgent hook 자동 주입 (기존 사용자 hook 보존)
  - `pkg/config/migrate.go` — codex → opencode 자동 마이그레이션
  - hook 미설정 프로바이더는 기존 SPEC-ORCH-006 ReadScreen + idle 감지로 자동 fallback (R8)
  - debate/relay/consensus 전략이 hook 결과의 `response` 필드를 직접 활용 (R11-R13)

### Fixed

- **Issue Reporter / React Hook Reliability**:
  - `internal/cli/issue.go` — `auto issue report/list/search` now prefer `autopus.yaml` repo config and default autopus issue target for `auto ...` command failures instead of accidentally following the current workspace remote
  - `internal/cli/react.go` — `auto react check --quiet` now skips cleanly when the repo has no configured remote, avoiding repeated Claude hook noise
  - `pkg/content/hooks.go`, `templates/codex/hooks.json.tmpl`, `content/hooks/react-*.sh` — all generated reaction hooks now use the supported `auto react check --quiet` command and deduplicate duplicate `PostToolUse` entries
  - `pkg/spec/resolve_test.go` — added nested submodule regression coverage for depth-2 SPEC resolution

- **SPEC Review Context + Parent Harness Isolation**:
  - `pkg/spec/prompt.go`, `internal/cli/spec_review.go` — `auto spec review` now collects code context only from files explicitly referenced by SPEC `plan.md` / `research.md`, instead of recursively sweeping the whole repo
  - `pkg/spec/reviewer_test.go` — regression coverage for target-file-only collection and module-relative path resolution
  - `pkg/detect/detect.go`, `internal/cli/prompts.go` — parent Autopus rule directories are now treated as real inherited conflicts, and non-interactive init/update automatically set `isolate_rules: true`
  - `pkg/detect/detect_test.go`, `internal/cli/prompts_test.go`, `pkg/adapter/claude/claude_markers.go` — tests and Claude isolation guidance updated for nested harness scenarios

- **Installer PATH Visibility**: installers now expose the actual CLI location and make post-install shell behavior explicit, so `auto`/`autopus` are discoverable after one-line installs
  - `install.sh` — creates an `autopus` alias alongside `auto`, prints concrete PATH export instructions when the install dir is not visible to the current shell, and defers platform auto-detection to `auto init`
  - `install.ps1` — creates `autopus.exe` alongside `auto.exe`, persists PATH updates without duplicate entries, warns Git Bash users to reopen the shell or export the printed path, and defers platform auto-detection to `auto init`
  - `README.md`, `docs/README.ko.md` — install docs now state the `autopus` alias and the Git Bash PATH refresh caveat

- **E2E Scenario Runner Monorepo Build Path** (SPEC-E2EFIX-001): 모노레포 루트에서 `auto test run`할 때 서브모듈별 빌드 커맨드와 작업 디렉토리를 올바르게 해석하도록 수정
  - `pkg/e2e/build.go` (신규) — `BuildEntry` 구조체, `ParseBuildLine()` 멀티 빌드 파서, `ResolveBuildDir()` 서브모듈 경로 매핑, `MatchBuild()` 시나리오별 빌드 선택
  - `pkg/e2e/scenario.go` — `ScenarioSet.Builds []BuildEntry` 필드 추가, `ParseScenarios()` 멀티 빌드 위임
  - `pkg/e2e/runner.go` — 빌드 엔트리별 `sync.Once` 맵, 시나리오 섹션 기반 빌드 선택 및 서브모듈 WorkDir 적용
  - `internal/cli/test.go` — `set.Builds`를 `RunnerOptions`에 전달, 단일 빌드 폴백 유지

### Added

- **Orchestra Interactive Pane Mode** (SPEC-ORCH-006): cmux/tmux에서 프로바이더 CLI를 인터랙티브 세션으로 직접 실행하고 결과 자동 수집
  - `pkg/terminal/terminal.go` — Terminal 인터페이스에 `ReadScreen`, `PipePaneStart`, `PipePaneStop` 메서드 추가
  - `pkg/terminal/cmux.go` — CmuxAdapter: `cmux read-screen`, `cmux pipe-pane` 명령 래핑
  - `pkg/terminal/tmux.go` — TmuxAdapter: `tmux capture-pane`, `tmux pipe-pane` 명령 래핑
  - `pkg/terminal/plain.go` — PlainAdapter no-op 구현
  - `pkg/orchestra/interactive.go` — 인터랙티브 pane 실행 플로우 (pipe capture, session launch, prompt send, ReadScreen 폴링 완료 감지, 결과 수집)
  - `pkg/orchestra/interactive_detect.go` — 프로바이더별 프롬프트 패턴 매칭, idle 감지, ANSI 이스케이프 제거
  - `pane_runner.go`에 `OrchestraConfig.Interactive` 플래그 기반 인터랙티브 모드 분기
  - plain 터미널 또는 인터랙티브 실패 시 기존 sentinel 모드로 자동 fallback (R8)
  - 부분 타임아웃 시 `ReadScreen`으로 수집된 부분 결과를 `TimedOut: true`와 함께 기록 (R9)
  - ANSI 이스케이프 시퀀스, CLI 프롬프트 장식 자동 제거로 깨끗한 결과 전달 (R10)

- **Browser Automation Terminal Adapter** (SPEC-BROWSE-001): 터미널 환경별 브라우저 백엔드 자동 선택
  - `pkg/browse/backend.go` — BrowserBackend 인터페이스 + NewBackend 팩토리 (cmux → CmuxBrowserBackend, 그 외 → AgentBrowserBackend)
  - `pkg/browse/cmux.go` — CmuxBrowserBackend: `cmux browser` CLI 래핑, surface ref 관리, shell escape
  - `pkg/browse/agent.go` — AgentBrowserBackend: `agent-browser` CLI 래핑
  - cmux 실패 시 AgentBrowserBackend로 자동 fallback (R6)
  - 세션 종료 시 브라우저 surface/프로세스 자동 정리 (R7)

- **Orchestra Relay Pane Mode** (SPEC-ORCH-005): relay 전략에서 cmux/tmux pane 기반 인터랙티브 실행 지원
  - `pkg/orchestra/relay_pane.go` — 순차 pane relay 실행 엔진: SplitPane → 인터랙티브 실행 → sentinel 완료 감지 → 결과 수집 → 맥락 주입
  - `-p` 플래그 없이 프로바이더 CLI를 실행하여 전체 TUI/인터랙티브 기능 활용 가능
  - 이전 프로바이더 결과를 heredoc으로 다음 pane에 프롬프트 주입
  - 프로바이더 실패 시 skip-continue 처리 (SPEC-ORCH-004 REQ-3a 패턴 재사용)
  - `runner.go` relay pane fallback 경고 제거 — relay도 `RunPaneOrchestra`로 통합 라우팅
  - pane 라이프사이클 관리: 완료 후 defer로 모든 pane 및 임시 파일 정리
  - plain 터미널 환경에서는 기존 standard relay 실행으로 자동 fallback

- **Agent Teams Terminal Pane Visualization** (SPEC-TEAMPANE-001): `--team` 모드에서 팀원별 cmux/tmux 패널 분할 및 실시간 로그 스트리밍
  - `pkg/pipeline/team_monitor.go` — TeamMonitorSession: PipelineMonitor 인터페이스 구현, plain 터미널 graceful degradation
  - `pkg/pipeline/team_layout.go` — LayoutPlan: 순차적 Vertical split 전략, 3~5인 팀 지원
  - `pkg/pipeline/team_pane.go` — 팀원별 패널 생성/정리, tail -f 로그 스트리밍, shell-escape 보안
  - `pkg/pipeline/team_dashboard.go` — 폭 인식(width-aware) 대시보드 렌더링, compact 모드(< 38자)
  - `pkg/pipeline/monitor.go` — PipelineMonitor 인터페이스 추가 (MonitorSession + TeamMonitorSession 공통 계약)
  - SplitPane 실패 시 자동 cleanup 및 plain 터미널 폴백
  - tmux 지원 (개별 패널 닫기 미지원 제한사항 문서화)

- **Orchestra Agentic Relay Mode** (SPEC-ORCH-004): 프로바이더를 agentic one-shot 모드로 순차 실행하는 relay 전략
  - `pkg/orchestra/relay.go` — 릴레이 실행 로직, 프롬프트 주입, 결과 포맷팅
  - 프로바이더별 agentic 플래그 자동 매핑 (claude: `--allowedTools`, codex: `--approval-mode full-auto`)
  - 이전 프로바이더 분석 결과를 `## Previous Analysis by {provider}` 섹션으로 다음 프로바이더에 주입
  - 부분 실패 시 skip-continue 처리 (REQ-3a)
  - `--keep-relay-output` 플래그로 결과 파일 보존 옵션
  - `/tmp/autopus-relay-{jobID}/` 임시 디렉토리 관리

- **Orchestra Detach Mode** (SPEC-ORCH-003): pane 터미널(cmux/tmux) 감지 시 auto-detach 비동기 실행
  - `pkg/orchestra/job.go` — Job persistence model, status tracking, stale job GC
  - `pkg/orchestra/detach.go` — ShouldDetach() 판정, RunPaneOrchestraDetached() 진입점
  - `internal/cli/orchestra_job.go` — `auto orchestra status/wait/result` CLI 서브커맨드
  - `--no-detach` 플래그로 blocking 실행 강제 가능
  - REQ-11: 1시간 이상 된 abandoned job 자동 정리 (opportunistic GC)
