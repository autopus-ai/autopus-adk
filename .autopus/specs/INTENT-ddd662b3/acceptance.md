<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 세 종류의 세션 로그를 한 번에 검색
Given Claude, Codex, omp 세션 로그가 각각 하나 이상 있고, 그중 한 로그에만 문자열 "deploy-checklist"가 들어 있다
When 사용자가 세션 로그 검색 명령에 검색어 "deploy-checklist"를 넣어 실행한다
Then 명령은 종료 코드 0으로 끝나고, 출력의 각 결과 줄에는 출처(Claude/Codex/omp), 세션 식별자, 일치한 내용이 보이며, 그 문자열이 든 로그에서만 결과가 나온다

### AC-2: 결과에서 비밀값을 가림
Given 어떤 세션 로그의 한 줄에 검색어 "curl"과 API 키 형태의 비밀값(예: "sk-ant-api03-..." 또는 "Authorization: Bearer ...")이 함께 들어 있다
When 사용자가 "curl"로 검색한다
Then 그 줄이 결과에 나오지만 비밀값 원문은 출력 어디에도 없고, 그 자리에 가려졌다는 표시가 보인다

### AC-3: 비밀값 자체로는 검색되지 않음
Given 어떤 세션 로그에 비밀값 "sk-ant-api03-EXAMPLESECRET"가 들어 있다
When 사용자가 "sk-ant-api03-EXAMPLESECRET"로 검색한다
Then 비밀값 원문이 담긴 결과는 하나도 나오지 않고, 출력 어디에도 그 문자열이 보이지 않는다

### AC-4: 출처를 하나로 좁혀 검색
Given Claude 로그와 Codex 로그 모두에 "migration"이 들어 있다
When 사용자가 출처를 Codex로 지정하고 "migration"으로 검색한다
Then 결과에는 Codex 로그 것만 나오고 Claude나 omp 로그 결과는 없다

### AC-5: 큰 로그 파일도 매번 처음부터 훑지 않고 검색
Given 100MB~600MB 크기의 세션 로그 파일이 여럿 있고, 이미 한 번 검색을 해 두었다
When 사용자가 다른 검색어로 다시 검색한다
Then 명령은 종료 코드 0으로 끝나고, 같은 파일들을 직접 grep으로 훑는 것보다 눈에 띄게 빨리 결과를 낸다

### AC-6: 새로 생긴 로그 내용도 검색에 잡힘
Given 첫 검색 이후 새 세션 로그가 생기거나 기존 로그 끝에 "fresh-marker-123"이 덧붙었다
When 사용자가 "fresh-marker-123"으로 검색한다
Then 사용자가 따로 다른 명령을 실행하지 않아도 새로 붙은 그 내용이 결과에 나온다

### AC-7: 일치하는 내용이 없을 때
Given 어느 세션 로그에도 "zzz-no-such-text"가 없다
When 사용자가 "zzz-no-such-text"로 검색한다
Then 출력에 결과가 없다는 안내가 나오고, 명령은 오류로 끝나지 않는다

### AC-8: 로그 위치가 없을 때
Given 세 종류 중 하나(예: omp)의 세션 로그 위치가 없거나 비어 있다
When 사용자가 검색어로 검색한다
Then 나머지 출처의 결과는 그대로 나오고, 없는 출처는 로그를 찾지 못했다는 안내로 표시된다

### AC-9: 잘못된 사용
Given 사용자가 세션 로그 검색 명령을 쓸 수 있다
When 사용자가 검색어 없이 실행하거나, Claude/Codex/omp가 아닌 출처를 지정한다
Then 명령은 0이 아닌 종료 코드로 끝나고, 올바른 사용법이나 허용되는 출처 목록을 출력한다
