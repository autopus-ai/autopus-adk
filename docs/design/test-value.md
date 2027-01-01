# 테스트를 추가하기 전에 확인할 사항

기존 검사로 같은 결함을 재현할 수 있으면 그 검사를 유지하거나 확장한다.
확인된 버그 하나에 회귀 테스트 하나를 기본으로 하고, 장애가 실제로 드러나는 가장 낮은 계층을 고른다.
데이터 저장 실패와 클라이언트에 전송되는 HTTP 상태처럼 관찰할 계약이 다르면 각 계약을 검사해도 된다.

## 기존 테스트 찾기

```sh
auto verify test-plan Allows --layer unit
auto verify test-plan Allows --layer unit \
  --case unit:./rules:TestMinimum --case http:./api:TestMinimum \
  --overlay rules/limit.go=/tmp/broken.go --expect 'minimum rejected' --json
```

첫 명령은 Git 인덱스에서 관련 테스트 위치를 찾는다. 새 파일은 인덱스에 추가하기 전까지 검색에서 빠진다.
검색 결과에는 간접 호출이나 다른 용어로 작성한 테스트가 빠질 수 있다.
`--layer`에는 사람이 판단한 가장 낮은 재현 계층을 적는다. 선택지는 `unit`, `repository`,
`integration`, `http`, `process`, `e2e`다.

두 번째 명령은 지정한 Go 테스트를 각각 정상 코드와 같은 결함을 넣은 사본에서 실행한다.
`--case`는 계층, 현재 디렉터리를 기준으로 한 Go 패키지, 테스트 이름을 콜론으로 연결한다.
전체 모듈에서 실행하려면 모듈 루트로 이동한다. 루트 패키지는 `unit:.:TestMinimum`으로 지정한다.
`--expect`에는 의도한 단정 실패에서만 나타나는 문구를 적는다.

| 결정 | 해석 |
|---|---|
| `inspect` | 기존 후보를 검사하거나 검색 범위를 좁힌다. |
| `reuse` | 정상 코드에서 통과하고 변경한 코드에서 예상대로 실패한 테스트가 있다. 같은 결함을 위한 추가 테스트는 생략한다. |
| `add` | 검색 범위에 후보가 없거나 선택한 검사로 결함을 잡지 못했다. 간접 검사를 확인하고 필요한 회귀 테스트 한 개를 작성한다. |
| `unverified` | 빌드 오류, 잘못된 실패 원인 등으로 판단할 수 없다. 환경과 입력을 먼저 확인한다. |

`overlap_candidates`는 같은 결함을 잡은 다른 테스트다. 후보가 더 넓은 계약을 검증할 수 있으므로 자동으로 삭제하지 않는다.

## 외부 명령 오류를 숨기는 검사

```sh
auto debt check --tests-only --base origin/main
auto verify absent --detector 'rg -n needle {}' --control testdata/hit --target src
```

외부 도구가 없거나 실행에 실패했는데 빈 결과를 반환해 통과하는 새 테스트를 찾아 차단한다.
예를 들어 Node에서 `execFileSync`의 예외를 잡아 무조건 빈 문자열을 돌려주고 필터 결과가 빈 배열인지
확인하면 실제로 검색했는지 보장할 수 없다. `rg`는 검색 일치와 불일치를 각각 종료 코드 0과 1로
보고한다. 불일치인 1만 정상으로 처리하고 실행 오류와 시그널은 다시 던진다. 위반 입력을 탐지하는
대조군도 둔다. 정적 검사는 직접 확인할 수 있는 호출 및 결과 사용 패턴만 다룬다.

## 신규 테스트의 추가 탐지

```sh
auto verify mutate --base origin/main --compare-existing --json
```

기본 변이 검사는 변경된 Go 테스트를 대상으로 한다. `--compare-existing`은 테스트별 분석을 켜고
변경한 Go 제품 패키지와 관측 가능한 관련 테스트 패키지에서 기존 그룹과 신규 그룹을 따로 실행한다.
같은 모듈에서 같은 변이를 비교하며, 실행한 범위는 `test_value.packages`에 표시한다.
기준 커밋의 테스트 이름과 선언을 사용해 기존 테스트, 수정한 기존 테스트, 신규 테스트를 구분한다.
수정한 기존 테스트는 현재 내용으로 기존 그룹에 포함한다.

`test_value.tests`에서 `additional`은 이 신규 테스트가 잡았고 기존 그룹은 잡지 못한 변이 번호다.
`unique`는 이번 비교의 모든 테스트 중 단 하나만 잡은 변이다. `unjudged`는 미판정이다.
`test_value.undetermined`는 비교에서 판정할 수 없었던 변이 번호를 모은다. 변이 번호는 출력 순서대로 1부터 시작한다.
판정이 완전하고 실제로 잡은 변이가 있으면서 추가 탐지가 없는 경우만 `review_candidate`로 보고한다.
실행 시간과 변이 한도, 건너뜀, 빌드 실패를 확인한다. 다른 패키지나 다른 종류의 버그까지 중복이라는 의미는 아니다.
이 검사는 보고 전용이고 전체 테스트를 대신하지 않는다. 큰 패키지는 비용이 높으므로 기본 Stop에서 자동으로 켜지 않는다.

## 느린 테스트와 반복 준비 비용

```sh
go test -count=1 -json ./... > /tmp/go-tests.jsonl
auto verify timings --test-log /tmp/go-tests.jsonl --source-root .
auto verify timings --test-log /tmp/go-tests.jsonl --measure-setup --budget 10m --json
```

한 번의 완전한 실행 기록을 전달한다. `--test-log -`는 표준 입력을 읽는다.
테스트별 경과 시간을 초 단위로 긴 순서대로 보여 준다. 실패한 테스트도 상태와 함께 표시한다.
부모·자식 테스트와 병렬 실행 시간은 겹칠 수 있으므로 합계로 CI 단축 시간을 예측하지 않는다.
race, coverage, 캐시 사용 여부가 다른 실행은 별도로 분석한다.

기본 명령은 테스트를 실행하지 않는다. 모듈의 테스트 소스에서 여러 테스트가 같은 준비 함수를
직접 호출하는 경우를 찾아 `unmeasured`로 표시한다. 로그와 같은 리비전에서 실행해야 하며,
다른 위치의 소스, 래퍼와 동적 호출, 조건부 준비는 누락될 수 있다. `--source-root ""`는 소스 검색을 끈다.
테스트 본문의 전체 경과 시간을 준비 비용으로 간주하지 않는다.

신뢰하는 프로젝트에서만 `--measure-setup`을 사용한다. 관련 테스트를 임시 Go 오버레이로 재실행하므로
테스트 내부의 DB 쓰기나 네트워크 호출이 다시 발생할 수 있다. 원본 파일은 변경하지 않는다.
재실행 비용은 `measured_replay`로 구분한다. 매번 계측할 준비 함수는 Go 1.25 이상의
`testing.T.Attr`로 직접 기록할 수도 있다.

```go
func setupDB(t *testing.T) {
    t.Helper()
    start := time.Now()
    defer func() { t.Attr("autopus.setup", "setupDB "+time.Since(start).String()) }()
    // Prepare the test database here.
}
```

같은 패키지와 이름으로 두 번 이상 기록한 시간은 `measured`로 표시한다.
중첩된 준비 함수나 병렬 실행에 주의한다. 반복 비용이 크면 격리와 초기화 조건을 유지한 채
공유할 수 있는 준비 단계만 분리하고 변경 전후의 동일한 테스트를 다시 측정한다.
