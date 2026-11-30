<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 프로젝트 입력 파일로 재생하고 바뀐 판정을 요약
Given 작업 트리의 분류 코드가 base 커밋과 달라 입력 `ls -la`의 판정이 `allow`에서 `deny`로 바뀌고, 다른 두 입력의 판정은 그대로인 저장소와, 세 입력을 한 줄에 하나씩 담은 파일 `inputs.txt`가 있다
When 사용자가 `auto qa replay --input inputs.txt --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이고, 출력에 입력 수 3, 판정이 바뀐 입력 수 1, 전이 `allow → deny` 1건, 그 전이 아래 첫 단어 `ls` 묶음 1건, 예시 `ls -la`가 나온다

### AC-2: 판정이 바뀐 입력이 없을 때
Given 작업 트리와 base에서 드라이버가 모든 입력에 같은 판정을 내는 저장소와 입력 파일이 있다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이고, 출력에 전체 입력 수와 바뀐 입력 수 0이 나오며, 전이는 하나도 나오지 않는다

### AC-3: 기본 입력 출처는 이 기계의 세션 기록에 남은 Bash 명령(중복 제거)
Given 이 기계의 Claude Code 세션 기록에 Bash 명령 `git status`가 세 번, `go test ./...`가 한 번 남아 있고, 다른 Bash 명령은 없다
When 사용자가 `--input` 없이 `auto qa replay --driver '<입력을 그대로 기록하는 드라이버>'`를 실행한다
Then 출력의 입력 수는 2이고, 드라이버가 받은 입력은 `git status` 한 번과 `go test ./...` 한 번이다

> 2026-11-30 리뷰 반영: 기본 입력은 이 저장소와 그 worktree에서 실행된 명령만이다(기록의 `cwd`). 다른 프로젝트의 명령이 세션 출력으로 모델 제공자에게 가지 않게 하려는 것으로, 모든 프로젝트는 `--all-projects`로 읽는다.

### AC-4: --input 파일의 각 줄이 입력 하나가 된다
Given 서로 다른 명령 5줄이 담긴 입력 파일이 있고, 세션 기록에는 다른 명령도 많이 남아 있다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 출력의 입력 수는 5이고, 세션 기록에만 있는 명령은 예시에 나오지 않는다

### AC-5: 드라이버는 JSON 문자열 입력을 한 줄에 하나씩 받는다
Given 표준 입력으로 받은 줄을 그대로 파일에 적는 드라이버와, 큰따옴표·역슬래시가 든 명령과 `git commit -F - <<EOF` 로 시작해 여러 줄로 이어지는 heredoc 명령이 담긴 입력이 있다
When 사용자가 그 드라이버로 `auto qa replay`를 실행한다
Then 드라이버가 기록한 파일은 입력마다 한 줄이고, 각 줄은 원래 명령을 JSON 문자열로 바꾼 것이다(줄바꿈은 `\n`, 큰따옴표는 `\"`로 이스케이프되어 여러 줄 명령도 한 줄이 된다)

### AC-6: 드라이버 출력은 입력 순서와 같은 순서로 맞춰진다
Given 입력 `a`, `b`, `c`에 대해 작업 트리 드라이버는 `x`, `y`, `z`를, base 드라이버는 `x`, `z`, `z`를 낸다
When 사용자가 `auto qa replay`를 실행한다
Then 출력에는 바뀐 입력 수 1과 전이 `z → y` 1건이 나오고, 그 예시는 `b`다

### AC-7: 기본 base는 기본 원격 브랜치와의 merge-base
Given 기본 원격 브랜치에서 갈라진 뒤 커밋이 몇 개 쌓였고, 판정을 바꾼 커밋은 갈라진 뒤에 들어간 브랜치가 있다
When 사용자가 `--base` 없이 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 출력의 전이는 갈라진 지점의 커밋과 지금 작업 트리를 비교한 결과이고, 비교에 쓴 base 커밋이 출력에 나온다

### AC-8: --base로 비교할 커밋을 지정한다
Given 판정을 바꾼 커밋 C가 있고, 그 부모 커밋은 P다
When 사용자가 `auto qa replay --base P --input <파일> --driver '<드라이버 명령>'`을 실행한 뒤 `--base C`로 다시 실행한다
Then 첫 실행에는 C에서 들어온 전이가 나오고, 두 번째 실행에는 그 전이가 나오지 않는다

### AC-9: base 실행은 저장소에 흔적을 남기지 않는다
Given 커밋하지 않은 변경이 있는 저장소에서 실행 전 `git status --porcelain`, `git worktree list`, `git branch --list`, `git stash list`의 출력을 저장해 두었다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행하고 끝난다
Then 네 명령의 출력이 실행 전과 같고, 작업 트리의 파일 내용도 바뀌지 않았다

### AC-10: base에서 드라이버가 실패하면 지금 판정의 분포만 보인다
Given 드라이버가 쓰는 기능이 작업 트리에만 있어 base에서는 드라이버가 0이 아닌 코드로 끝난다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이고, 출력에 base에서 드라이버가 실패해 비교할 수 없다는 안내, 입력 수, 지금 판정별 입력 개수가 나오며, 전이는 나오지 않는다

### AC-11: 드라이버 출력 줄 수가 입력 수와 다르면 오류
Given 입력이 3개인데 작업 트리나 base 중 한쪽의 드라이버가 2줄만 낸다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이 아니고, 오류 메시지에 입력 수 3과 출력 줄 수 2가 나오며, 요약은 나오지 않는다

### AC-12: 작업 트리에서 드라이버가 실패하면 오류
Given 지금 작업 트리에서 드라이버가 0이 아닌 코드로 끝난다
When 사용자가 `auto qa replay --input <파일> --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이 아니고, 오류 메시지에 작업 트리에서 드라이버가 실패했다는 내용이 나온다

### AC-13: --driver 없이 실행하면 오류
Given 아무 저장소에서
When 사용자가 `auto qa replay --input <파일>`을 `--driver` 없이 실행한다
Then 종료 코드는 0이 아니고, 메시지에 `--driver`가 필요하다는 내용이 나온다

### AC-14: 없는 입력 파일은 오류
Given 경로 `missing.txt`에 파일이 없다
When 사용자가 `auto qa replay --input missing.txt --driver '<드라이버 명령>'`을 실행한다
Then 종료 코드는 0이 아니고, 메시지에 `missing.txt`를 읽을 수 없다는 내용이 나온다

### AC-15: 첫 단어별 묶음과 예시 개수
Given 전이 `allow → deny`에 해당하는 입력이 `git` 로 시작하는 것 7개, `go` 로 시작하는 것 2개다
When 사용자가 `auto qa replay`를 실행한다
Then 출력의 `allow → deny` 아래에 `git` 7건, `go` 2건 묶음이 나오고, 예시는 몇 개만 보이며 해당 입력 9개를 모두 나열하지는 않는다

### AC-16: 예시는 한 줄로 잘린다
Given 판정이 바뀐 입력이 `git commit -F - <<EOF` 로 시작해 여러 줄로 이어지는 heredoc 명령이다
When 사용자가 `auto qa replay`를 실행한다
Then 그 입력의 예시는 출력에서 한 줄만 차지하고, heredoc 본문의 다음 줄들은 예시 아래 줄로 넘어가지 않는다

### AC-17: 긴 토큰처럼 보이는 문자열은 가려진다
Given 판정이 바뀐 입력이 `curl -H "Authorization: Bearer ghp_A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6Q7r8" https://example.com`이다
When 사용자가 `auto qa replay`를 실행한다
Then 출력 어디에도 `ghp_A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6Q7r8`가 그대로 나오지 않고, 그 자리가 가려졌다는 표시가 보이며, `curl`은 예시와 첫 단어 묶음에 그대로 보인다

### AC-18: Stop hook 리뷰 지시에 재생 확인 문장이 들어간다
Given Autopus ADK 하네스가 켜진 세션에서 Stop hook이 리뷰 지시를 보낸다
When 사용자가 그 리뷰 지시 내용을 본다
Then 지시에는 변경이 사용자나 세션이 만든 입력(셸 명령 등)을 분류하거나 파싱하면 리뷰어가 작은 드라이버를 만들어 `auto qa replay`로 바뀐 판정을 확인하라는 문장이 들어 있다
