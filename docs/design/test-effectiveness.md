# 테스트가 어떤 회귀를 잡는가

[이슈 #505](https://github.com/autopus-ai/autopus-adk/issues/505)에서 다룬 문제는 실행한 줄을 늘려도 잘못된 결과를 놓칠 수 있다는 점이다. 예를 들어 `Eligible(18)`을 두 번 호출해 결과끼리 비교하면 판정을 뒤집어도 두 결과는 같다. 경계가 만 18세라면 17세 거절과 18세 허용을 각각 확인한다.

## 근거와 채택한 원칙

- [Martin Fowler, Test Coverage](https://martinfowler.com/bliki/TestCoverage.html)는 목표치를 채우면서 결함을 놓치는 위험을 설명한다. ADK는 전체 비율, 테스트 종류별 할당량, 자동 생성된 SPEC의 수치 목표를 없앴다.
- [Google Testing Blog, Code Coverage Best Practices](https://testing.googleblog.com/2020/08/code-coverage-best-practices.html)는 모든 팀에 같은 수치를 적용하기보다 코드의 중요도와 변경 범위를 고려하도록 권한다. CI에서 합산 수치와 함수별 보고서를 남긴다. 검토자는 변경된 권한 검사, 잘못된 입력, 경계와 실패 시 부작용부터 확인한다.
- [Google Research, State of Mutation Testing at Google](https://research.google/pubs/state-of-mutation-testing-at-google/)은 비용과 잡음을 줄이기 위해 변경한 코드에서 검토할 변이를 선별한다. ADK는 의심되는 판정에만 격리된 오류를 주입한다. 변이 탐지율도 목표치로 삼지 않는다.

## 프로젝트 설정과 업데이트

`workflow.coverage_threshold` 생략과 0은 측정·보고 전용이다. 양수(1–100)는 프로젝트가 선택한 기준으로 유지한다. 파이프라인은 해당 기준에 미달할 때만 학습 기록을 남긴다. 별도 워크플로 스키마에 양수 기준을 넣은 경우 해당 수치 검사도 유지한다. ADK 자체 CI는 비율과 무관하게 테스트 실패, race, 샤드·프로파일 누락을 차단하고 `coverage-report`에 함수별 실행 비율을 남긴다.

구버전이 써 둔 85와 사람이 선택한 85는 파일에서 구분할 수 없다. 업데이트로 양수를 자동 삭제하지 않는다. 기존 프로젝트가 기본 정책을 채택하려면 기존 `workflow` 안에서 `coverage_threshold: 0`으로 바꾸거나 새 버전에서 키를 제거한다. 새 바이너리로 `auto update --local --yes`를 실행해 관리되는 지침을 갱신한다. 별도로 선택한 야간 회귀 검사와 외부 CI 설정은 유지된다.

## 변경을 검증하는 순서

1. 사용자가 의존하는 결과와 실패 조건을 적는다. 같은 회귀를 잡는 테스트가 있다면 재사용한다. 명세와 무관한 문자열이나 구현 세부사항을 고정하지 않는다.
2. 프로젝트 테스트를 실행한다. Go에서는 `go test -coverprofile=coverage.out ./...`과 `go tool cover -func=coverage.out`으로 미실행 경로를 찾을 수 있다. `auto debt check --coverprofile coverage.out --entrypoint <모듈/파일.go:선언줄>`은 해당 함수가 실행됐는지 확인한다. 실행만으로 결과 검증을 입증할 수 없다.
3. 기준선이 있는 저장소에서 `auto debt check --tests-only --base <ref>`로 신규 무단정·상시 skip을 검사한다. 일반 `auto debt check`도 같은 검사를 포함한다. Go에서는 단순한 판정 함수에 같은 리터럴을 넣은 호출끼리 비교하거나 고정 입력 슬라이스의 길이만 확인하는 단일 실패 조건도 찾는다. 복잡한 자료 흐름, 상태 변경 함수, 다른 언어의 자기 비교까지 판별하지는 않는다. 순환 테스트 후보는 검토용으로 보고한다.
4. 두 레지스트리가 같은 상품 코드 상수를 참조한다면 한쪽을 정답으로 쓰지 않는다. 계약에서 가져온 독립적인 코드와 도메인을 대조한다. 허용 목록은 독립적인 기대 집합과 양방향으로 비교하고 미등록 코드의 실제 거절도 확인한다. 상수 오타와 허용 목록에 잘못된 항목을 추가하는 두 오류를 따로 주입한다.
5. Go의 특정 결함은 `auto verify red --package ./pkg/shop --test TestAllowed --overlay pkg/shop/rules.go=/tmp/broken.go --expect 'unexpected code'`처럼 격리된 사본으로 확인한다. 정상 통과, 의도한 단정 실패, 원본 재실행 통과를 확인한다. 컴파일 실패, 준비 오류, 시간 초과, skip은 탐지 성공으로 세지 않는다. 변경한 Go 코드에 추가 조사가 필요하면 `auto verify mutate --base <ref> --test-value`로 어떤 테스트가 어떤 변이를 놓쳤는지 확인한다. 동등한 변이와 미완료 실행은 검토할 때 구분한다. 실제 계약 위반을 놓쳤다면 해당 단정을 보완한다.
