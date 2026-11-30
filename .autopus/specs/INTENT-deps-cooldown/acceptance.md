<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 최신 stable이 cooldown 기간 안이면 정착된 버전을 함께 보인다
Given npm 패키지의 최신 stable이 3일 전에 나왔고, 그 이전 stable이 20일 전에 나왔으며, `AUTOPUS_DEPS_COOLDOWN_DAYS`가 설정되어 있지 않다
When 사용자가 `auto deps latest npm:<이름>`을 실행한다
Then 종료 코드 0으로 끝나고, 출력에 최신 버전과 그 배포 시각, 정착된 버전(20일 전 버전)과 그 배포 시각이 나오며, 정착된 버전이 권장 버전으로 표시된다

### AC-2: 최신 stable이 cooldown 기간을 지났으면 최신이 곧 정착된 버전이다
Given PyPI 패키지의 최신 stable이 30일 전에 나왔다
When 사용자가 `auto deps latest pypi:<이름>`을 실행한다
Then 출력에서 정착된 버전과 최신 버전이 같은 버전으로 나오고, 각각의 배포 시각이 보인다

### AC-3: cooldown 경계는 기간이 꽉 찬 시점부터 정착된 것으로 본다
Given 기본 cooldown(7일)에서, crates.io 크레이트의 최신 stable이 정확히 7일(168시간) 전에 나왔다
When 사용자가 `auto deps latest crates:<이름>`을 실행한다
Then 출력에서 최신 버전이 정착된 버전으로 나온다. 같은 조건에서 배포된 지 6일 23시간이 된 버전은 정착된 버전으로 나오지 않는다

### AC-4: 네 생태계 모두 cooldown이 적용된다
Given npm, PyPI, crates.io, Go 모듈에 각각 최신 stable이 cooldown 기간 안에 나온 의존성이 있다
When 사용자가 생태계마다 `auto deps latest <생태계>:<이름>`을 실행한다
Then 네 경우 모두 최신 버전과 배포 시각, 정착된 버전과 배포 시각이 출력된다

### AC-5: 정착된 stable 버전이 하나도 없을 때
Given 어떤 패키지의 stable 버전이 모두 cooldown 기간 안에 나왔다
When 사용자가 `auto deps latest <생태계>:<이름>`을 실행한다
Then 출력에 최신 버전과 배포 시각이 나오고, 정착된 버전이 없다는 것과 cooldown이 끝나는 시점이 함께 나온다

### AC-6: Stop hook은 정착된 버전을 고른 것을 "뒤처짐"으로 막지 않는다
Given 최신 stable은 cooldown 기간 안이라 정착된 버전이 최신보다 릴리스 라인 하나 이상 낮다
When 이번 변경에서 그 의존성을 정착된 버전으로 새로 추가하고 Claude Code 세션이 멈춘다
Then Stop hook이 막지 않고 세션이 정상적으로 끝난다

### AC-7: 정착된 버전보다 뒤처진 버전은 여전히 막는다
Given 정착된 버전이 2.x이고 `version-pin` 표기가 없다
When 이번 변경에서 그 의존성을 1.x로 새로 추가하고 세션이 멈춘다
Then Stop hook이 한 번 막고, 안내 메시지에 의존성 이름과 기준이 되는 정착된 버전이 나온다

### AC-8: cooldown 기간 안의 버전을 새로 고정하면 한 번 막는다
Given 최신 stable이 2일 전에 나왔고 정착된 버전이 따로 있으며, `version-pin` 표기가 없다
When 이번 변경에서 그 의존성을 최신 stable로 새로 추가하고 세션이 멈춘다
Then Stop hook이 막고, 안내 메시지에 의존성 이름, 고른 버전이 cooldown 기간 안이라는 사실, 대신 쓸 정착된 버전이 나온다

### AC-9: cooldown 기간 안의 버전으로 올려도 한 번 막는다
Given 의존성이 이미 정착된 버전으로 고정되어 있다
When 이번 변경에서 그 의존성을 cooldown 기간 안에 나온 버전으로 올리고 세션이 멈춘다
Then Stop hook이 막고 정착된 버전을 쓰라고 안내한다

### AC-10: 이번 변경과 상관없는 의존성은 막지 않는다
Given cooldown 기간 안의 버전이 이번 변경 전부터 이미 고정되어 있다
When 이번 변경에서 그 의존성을 건드리지 않고 세션이 멈춘다
Then Stop hook이 그 의존성 때문에 막지 않는다

### AC-11: `version-pin`으로 의도를 남기면 막지 않는다
Given 이번 변경에서 cooldown 기간 안의 버전을 새로 고정했다
When 변경 안에 `version-pin: <name> <reason>`(예: `version-pin: lodash 기다릴 수 없는 보안 수정`)을 남기고 세션이 멈춘다
Then Stop hook이 막지 않고 세션이 정상적으로 끝난다

### AC-12: 같은 것은 두 번 막지 않는다
Given Stop hook이 어떤 의존성 버전 때문에 한 번 막았다
When 그 의존성과 버전을 바꾸지 않은 채 세션이 다시 멈춘다
Then Stop hook이 같은 의존성 버전 때문에 다시 막지 않는다

### AC-13: 환경 변수로 기간을 바꾼다
Given `AUTOPUS_DEPS_COOLDOWN_DAYS=3`이고, 최신 stable이 4일 전에 나왔다
When 사용자가 `auto deps latest <생태계>:<이름>`을 실행하고, 이번 변경에서 그 버전을 새로 고정한 뒤 세션이 멈춘다
Then 출력에서 최신 버전이 정착된 버전으로 나오고, Stop hook은 cooldown 때문에 막지 않는다

### AC-14: 환경 변수를 0으로 두면 cooldown이 꺼진다
Given `AUTOPUS_DEPS_COOLDOWN_DAYS=0`이고, 최신 stable이 1시간 전에 나왔다
When 사용자가 `auto deps latest <생태계>:<이름>`을 실행하고, 이번 변경에서 그 버전을 새로 고정한 뒤 세션이 멈춘다
Then 최신 버전이 권장 버전으로 나오고, Stop hook은 cooldown 때문에 막지 않으며, "최신보다 뒤처짐" 판정은 최신 stable을 기준으로 한다

### AC-15: 환경 변수 값이 잘못되었을 때
Given `AUTOPUS_DEPS_COOLDOWN_DAYS`가 `abc`나 `-1`처럼 0 이상의 정수가 아닌 값이다
When 사용자가 `auto deps latest <생태계>:<이름>`을 실행한다
Then 값이 잘못되었다는 경고가 나오고, 기본값 7일로 동작한 결과가 출력된다

### AC-16: 배포 시각을 모르면 경고만 하고 막지 않는다
Given 레지스트리 조회가 실패하거나 사설 레지스트리라서 의존성의 배포 시각을 알 수 없다
When 사용자가 `auto deps latest <생태계>:<이름>`을 실행하고, 이번 변경에서 그 의존성을 새로 고정한 뒤 세션이 멈춘다
Then `auto deps latest` 출력과 Stop hook 출력에 배포 시각을 몰라 cooldown을 확인하지 못했다는 경고가 나오고, Stop hook은 cooldown 때문에 막지 않는다

### AC-17: 컨테이너 이미지와 툴체인은 cooldown 대상이 아니다
Given 이번 변경에서 컨테이너 이미지 태그나 go, node, python 툴체인 버전을 2일 전에 나온 버전으로 올렸다
When 세션이 멈춘다
Then Stop hook이 cooldown 때문에 막지 않고, cooldown 관련 경고도 나오지 않는다
