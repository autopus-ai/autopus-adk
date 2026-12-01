<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: context scan이 CI와 로컬 검증의 차이를 사실 제안으로 보여준다
Given CI 설정과 로컬 검증 방법(예: Makefile, package 스크립트)이 서로 다른 단계를 실행하는 repo가 있다
When 사용자가 그 repo에서 `auto context scan`을 실행한다
Then 명령이 종료 코드 0으로 끝난다
Then 출력에 "CI에서는 실행되지만 로컬 검증에서는 빠지는 단계" 같은 차이가 사실 하나당 한 항목으로 제안된다
Then 각 제안에 근거가 된 파일 경로와 위치가 증거로 붙어 있다

### AC-2: scan은 제안만 하고 repo의 맥락 저장소는 바꾸지 않는다
Given `.autopus/context/` 안의 파일 목록과 내용을 미리 기록해 둔 repo가 있다
When 사용자가 `auto context scan`을 실행하고 제안을 승인하지 않는다
Then 실행 뒤 `.autopus/context/` 안의 파일 목록과 내용이 실행 전과 같다

### AC-3: CI 설정이 없는 repo에서 scan은 비교할 대상이 없다고 알린다
Given CI 설정 파일이 하나도 없는 repo가 있다
When 사용자가 `auto context scan`을 실행한다
Then 출력에 CI 설정을 찾지 못해 CI와 로컬의 차이를 비교할 수 없다는 내용이 나온다
Then CI와 로컬의 차이를 다루는 사실 제안이 하나도 나오지 않는다
Then 명령이 종료 코드 0으로 끝난다

### AC-4: context probe가 검증을 실제로 한 번 실행하고 관찰한 내용을 제안한다
Given 로컬 검증 명령에 건너뛰는 테스트, 오래 걸리는 단계, 특정 환경변수나 도구가 있어야 하는 단계가 있는 repo가 있다
When 사용자가 그 repo에서 `auto context probe`를 실행한다
Then 출력에 실제로 실행한 검증 명령이 표시된다
Then 출력에 건너뛴 테스트, 단계별 소요 시간, 환경에 의존하는 부분이 각각 사실 제안으로 나온다
Then 각 제안에 관찰 증거(실행 출력의 해당 줄, 측정한 시간 등)가 붙어 있다
Then 실행 뒤 `.autopus/context/` 안의 내용이 실행 전과 같다

### AC-5: 검증 명령이 실패해도 probe는 관찰 결과를 보고한다
Given 로컬 검증 명령이 실패하거나 끝까지 돌지 못하는 repo가 있다
When 사용자가 `auto context probe`를 실행한다
Then 출력에 검증 명령이 실패했다는 사실과 실패한 단계가 나온다
Then 실패하기 전까지 관찰한 skip·시간·환경 의존 내용은 그대로 사실 제안으로 나온다

### AC-6: 증거나 검사가 없는 설명형 내용은 사실로 제안되지 않는다
Given README에 "이 프로젝트는 깔끔한 코드를 지향한다"처럼 검증할 수 없는 설명만 있고, CI 설정에 로컬에서 빠지는 lint 단계가 있는 repo가 있다
When 사용자가 `auto context scan`을 실행한다
Then lint 단계 차이는 증거가 붙은 사실 제안으로 나온다
Then 검증할 수 없는 설명 문장은 사실 제안으로 나오지 않는다

### AC-7: 승인한 사실은 사실 하나당 파일 하나로 repo에 저장되고 색인에 추가된다
Given scan이나 probe가 사실 제안 두 개를 보여준 상태다
When 사용자가 두 제안을 모두 승인한다
Then `.autopus/context/` 아래에 새 파일이 정확히 두 개 생기고, 파일마다 사실 하나와 그 증거나 검사가 들어 있다
Then `.autopus/context/`의 색인에 두 사실이 한 줄씩 추가되고, 각 줄이 해당 파일을 가리킨다

### AC-8: 거절한 제안은 repo에 들어가지 않는다
Given scan이나 probe가 사실 제안 하나를 보여준 상태다
When 사용자가 그 제안을 거절한다
Then `.autopus/context/` 아래에 그 사실의 파일이 생기지 않는다
Then 색인에 그 사실이 추가되지 않는다

### AC-9: 검사가 통과한 사실은 사람 승인 없이도 들어간다
Given 실행할 수 있는 검사가 붙은 사실 제안이 있다
When 그 검사를 실행해 통과한다
Then 그 사실이 `.autopus/context/` 아래에 파일 하나로 저장되고 색인에 추가된다
Then 출력에 그 사실이 사람 승인이 아니라 검사 통과로 들어갔다는 내용이 나온다
Then 검사가 실패한 사실 제안은 저장되지 않고 출력에 검사 실패로 표시된다

### AC-10: 머신에만 해당하는 사실은 repo에 저장되지 않는다
Given probe가 사용자 머신에서만 성립하는 사실(예: 특정 홈 디렉터리 경로, 이 머신에만 설치된 도구 버전)을 관찰했다
When 사용자가 `auto context probe`를 실행하고 제안을 확인한다
Then 그 사실은 출력에 머신 전용이라고 표시된다
Then 사용자가 승인을 시도해도 `.autopus/context/` 아래에 그 사실의 파일이 생기지 않고 색인에도 추가되지 않는다

### AC-11: 에이전트 세션에는 색인만 항상 로드된다
Given `.autopus/context/`에 승인된 사실 파일들과 색인이 있는 repo가 있다
When 사용자가 그 repo에서 에이전트 세션을 새로 시작한다
Then 세션에 로드된 맥락에 색인 내용이 들어 있다
Then 개별 사실 파일의 본문은 세션 시작 시점에 로드된 맥락에 들어 있지 않다

### AC-12: 세 repo에서 첫날 발견할 수 있는 사실 19개 중 12개 이상을 다시 찾는다
Given 워크스페이스의 세 repo와, 첫날 발견할 수 있는 사실 19개를 적은 기준 목록이 있다
When 세 repo에서 각각 `auto context scan`과 `auto context probe`를 실행한다
Then 세 repo에서 나온 사실 제안을 합치면 기준 목록 19개 중 12개 이상과 일치한다
Then 기준 목록의 각 사실이 찾혔는지 여부를 사실별로 확인할 수 있는 결과가 나온다
