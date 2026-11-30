사용자 요청: "https://github.com/yc-software/qm 여기서 우리가 해볼만 적용할게 있을까?" 이어서 고른 것: "의존성 cooldown".

qm은 `.npmrc`에 `min-release-age=7`을 두어, 나온 지 7일이 안 된 npm 버전이 lockfile에 들어가지 않게 한다. 공급망 공격(악성 버전 배포)은 대개 배포 직후 며칠 안에 드러나서 회수된다.

Autopus ADK에는 이미 `auto deps latest <생태계>:<이름>`(최신 stable 조회)과, Claude Code Stop hook이 이번 변경에서 새로 추가하거나 올린 의존성이 최신 stable보다 릴리스 라인 하나 이상 뒤처지면 한 번 막는 검사가 있다(`version-pin: <name> <reason>`으로 의도를 남기면 통과).

만들 것: 라이브러리 의존성(npm, PyPI, crates.io, Go 모듈)에 cooldown을 더한다.
- 최신 stable이 나온 지 cooldown 기간(기본 7일)이 안 됐으면, 그 기간이 지난 가장 새 stable 버전("정착된 버전")을 권한다. `auto deps latest`는 최신 버전과 그 배포 시각, 정착된 버전과 그 배포 시각을 보인다.
- Stop hook의 "최신보다 뒤처짐" 판정은 정착된 버전을 기준으로 해서, cooldown 때문에 낮은 버전을 고른 것을 막지 않는다.
- Stop hook은 이번 변경이 cooldown 기간 안에 나온 버전을 새로 고정하거나 그 버전으로 올리면 한 번 막고, 정착된 버전을 쓰라고 안내한다. `version-pin: <name> <reason>`(예: 기다릴 수 없는 보안 수정)이 있으면 막지 않는다. 같은 것은 두 번 막지 않는다.
- 기간은 환경 변수 `AUTOPUS_DEPS_COOLDOWN_DAYS`로 바꾸고, 0이면 끈다. 설정 파일 키는 만들지 않는다.
- 배포 시각을 모르면(조회 실패, 사설 레지스트리) 막지 않고 경고만 한다. 컨테이너 이미지와 툴체인(go, node, python)은 대상이 아니다.
