# CI 병목 진단

`auto ci report`는 PR에서 기다린 경과 시간과 여러 러너가 사용한 시간의 합계를 구분한다. 예를 들어 같은 시각에 시작한 120초짜리 작업 두 개는 120초 뒤에 끝나지만 러너 시간은 240초다. `--json`으로 표 전체를 받는다.

```sh
auto ci report --workflow ci.yaml --since 14d --json
auto ci report --job-evidence jobs.json --workflows-dir .github/workflows
```

## 대기가 길 때

- `critical_paths`는 성공한 첫 시도에서 마지막에 끝난 작업부터 `needs`의 선행 작업 중 가장 늦게 끝난 작업을 거슬러 올라간다. `jobs`는 이 경로의 실행 순서다. `run_sec`는 경로에서 실행한 작업의 소요 시간 합계이고 `elapsed_sec`는 워크플로 시작부터 마지막 완료까지의 시간이다. 두 값 사이에는 배정 지연과 작업 간 유휴 시간이 있을 수 있다.
- `durations_sec`에는 작업별 초가, `gates`에는 선행 작업과 최종 완료자가 나온다. `lead_sec`는 가장 늦은 두 선행 작업의 종료 시각 차이다. 하나만 있으면 null이고 동률은 0이다. 동률일 때 대표 경로 하나를 표시한다. 이 차이가 예상 절감 시간은 아니다.
- 이 분석은 린트에 사용한 워크플로 정의와 실행 시각을 대조한다. 과거 실행의 원본 YAML이나 브랜치의 병합 조건까지 확인하지는 않는다. 이름·시각·선행 관계가 맞지 않거나 누락된 작업, 건너뛴 작업, 중복 이름, 복합·동적 행렬이 있으면 해당 경로를 제외한다. 단일 정적 행렬의 기본 이름과 `matrix.<축>`, `strategy.job-index`, `strategy.job-total`을 포함한 이름을 지원한다. 다른 저장소는 해당 워크플로를 `--workflows-dir`로 명시한다.
- `shard_stats`는 `shard` 또는 `shards` 축별로 각 실행의 소요 시간, 가장 오래 실행된 샤드, 최장·최단 차이와 합계를 보여 준다. 시작이 늦은 샤드가 가장 오래 실행된 샤드와 다를 수 있다. 과거 실행 시간에 따른 배분을 시험할 때는 모든 검사가 정확히 한 번 실행되는지도 확인한다.

## 러너 사용량이 클 때

`repeated_setup`은 같은 성공한 실행의 여러 job에 반복되는 checkout, setup, install, 캐시 복원, 샤드 계획 등의 단계 이름을 찾는다. `count`회, `jobs`개 작업, `seconds`초와 성공한 job의 합산 시간에서 차지하는 비율 `job_share`를 함께 본다. 이름이 같아도 입력과 실행 환경은 다를 수 있다. 같은 신뢰 범위에서 준비를 공유한 경우와 각자 준비한 경우의 전송 시간, 이후 빌드에 미친 영향까지 비교한다.

[Job 실행 기록](ci-reuse.md)의 선택 필드를 다음처럼 추가할 수 있다. 측정 단위는 초다.

```json
[
  {
    "job_id": 101,
    "package_seconds": {"pkg/shop": 72},
    "test_seconds": {"pkg/shop.TestAccept": 41},
    "cache_trials": [{"name": "dependencies", "restore_sec": 28, "rebuild_sec": 7.5}]
  }
]
```

- `task_timings`는 측정한 패키지와 테스트를 긴 순서로 보여 준다. 테스트는 패키지까지 포함한 고유 이름으로 기록한다. 서로 시간이 겹칠 수 있어 합산하지 않는다.
- `cache_comparisons`는 같은 입력·환경에서 측정한 복원과 재생성의 차이를 표시한다. `delta_sec = restore_sec - rebuild_sec`이므로 예시에서 재생성이 20.5초 빨랐다. 한쪽 값만 있으면 입력 오류다. 실제 캐시 정책 변경 전에는 적중률, 저장 시간과 전송 비용을 포함해 반복 검증한다.
- 시간 자료를 제공하지 않으면 빈 진단 표로 남긴다. 원본 로그를 내려받지 않으며 관측값에 표본 배수를 곱해 절감액을 예측하지 않는다. 동일한 작업량과 필수 검사 조건에서 경과 시간 p50·p90, 누적 작업 시간과 재시도율을 전후 비교한다.

[Linear의 CI 개선 사례](https://linear.app/now/ci-bottleneck-reworked)를 참고해 선행 작업 지연, 반복 준비, 샤드 편차, 캐시 실측을 분리했다.
