# CLI 샤드 배분과 준비 비용 실험

## 전제와 판단 기준

2026-12-19부터 2026-12-27 00:17 UTC까지 ADK의 첫 시도에 성공한 PR 12건에서 CLI 샤드 5개의 준비 단계 합계는 10,679초였다. CLI job 전체 37,356초의 28.6%다. 가장 빠른 샤드와 가장 느린 샤드의 실행 시간 차이는 중앙값 264초였다. [실행 예시](https://github.com/autopus-ai/autopus-adk/actions/runs/51766708093)의 두 목록 준비 단계에는 빌드 캐시 준비도 포함된다. 이 수치 전체를 절약할 수 있다고 가정하면 안 된다. 같은 12건에서 집계 job이 마지막까지 기다린 선행 작업은 모두 `test-packages`였다.

기본 CI는 이름 해시 배분과 기존 Go 실행을 유지한다. 테스트 전체 목록과 통과·실패·건너뛰기 결과가 같고 대상 환경의 준비부터 실행까지 걸린 시간과 러너 사용량이 개선될 때만 방식을 바꾼다. 검증할 때는 샤드별 결과와 함께 같은 워크플로의 PR 경과 시간도 대조한다. 로컬에서 더 빨라져도 다른 선행 작업이 병목이면 병합 대기는 그대로일 수 있다.

## 같은 테스트로 배분 비교하기

신뢰할 수 있는 이전 실행의 `go test -json` 출력을 쓴다. 빌드 태그·레이스 검사·플랫폼이 다른 이력은 분리한다. 같은 레인의 성공한 여러 샤드 파일은 차례로 이어 붙여도 된다. 아래는 별도 이력이 없는 경우 정상적인 통합 테스트 실행에서 수집하는 예다. 임시 파일을 쓸 수 있는 신뢰된 환경에서 실행한다.

```bash
set -euo pipefail
work=$(mktemp -d)
pkg=$(go list -tags integration ./internal/cli)
go test -json -count=1 -timeout=45m -tags integration ./internal/cli |
  jq -c 'select(.Action == "pass" or .Action == "fail") |
    {Action,Package,Test,Elapsed}' > "$work/integration.jsonl"
go test -tags integration -list . ./internal/cli > "$work/list"
go run ./scripts/ci/testshard compare -total 5 -package "$pkg" \
  -timings "$work/integration.jsonl" < "$work/list" > "$work/comparison.json"
jq '{imputed,hash:.hash.max_seconds,balanced:.balanced.max_seconds}' "$work/comparison.json"
```

`hash.shards`와 `balanced.shards`는 같은 목록에서 만든 샤드별 이름, 유효 개수, 예상 초를 보여 준다. 각 배분에 대해 모든 이름이 정확히 한 표현식에 매칭되는지 확인한다. `max_seconds`는 각 샤드가 동시에 시작하고 그 안의 테스트가 순차 실행된다는 가정하에 가장 늦은 샤드의 예상 완료 시간이다. `total_seconds`는 합계다. 컴파일·대기·병렬 테스트 때문에 둘 다 실제 벽시계 시간과 다를 수 있다.

시간 배분은 최상위 테스트별 경과 시간의 하위 중앙값을 큰 순서로 읽고 누적 시간이 가장 짧은 샤드에 넣는다. 서브테스트는 부모 시간에 이미 포함돼 제외한다. 측정값이 0인 테스트는 그대로 0초로 두고, 새 테스트에는 양수인 중앙값들의 하위 중앙값을 대입해 `imputed`로 센다. `-skip`을 쓰는 레인은 비교와 배분, 실행에 모두 같은 값을 준다. 건너뛰는 이름도 배정 목록에 남아 비용만 0이 된다.

시간 배분을 명시적으로 실행하려면 각 샤드에서 **같은** 이력과 목록으로 다음을 수행한다. 아래는 단일 머신에서 순서대로 재현하는 예다.

```bash
for index in 0 1 2 3 4; do
  expr=$(go run ./scripts/ci/testshard plan -total 5 -index "$index" \
    -lane integration -package "$pkg" -timings "$work/integration.jsonl" \
    -names "$work/names-$index.txt" -manifest "$work/m-$index.txt" < "$work/list")
  go test -tags integration -list "$expr" ./internal/cli |
    awk '/^(Test|Example|Fuzz)/' | LC_ALL=C sort | diff -u "$work/names-$index.txt" -
  go test -tags integration -count=1 -timeout=10m -run "$expr" ./internal/cli
done
go run ./scripts/ci/testshard verify -lanes integration "$work"/m-*.txt
```

이력 파일 누락·파싱 오류·실패 기록·패키지 완료 기록 누락·유효 시간 부재·실행 불가능한 시간 배분은 `plan`에서 경고 후 기존 해시 방식으로 되돌린다. 해시 방식도 정확한 배분이 불가능하면 실패한다. `compare`는 비교할 수 없는 이력을 오류로 처리한다. 배정이 달라진 두 계획을 섞거나 서로 다른 제외 조건을 쓴 경우, 전체 이름과 개수가 같아도 `verify`가 실패한다.

## 반복 준비 실험

```bash
auto disk lease --cpu 2 --mem 4G -- python3 scripts/ci/testshard/compare_prep.py \
  --runs 3 --total 5 --index 0 --smoke '^TestCIReport_TextAndJSON$'
```

`go`는 기존 방식대로 통합 테스트 목록을 두 번 조회한다. `binary`는 한 번 컴파일한 통합 테스트 바이너리에서 전체 목록과 배정된 이름을 각각 조회한다. 양쪽에서 똑같은 `go test` 명령으로 실제 테스트를 실행한다. 샤드 전체를 측정하려면 `--smoke`를 빼면 된다. 양쪽의 목록, 배정, 테스트 결과가 다르거나 통과한 테스트가 없으면 실패한다. 반복마다 실행 순서를 바꾸고 준비 시간과 준비 및 실행을 합친 시간의 중앙값을 초 단위로 기록한다. 실험은 임시 디렉터리를 사용하며 다른 프로세스의 Go 캐시를 지우지 않는다.

## 실험 결과

2026-12-27, macOS arm64, Go 1.27.5, CPU 슬롯 2개로 측정했다. Git 기준점은 `1baa4ddf`다.

### 시간 배분

`auto experiment compare`로 격리한 3개 리비전에서 각 3회 측정했다. 지연 시간이 고르지 않은 Go 합성 테스트 8개(`TestA`부터 `TestH`까지 각각 80, 10, 70, 10, 60, 10, 50, 10ms 대기)를 두 샤드로 나누었다. 사전 실행의 `go test -json` 기록으로 배정을 결정하고, 각 샤드에 대해 `go test -count=1 -json -run`을 실행했다. 모든 테스트의 통과와 중복·누락이 없는지 확인했다.

| 배분 방식 | 가장 긴 샤드의 최상위 테스트 경과 합계 중앙값 |
|---|---:|
| 이름 해시 | 260ms |
| 실험용 소요시간 내림차순 순환 배정 | 160ms |
| 독립 구현한 최소 누적시간 우선 배정 | 150ms |

목표는 200ms 이하였다. 합성 입력에서의 측정치이며 실제 ADK 통합 테스트 전체 실행이나 러너 비용의 개선률로 환산할 수 없다.

### CLI 준비

위 `compare_prep.py`의 단일 테스트 스모크 명령으로 통합 레인 전체 3968개, 첫 샤드 784개의 목록 일치를 확인했다. 양쪽에서 `TestCIReport_TextAndJSON`이 통과했다.

| 준비 방식 | 준비 중앙값 | 준비 + 스모크 실행 중앙값 |
|---|---:|---:|
| 두 번의 go test 목록 조회 | 31.56초 | 41.54초 |
| 한 번 컴파일한 바이너리로 두 번 조회 | 8.47초 | 21.15초 |

전체 GitHub Actions 워크플로에는 실험 방식을 적용하지 않았다. 기준 PR 12건의 전체 경과 중앙값은 1,055초였으며, 실험 방식의 전체 CI 경과 시간은 미측정이다. 동일 코드와 러너에서 전체 샤드 실행과 PR 경과 시간을 대조하기 전에는 기본 설정을 유지한다.
