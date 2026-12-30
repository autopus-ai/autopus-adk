# QA 자동화와 완료 판정

## 저장소와 실행 시점

Git 작업 트리에서는 그 저장소만 검사한다. Git 저장소 밖에서 여러 저장소를 함께 작업할 때는 신뢰하는 저장소만 `.autopus/workspace.yaml`에 적는다. 등록한 저장소의 빌드와 테스트는 사용자 권한으로 실행된다.

```yaml
repositories:
  - web
  - services/api
```

`auto verify plan --json`은 HEAD 대비 미커밋 수정, 삭제, 미추적 파일을 보여 준다. Stop은 각 저장소의 검증 기록을 분리하고 전체 시간 예산을 나눈다. 링크된 worktree와 하위 모듈은 제외한다. `auto verify stop --last`로 마지막 실행을 확인한다. 이미 커밋한 변경은 CI에서 검증한다.

## 회귀 범위

`auto qa exec --changed --json`은 실행형 케이스에 적힌 `paths`를 사용한다. 모든 실행 환경을 v0.68 이상으로 올린 뒤 적용한다. 이전 파서는 알 수 없는 필드를 거부한다.

```yaml
  - id: search-by-name
    ac: AC-1
    paths: [pkg/search/, internal/cli/search.go]
    # Keep the existing kind, title, given, when, then and automation fields.
```

실제 의존하는 경로를 모두 적는다. 디렉터리는 슬래시로 끝낸다. 경로를 지정하지 않은 공통 케이스는 매번 실행한다.
삭제, 모호한 매핑, 공통 입력, 위험 경로는 전체로 넓힌다. 기대값 실패는 종료 코드 1, 대응 경로를 확인할 수 없거나 실행할 수 없는 경우는 2다. 일반 Stop에서는 대상이 확실할 때만 범위를 줄인다. 전체 실행 기록 `last.json`과 선택 실행 기록 `changed.json`을 분리한다.

## 로컬 웹 앱 자동 QA

합성 데이터만 있는 일회용 앱을 실행하고 해당 프로젝트에 Playwright와 Chromium을 준비한다. 테스트 도중 서버 상태가 바뀔 수 있으므로 결제, 메일, 운영 데이터와 연결하지 않는다. 앱이 외부 서비스를 호출하는 경우 서버 쪽에서도 테스트 대역을 사용한다.

```sh
auto qa go --request "저장 버튼을 누르면 저장 완료가 표시된다" --browser http://127.0.0.1:3000 --auto
auto qa go INTENT-example --browser http://localhost:3000 --check-only
auto qa go INTENT-example --browser http://localhost:3000 --browser-replay live-0123456789abcdef --check-only
```

예시 ID는 실행 결과의 `spec`과 `run_id`로 바꾼다. 기존 인수 조건이 있으면 첫 명령에서도 요청 대신 ID를 쓴다. 열린 질문에는 권장안을 선택하고 그 출처를 기록한다. `--browser`가 없으면 기존 시나리오 생성, 승격, 컴파일과 레인 실행을 따른다.

- 에이전트가 인수 조건마다 새 Chromium에서 화면을 보고 클릭, 입력, 키 조작, 선택, URL 대기를 결정한다. 화면마다 별도의 AI 호출이 발생한다. `--browser-steps`는 마지막 기대 결과를 포함해 조건당 기본 12회이며 최대 50회다. 조건을 작성하거나 표현할 수 없으면 실행을 중단한다.
- 화면의 접근성 정보, 경로, 콘솔 오류 및 요청 실패 수를 전달한다. Claude와 Codex에는 PNG도 첨부한다. 다른 도구에는 임시 PNG 파일 이름을 제공한다. 입력 필드는 가리지만 화면의 일반 텍스트나 이미지에 비밀이 표시되면 AI 제공자에 전달될 수 있다. 임시 이미지는 세션 종료 시 삭제한다.
- 새 브라우저에서 저장된 조작을 다시 실행한다. 서버 데이터는 자동으로 초기화되지 않는다. 성공 여부는 텍스트, 제목, URL, 역할 및 개수 검사가 결정한다. 콘솔과 네트워크 오류 수는 진단용이다. 파일과 보고서는 `.autopus/qa/runs/live-*/`에 보관하며 로컬 테스트 입력도 포함한다. `--browser-replay`는 기존 조건과 답변, 시작 경로가 일치해야 한다.
- `--auto`는 깨끗한 Git 트리와 변경을 자동으로 반영하는 서버에서 사용한다. 수정을 적용하면 전체 흐름을 다시 돌리고 원래 브랜치로 돌아온다. 결과의 수정 브랜치는 검토 후 병합한다. 미커밋 작업에는 `--check-only`를 사용한다. 브라우저 실행 기록은 기존 Full 검증의 `qa proof` 또는 릴리즈 게이트를 대체하지 않는다.

## Full 검증

제품 코드 40줄 이상 또는 새 제품 파일이 있으면 Full 검증을 요청한다. 인증, 권한, 결제, 삭제 등 위험을 나타내는 경로는 작은 변경도 Full로 올린다. 경로 이름은 단서에 불과하므로 이름에 드러나지 않는 보안·데이터 손실 변경도 직접 검증한다.

1. 구현 전 `auto qa intent --request-file request.txt`로 수락 기준을 만들거나 해당 SPEC을 사용한다.
2. `auto qa go <id> --auto --no-loop`로 시나리오를 생성하고 검토한다. `auto qa exec --all`을 실행한다. GUI 또는 명령형은 `auto qa run --lane <lane>`으로 해당 여정을 실행한다. GUI 검증은 각 화면의 통과 기록과 실행한 Playwright 파일의 경로 및 해시를 확인한다. 여정의 캡처 설정에서 §replay_script: required§를 사용한다.
3. 제품을 직접 탐색한 뒤 `auto qa hunt verify --explored '실제로 수행한 동작과 관찰 결과'`를 실행한다. 발견한 문제가 없을 때에는 탐색 설명의 해시만 남는다. 이 경우 탐색 자체는 에이전트의 보고에 의존한다. 한 건만 재실행하거나 재현이 불안정한 상태는 완료로 인정하지 않는다.
4. `auto qa proof <id>`로 각 수락 기준과 현재 작업 트리의 실행 기록을 확인한다. 오래된 결과, 미실행 수동 항목, 누락된 케이스 또는 여정, 미해결 결함은 통과할 수 없다. 수정 후에는 영향받은 증거를 갱신한다. 실행할 수 있는 동작이 없는 내부 변경은 `auto qa proof --internal '근거'`로 구분한다. 감지된 진입점과 위험 경로에는 이 옵션을 쓸 수 없다.

Stop은 빌드 결과를 재사용할 때도 같은 세션에서 요청한 Full 검증 증거를 커밋 전 작업 트리에서 확인한다. 세 번의 추가 안내 이후에는 미검증 경고를 남긴다. 로컬 실행 기록은 같은 사용자 계정에서 작성하므로 외부 감사용 서명으로 사용할 수 없다.

## 수동 항목과 확인된 버그

`auto qa hunt verify`는 확인된 문제의 재현 조건과 기대 동작을 `qa/regressions/hunt-<id>.yaml`에 보존한다. 재현 스크립트를 무인 실행 대상으로 복사하지 않는다.
기존 수동 케이스 ID에 대응하는 검토한 실행 명령이나 활성 GUI 시나리오를 YAML로 적는다.

```yaml
checkout: {type: gui, scenario: cart-payment}
```

```sh
auto qa scenario automate --source INTENT-cart.yaml --map reviewed.yaml
auto qa scenario automate --source INTENT-cart.yaml --map reviewed.yaml --apply
```

원본을 유지하고 `qa/automation/<source>/<first-id>.yaml`에 매핑을 추가한다. 버그가 고쳐지면 재현 결과가 `not_reproduced`인지 확인하고 실행형 매핑이 수정 전 실패하고 수정 후 통과하는지 검증한다.

## 릴리즈

`auto qa exec --all`을 먼저 실행한다. `auto qa release --require-journey fast/login --json`은 필수 레인과 별도로 지정한 여정을 확인한다. 여정 파일 자체가 사라져도 필수 검사를 누락하지 않도록 배포 절차에 이름을 지정한다. `failed`와 `unverified`는 모두 차단한다. `auto qa full --run`도 실행 결과를 검사한다.

`auto qa coverage --json`은 일반 실행, 릴리즈, 전체 exec, 선택 exec를 각각 집계한다. 실행률은 대상 중 통과 또는 실패한 비율이다. 결함 발견률은 실행된 항목 중 기대값에 실패한 비율이므로 고유 버그 개수와 다를 수 있다. 분모가 없거나 시간이 불명확하면 null이다.
