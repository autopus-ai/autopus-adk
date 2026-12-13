<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: 대기 조건 충족 후 백그라운드 서브에이전트 작업 재개
Given 백그라운드 서브에이전트가 대기 조건이 충족되기를 기다리고 있다
When 대기 조건이 충족되고 Codex가 작업을 재개할 수 있는 첫 번째 hook 실행 시점이 도래한다
Then 사용자가 별도로 재개를 요청하지 않아도 서브에이전트의 후속 작업 진행 내역이나 결과가 표시된다

### AC-2: 대기 조건 미충족 시 대기 유지
Given 백그라운드 서브에이전트가 대기 조건이 충족되기를 기다리고 있다
When 대기 조건이 충족되지 않은 상태에서 Codex hook이 실행된다
Then 서브에이전트는 대기 상태를 유지하고 대기 이후의 작업 결과가 나타나지 않는다

### AC-3: 장시간 대기 이후에도 작업 재개
Given 백그라운드 서브에이전트가 수 시간 동안 대기하고 있다
When 대기 조건이 충족되고 Codex가 작업을 재개할 수 있는 첫 번째 hook 실행 시점이 도래한다
Then 사용자가 서브에이전트를 다시 시작하지 않아도 기존 작업의 후속 진행 내역이나 완료 결과가 표시된다

### AC-4: Claude Code와 공통으로 지원 가능한 기능 제공
Given Claude Code에서 사용할 수 있는 기능 중 Codex의 실제 hook 범위에서 동일한 동작을 지원할 수 있는 기능이 있다
When 사용자가 Codex에서 해당 기능의 실행 조건을 충족한다
Then 사용자는 Codex에서도 Claude Code와 동등한 작업 결과를 확인할 수 있다

### AC-5: Codex hook 지원 범위 준수
Given Claude Code의 특정 기능에 필요한 동작을 Codex의 실제 hook 범위에서 지원할 수 없다
When 사용자가 Codex에서 지원되는 기능을 확인한다
Then 해당 기능은 Codex에서 지원되는 기능으로 표시되지 않는다

## Codex 0.177.4 execution boundary

The CLI cannot schedule a delayed wake through a command hook. The observable
resume signal for AC-1 through AC-4 is a one-shot JSON decision "block" with
instructions to collect the result before ending the turn. The model must
check the real condition and never infer success from that signal. Check
`auto verify stop` with Stop and `auto verify stop --subagent stop` with
SubagentStop, both on stdin with session_id, turn_id, hook_event_name,
last_assistant_message ("I'm waiting on the build."), stop_hook_active=false
and agent_id for a child. The same hook with stop_hook_active=true, a completed
message or a request for user input must let the waiter stop. AC-5 can be
checked by confirming that the hook does not promise a timed wake.
