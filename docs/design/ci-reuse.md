# CI 재사용 후보를 읽는 방법

[이슈 #504](https://github.com/autopus-ai/autopus-adk/issues/504)에서 지적한 비용은 같은 트리의 push 전체가 아니라 양쪽에서 실제로 실행한 공통 검증 시간이다. `auto ci report`는 읽기 전용이다. 후보를 근거로 검사나 배포를 자동으로 건너뛰지 않는다.

## 기본 보고서

- GitHub의 같은 workflow ID 안에서 push가 만들어지기 전에 완료된 성공한 `pull_request`와 push의 커밋 트리를 대조한다. 여러 건이면 가장 최근에 완료된 PR을 고른다. `pull_request_target`은 제외한다.
- JSON의 기존 `duplicates`는 후보 목록이다. `jobs`에 push 작업별 이름과 초를 표시한다. `skipped`는 실행 0초다. `only-seen-on-push`는 PR에 같은 이름의 작업이 보이지 않았다는 뜻이다. 이름만으로 실행 범위나 목적을 확정하지 않는다.
- `minutes`는 확인된 공통 검증의 push 실행 분이다. 추정할 근거가 없으면 `null`이다. 같은 작업을 건너뛰었고 나머지가 재사용 확인이나 push 전용 작업임이 확인되면 반복 실행 관측치는 0이다. 이름이 바뀐 검사의 범위를 알 수 없다면 해당 작업은 미상으로 남는다. `estimate`가 `partial`이면 확인된 부분만 합산했다. 이 값에는 표본 보정 배수를 곱하지 않는다. 실제 절약 가능한 시간은 별도 판단이 필요하다.
- `run_timings`는 마지막 시도에 대해 실행 전 대기(`queue_sec`), 시작부터 마지막 job 종료까지의 경과(`elapsed_sec`), 실행한 job 시간의 합(`job_sec`)을 나눈다. 첫 실행의 생성 시각으로 재시도 대기를 계산하지 않는다. 동시에 2분씩 실행한 두 job은 경과 120초, 합계 240초다.
- `step_stats`는 성공한 job의 단계별 중앙값(p50)과 p90을 workflow와 job별로 표시한다. 이 값만으로 개별 테스트 재시도나 자원 경합을 추정하지 않는다.

## 실행 기록 추가

GitHub의 작업 이름은 같은데 실제로 선택한 테스트나 실행 환경은 다를 수 있다. 별도 실행 기록이 있으면 아래처럼 GitHub의 **job ID**로 연결한다. 원본 로그나 비밀값을 전달할 필요가 없다.

```sh
auto ci report --repo owner/name --workflow ci.yaml --job-evidence jobs.json --json
```

```json
[
  {"job_id":11,"role":"verification","scope":"unit:shop","environment":"linux-go1.27"},
  {"job_id":21,"role":"reuse"},
  {"job_id":22,"role":"verification","scope":"unit:shop","environment":"linux-go1.27","step_number":3,"resource_wait_sec":8,"retry_passed_tests":["shop.TestCheckout"]},
  {"job_id":23,"role":"push-only"}
]
```

하나의 job ID에는 한 행만 지정한다. `role`을 생략하면 대기·재시도 자료만 제공할 수 있다. `reuse`는 이전 결과 확인, `push-only`는 push에만 필요한 작업이다.

`verification`은 실제 실행한 검사, 대상, 옵션을 식별하는 `scope`와 도구 버전과 런타임 등 비교에 필요한 `environment`를 함께 제공한다. 해당 job 전체가 그 범위일 때만 `step_number`를 생략한다. 여러 작업이 섞인 job은 GitHub steps의 실제 단계 번호를 지정한다. 위 예제는 PR의 전용 단위 검사와 push의 3번 단계만 비교한다. 한 job에서 공통 부분이 여러 단계로 흩어져 있으면 현재 형식으로 분리해 측정할 수 있는 한 단계만 선언한다.

마지막 시도에서 같은 이름이 하나씩이고 양쪽 검사가 성공했으며 범위, 환경, runner 라벨이 일치할 때만 반복 비용을 표시한다. 실패·취소·누락된 검사, 일부만 받은 job 목록, 서로 다른 범위나 환경은 전체 push를 생략할 근거가 되지 않는다. PR 결과 확인 10초와 패키징 300초는 각각 표시하되, 테스트가 skipped이면 그 310초가 반복 검증 비용에 들어가지 않는다.

`resource_wait_sec`는 job 안에서 실제 측정한 대기 초다. 실행 시간에 이미 포함돼 있어 더하지 않는다. `retry_passed_tests`는 동일한 테스트가 첫 시도에서 실패하고 후속 시도에서 통과한 사실을 로그로 확인했을 때만 기록한다. 비어 있는 목록은 확인한 결과 해당 테스트가 없다는 뜻이고, 생략하면 미상이다. 이 자료는 사용자가 제공한 관측값이며 ADK가 CI 로그를 자동 다운로드하거나 독립적으로 증명하지 않는다.
