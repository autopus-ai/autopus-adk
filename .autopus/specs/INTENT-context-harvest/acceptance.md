<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 에이전트가 repo 사실을 기억에 쓰면 repo 사실 제안이 생긴다
Given auto context가 켜진 repo에서 Claude Code 세션이 진행 중이다
When 에이전트가 auto memory에 이 repo에 대한 사실을 쓴다(예: "이 repo의 e2e 테스트는 바이너리를 먼저 빌드해야 한다")
Then 기존 auto context 제안 저장소에 그 사실이 담긴 새 제안이 "승인 대기" 상태로 나타나고, 제안에는 기억을 쓴 순간에서 나왔다는 출처가 함께 기록된다

### AC-2: 머신 사실과 개인·작업방식 기억은 repo 제안이 되지 않는다
Given auto context가 켜진 repo에서 Claude Code 세션이 진행 중이다
When 에이전트가 이 머신에만 해당하는 사실(예: 로컬 도구 설치 경로)이나 개인·작업방식 기억(예: "사용자는 짧은 답을 선호한다")을 auto memory에 쓴다
Then 제안 저장소에 그 내용으로 된 새 제안이 생기지 않는다

### AC-3: Stop hook이 막은 순간에 제안이 생긴다
Given auto context가 켜진 repo에서 에이전트 세션이 진행 중이다
When Stop hook이 에이전트의 종료를 막는다
Then 막힌 이유를 바탕으로 한 repo 사실 제안이 제안 저장소에 "승인 대기" 상태로 나타나고, 출처는 Stop hook 차단으로 기록된다

### AC-4: CI가 실패한 순간에 제안이 생긴다
Given auto context가 켜진 repo가 있다
When 이 repo의 CI 실행이 실패한다
Then 실패 원인을 바탕으로 한 repo 사실 제안이 제안 저장소에 "승인 대기" 상태로 나타나고, 출처는 CI 실패(해당 실행 식별 정보 포함)로 기록된다

### AC-5: 수확한 제안도 기존 승인 흐름을 거쳐야 공유 사실이 된다
Given AC-1, AC-3, AC-4 가운데 하나로 수확된 제안이 승인 대기 중이다
When 사람이 승인하지 않았거나 독립 검사를 통과하지 못했다
Then 그 제안은 .autopus/context/의 공유 사실에 나타나지 않고, 사람이 승인하고 독립 검사도 통과한 뒤에만 공유 사실로 나타난다

### AC-6: 모든 제안에 사다리 라벨이 붙는다
Given 제안 저장소에 제안이 있다(수확된 제안과 기존 경로로 만든 제안 모두)
When 사용자가 제안 목록이나 제안 하나를 조회한다
Then 제안마다 오를 수 있는 가장 높은 칸(없앤다 / 강제한다 / 알린다 / 기억한다 중 하나)과 그 칸으로 올리는 방법이 표시된다

### AC-7: 모든 공유 사실에 사다리 라벨이 붙는다
Given .autopus/context/에 승인된 공유 사실이 있다(이번 변경 전에 있던 사실 포함)
When 사용자가 공유 사실을 조회하거나 파일 내용을 연다
Then 사실마다 오를 수 있는 가장 높은 칸과 그 방법이 표시된다

### AC-8: 칸이 올라가 사라진 사실을 센다
Given 공유 사실 하나가 "알린다" 칸에 있고 라벨에 "강제한다" 또는 "없앤다" 칸으로 올리는 방법이 적혀 있다
When 그 방법대로 함정을 없애거나 검사로 막은 뒤 그 사실이 공유 사실에서 빠진다
Then 사용자가 볼 수 있는 집계에서 "칸이 올라가 사라진 사실" 수가 1 늘어나고, 그냥 지운 사실이나 새로 쌓인 사실은 이 수에 들어가지 않는다

### AC-9: Claude Code가 아닌 플랫폼에서도 세션 색인이 로드된다
Given .autopus/context/에 공유 사실이 있는 repo가 있다
When Codex, Antigravity, OpenCode, OMP 중 어느 플랫폼에서든 새 세션을 시작한다
Then 그 세션의 에이전트가 처음부터 공유 사실 색인을 받은 상태여서, 사실 내용을 묻자 따로 파일을 열라는 지시 없이 색인에 있는 사실로 답한다

### AC-10: CI가 Makefile target으로 준비하는 테스트를 실패로 보고하지 않는다
Given CI가 Makefile target으로 바이너리를 먼저 빌드한 뒤 돌리는 e2e 테스트가 있는 repo가 있다
When probe가 그 테스트를 검사한다
Then probe 출력에서 그 테스트가 실패로 나오지 않고, 어느 Makefile target으로 준비하는지 적힌 "CI는 이렇게 준비한다" 사실로 보고된다

### AC-11: 준비를 마친 뒤에도 정말 실패하는 테스트는 여전히 실패로 보고한다
Given CI가 하는 준비(Makefile target)를 마쳐도 실패하는 테스트가 있다
When probe가 그 테스트를 검사한다
Then probe 출력에서 그 테스트가 실패로 보고되고, "CI는 이렇게 준비한다" 사실로 바뀌어 보고되지 않는다
