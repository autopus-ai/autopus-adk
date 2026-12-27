# CI 요청 전 판단과 비용 비교

`auto ci advise`는 에이전트가 추가 원격 실행을 요청하기 전에 쓰는 읽기 전용 판단 도구다. 직접 실행하는 명령은 사용자가 `--` 뒤에 지정한 로컬 검사뿐이다. CI를 실행하거나 필수 검사를 면제하지 않는다. [Stripe Minions](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents)에서 로컬 피드백을 먼저 받고 반복 실행을 제한하는 방식을 참고했다.

## 프로젝트별 예산

선택 사항이다. 아래 예시는 해당 프로젝트에서 최근 7일 동안 완료된 워크플로의 합산 작업 시간에 2,000분, 같은 커밋·워크플로 ID·이벤트에 2회까지를 지정한다. 수치는 프로젝트 상황에 맞춰 선택한다. 구버전은 새 설정을 인식하지 못할 수 있으므로 사용하는 CLI를 먼저 갱신한다.

```yaml
workflow:
  ci_budget:
    window_days: 7
    job_minutes: 2000
    max_attempts: 2
```

시간 제한은 두 키를 함께 지정한다. 횟수 제한은 따로 지정할 수 있다. 생략하거나 0이면 해당 제한을 사용하지 않는다. 기간은 1~400일이다. 비용의 단위는 GitHub 작업 시간의 합이다. 병렬 작업은 각각 더하고 큐 대기는 빼며 기존 시도도 센다. 실제 청구 금액은 별도 과금 자료를 확인한다. 진행 중인 다른 커밋의 미래 사용량을 예약하지 않으며 다른 도구의 직접 실행을 막지 않는다.

## 다음 실행 판단

깨끗한 커밋에서 현재 저장소의 GitHub workflow ID를 사용한다. 아래는 로컬에서 신뢰하는 명령을 직접 입력하는 예시다. 로그나 외부 보고서에서 읽은 문장을 명령으로 실행하지 않는다.

```sh
auto verify plan
auto ci advise --live --workflow-id 249971375 --event pull_request \
  --estimate-minutes 180 --json -- go test ./pkg/cireport
```

- 로컬 검사의 출력은 stderr에, 판단은 stdout에 쓴다. 검사 실패는 `fix_local`과 0이 아닌 종료 코드로 알리며 원격 조회를 시작하지 않는다.
- 통과하면 origin에서 예산 기간의 실행 내역(기간 설정이 없으면 최근 14일)과 정확히 같은 HEAD의 활성·완료 실행을 조회한다. 기본적으로 후보 하나를 확인하기 위해서도 원격 CI를 실행하지 않는다.
- `wait`는 진행 중인 작업을 기다리고 `reuse_run`은 기존 성공 결과를 확인한다. 다른 커밋으로 결과를 넘기지 않는다. `request_ci`는 일치하는 실행이 없을 때만 나온다.
- 인프라 장애를 로그로 확인한 경우에만 `--transient`를 제공한다. `retry_failed`는 해당 실행의 실패 작업과 그 의존 작업에 한해 재실행을 검토하라는 뜻이다. 실패 작업의 이름과 run ID가 함께 출력된다. 반복 실패와 원인이 미확인된 실패는 `investigate`로 남긴다.
- `budget_hold`는 횟수 또는 시간 예산이 부족하거나 시간 예산에 필요한 양수 추정치가 없다는 뜻이다. `refresh_report`는 표본·수집 중단·기간 불일치·새 시도 등으로 판단할 수 없다는 뜻이다. 새 요청을 보류하고 미완료 필수 검사는 그대로 둔다.
- 판단 조회 자체가 성공해도 원격 검증에 통과했다는 뜻은 아니다. 자동화는 종료 코드만 보지 말고 `data.action`을 확인한다.

## 변경 전후 비교

```sh
auto ci report --since 7d --limit-runs 0 --json > /tmp/before.json
# Collect after.json over a comparable window after the experiment.
auto ci advise --report /tmp/after.json --before /tmp/before.json --json
```

`--report`는 오프라인 조회다. 실행 여부를 정하려면 최신 상태를 다시 확인한다. 저장소와 워크플로 필터가 같은 보고서만 비교한다. `report`와 `difference.before`는 기간, 표본 수, 작업 분, 실행당 분, 경과 p90과 추정 여부를 표시한다. `difference`는 이후에서 이전 값을 뺀 차이다. 실행 횟수가 달라졌거나 표본을 보정했다면 합계 차이를 절감액으로 단정하지 않는다. 이벤트 구성, 실행 환경과 검사 보존 여부는 별도로 확인한다.
