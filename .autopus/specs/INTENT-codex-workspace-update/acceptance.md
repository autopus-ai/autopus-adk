<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 여러 줄 Context7 args를 유지하며 워크스페이스 업데이트
Given Codex 프로젝트 설정에 Context7 args가 여러 줄로 작성되어 있고 설정이 유효하다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 명령이 종료 코드 0으로 완료되고 설정 파일에는 Context7 args가 한 번만 존재하며 기존 인수의 값과 순서가 유지되고 설정이 유효하다.

### AC-2: 반복 업데이트 시 중복 방지
Given 여러 줄 Context7 args가 있는 Codex 프로젝트에서 워크스페이스 업데이트가 정상적으로 완료되었다.
When 사용자가 `auto update --workspace`를 다시 실행한다.
Then 명령이 종료 코드 0으로 완료되고 Context7 args의 선언 횟수와 인수의 값 및 순서가 이전 실행 결과와 동일하다.

### AC-3: 정상 사용자 설정 보존
Given Codex 프로젝트에 사용자가 직접 지정한 정상적인 Context7 설정과 그 밖의 사용자 설정이 있다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 업데이트된 설정 파일에서 기존 사용자 설정이 삭제되거나 값이 변경되지 않으며 설정이 유효하다.

### AC-4: 매니페스트에 기록된 0.60.8 손상 파일 복구
Given 매니페스트에 0.60.8 버전으로 기록된 Codex 프로젝트 설정 파일이 Context7 args 중복으로 손상되었고 원래 인수를 명확히 식별할 수 있다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 명령이 종료 코드 0으로 완료되고 설정 파일에서 중복된 Context7 args가 제거되며 원래 인수와 나머지 사용자 설정이 보존되고 설정이 유효하다.

### AC-5: 복구 대상 여부를 확인할 수 없는 손상 파일 보호
Given Context7 args 중복으로 손상된 설정 파일이 매니페스트에 없거나 매니페스트에 기록된 버전이 0.60.8이 아니다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 해당 파일의 내용은 변경되지 않고 명령은 0이 아닌 종료 코드와 함께 해당 파일의 설정 오류를 알린다.

### AC-6: 원래 인수를 확정할 수 없는 손상 파일 보호
Given 매니페스트에 0.60.8 버전으로 기록된 손상 파일에 서로 다른 Context7 args가 중복되어 원래 인수를 확정할 수 없다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 해당 파일의 내용은 변경되지 않고 명령은 0이 아닌 종료 코드와 함께 안전하게 복구할 수 없음을 알린다.

### AC-7: 유효하지 않은 설정 출력의 기록 방지
Given 워크스페이스 업데이트 또는 복구 결과로 생성될 Codex 프로젝트 설정이 유효하지 않다.
When 사용자가 `auto update --workspace`를 실행한다.
Then 명령은 0이 아닌 종료 코드와 함께 설정 오류를 알리고 기존 파일의 내용은 그대로 유지되며 새 경로에는 유효하지 않은 설정 파일이 생성되지 않는다.

### AC-8: 통합 회귀 검증 통과 후 릴리스
Given 여러 줄 Context7 args 업데이트, 반복 실행, 정상 사용자 설정 보존, 0.60.8 손상 파일 복구 및 잘못된 출력의 기록 방지를 포함하는 통합 회귀 검증 대상 릴리스가 있다.
When 통합 회귀 검증을 실행한다.
Then 모든 검증이 통과한 경우에만 해당 버전이 릴리스되며 검증이 실패한 경우 해당 버전은 배포 목록에 공개되지 않는다.
