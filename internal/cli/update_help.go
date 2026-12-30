package cli

// updateCmdLong is the help of `auto update`; the composition step it
// describes is SPEC-MODELUX-001 and SPEC-MODELUX-002.
const updateCmdLong = "설치된 하네스 파일을 업데이트합니다.\n\n" +
	"보존 범위는 파일 종류에 따라 다릅니다.\n" +
	"  - 마커 밖 사용자 내용(AGENTS.md, CLAUDE.md 등): 보존됩니다. AUTOPUS 마커 구간만 교체합니다.\n" +
	"  - 마커 안 내용: 보존되지 않습니다. 매 업데이트마다 재생성됩니다.\n" +
	"  - 그 외 생성 파일(대부분 overwrite 정책): 사용자 수정이 보존되지 않고 덮어쓰입니다.\n" +
	"    덮어쓰기 전 원본은 .autopus/backup/<timestamp>/transaction/<platform>/<경로>에 복사됩니다.\n" +
	"  - 사용자가 삭제한 생성 파일: 다시 만들지 않고 건너뜁니다.\n\n" +
	"--preview(--plan/--dry-run)로 변경 예정 파일과 각 파일의 처리 방식을 먼저 확인할 수 있습니다.\n\n" +
	"현재 브랜치가 이미 가져온 upstream(remote-tracking ref)보다 뒤처져 있으면(앞서기도 한 경우 포함) 아무것도 쓰지 않고\n" +
	"실패합니다. 거기에 쓴 하네스 파일은 upstream 위에 커밋할 수 없기 때문입니다. git pull로 먼저 따라잡거나 upstream에서\n" +
	"새 브랜치를 만들어 실행하고, 그래도 쓰려면 --allow-behind를 줍니다. fetch는 하지 않습니다. git 밖, upstream 없는 브랜치,\n" +
	"detached HEAD, git이 비교하지 못하는 경우와 CI(비어 있지 않고 0·false·no가 아닌 CI)는 확인하지 않습니다. shallow clone도\n" +
	"같이 비교합니다(upstream과 같으면 진행).\n\n" +
	"기본 에이전트는 사용자가 도구에 설정한 모델과 추론 강도를 그대로 사용합니다.\n" +
	"이전 버전의 자동 모델 지정은 제거합니다. 프로젝트에서 직접 지정한 모델은 보존합니다.\n" +
	"코드 리뷰만 지정하려면 auto quality review code <provider> <model|inherit> 후 auto update --local을 실행하고\n" +
	"새 세션을 엽니다. 설계 문서 리뷰는 auto quality review spec <provider> <model|inherit>로 지정합니다.\n" +
	"두 설정은 서로 독립적이며 일반 작업과 QA에는 적용되지 않습니다.\n" +
	"--configure-models는 기존 프리셋 및 명시적인 도구 설정을 확인하는 호환 편집기입니다.\n" +
	"--plan/--preview/--dry-run은 설정을 쓰지 않습니다.\n\n" +
	"OMP는 v0.50.127부터 기본으로 Autopus 에이전트를 .omp/agents에 만들고 task를 뺀 OMP 기본 에이전트\n" +
	"(scout·security-reviewer·sonic·designer·librarian·seance)를 task.disabledAgents로 끕니다. 기존 프로젝트는 미리보기에\n" +
	"+ .omp/agents/<agent>.md 줄과 안내가 나오고 autopus.yaml은 쓰지 않습니다. manifest에 없는 같은 이름 파일과\n" +
	"사용자가 정한 task.disabledAgents는 그대로 둡니다. role_model_policy.agent_source: native는 v0.50.131에서\n" +
	"제거되어 로드에 실패합니다. 그 key를 지우고 auto update를 실행하면 Autopus 에이전트로 돌아갑니다.\n\n" +
	"OMP 탭은 프로필·계열을 묻지 않습니다. 지금 pin이나 프로필 route에서 시작해 생성 에이전트가 있는 역할 그룹이나\n" +
	"에이전트별(자기 pin이 있으면 task 포함)로 그대로 · OMP 세션 모델 그대로 · 모든 provider의 증명된 설치 model을\n" +
	"고르고, thinking은 고른 model이 보고한 단계만 보입니다. metadata 없는 catalog는 built-in 선언에 있는 model만\n" +
	"보입니다. 결과는 프로필 없는 pin(role_model_policy: {version: v1, agents: …})이고 task는 자기 pin이 없으면\n" +
	"OMP 세션 모델을 씁니다. 프로필 설정 위에서 적용하면 변환 줄과 확인 뒤 pin으로 옮기고, 바꾸지 않은 에이전트와 task는\n" +
	"route가 그대로이며 ultra 프로필의 quality.presets.ultra 연동은 끝납니다. 줄 OMP 편집기와\n" +
	"auto platform omp profile apply는 그대로 프로필을 씁니다.\n\n" +
	"도구 탭의 마지막 선택지는 spec.review_gate.enabled가 켜져 있고 orchestra.providers가 둘 이상이며 CI가 아닐 때\n" +
	"나오는 멀티프로바이더 리뷰입니다(SPEC-REVMODEL-001). 표 아래 요약 줄이 리뷰 provider마다 원문의 model·effort와\n" +
	"judge를 보입니다. 탭은 " +
	"auto spec review에 참여하는 provider(spec.review_gate.providers), provider마다 model과 effort,\n" +
	"judge(spec.review_gate.judge)를 정합니다. backend: omp provider는 그 family의 증명된 설치 model과\n" +
	"thinking(orchestra.providers.<p>.model)을, CLI backend의 claude는 Claude 탭 model과 effort(--model·--effort),\n" +
	"codex는 Codex catalog model과 effort(-m·model_reasoning_effort, model_policy: pinned), agy는 agy models가 보인\n" +
	"id(--model)를 고르고 args에서는 그 값만 바뀝니다. omp가 그 family의 model을 증명하면 모든 CLI provider를 OMP\n" +
	"backend로 전환할 수 있습니다(backend: omp와 model). 미리보기는 바뀐 CLI 값만 autopus.yaml 글자로 보이고 다른 args는 보이지\n" +
	"않으며, ${NAME}에서 오는 값은 바꾸지 않습니다. 그 값만 바꿔 써서 주석과 서식이 그대로입니다. 끈 provider도\n" +
	"orchestra secure와 auto spec review --multi에서는 계속 돕니다. 확인 호출을 고르면\n" +
	"provider n개에 요청 1회씩(재시도 포함 최대 3n회 model 호출) 보내고 결과 줄만 쓰며 아무것도 저장하지 않습니다. 탭을\n" +
	"적용하거나 취소하면 그 결과 줄이 다시 그린 표의 요약 줄 아래에 한 번 더 나옵니다. 탭이 없는 실행(--yes, TTY가 아닌\n" +
	"입력, CI 등)은 이 탭이 나올 설정이면 리뷰 model을 바꾸는 곳(터미널의 auto quality, 또는 auto quality review model\n" +
	"<provider> <model>)을 한 줄로 알립니다." +
	"\n\n" + tuiuxUpdateHelp + "\n\n" + reaUpdateHelp

// tuiuxUpdateHelp is the composition forms' navigation and frame
// (SPEC-TUIUX-001).
const tuiuxUpdateHelp = "구성 단계의 폼마다 맨 위에 `update · 모델 구성 › 구성 편집 › Codex › 역할 그룹` 같은 단계 header, 편집 중에는\n" +
	"지금까지 고른 값, 맨 아래 `방향키 이동 · Enter 선택 · Esc 뒤로 · Ctrl+C 취소` footer가 터미널 높이 안에 보입니다\n" +
	"(SPEC-TUIUX-001). Esc는 한 폼 뒤로 갑니다: 역할 그룹·에이전트별 편집은 바로 앞에 물은 폼, 방식은 도구 탭, 도구 탭은\n" +
	"메뉴이고, 다시 보인 폼은 앞 답을 고른 채입니다. 적용할까요?와 override 질문의 Esc는 계속 편집, OMP·멀티프로바이더\n" +
	"리뷰 탭은 탭 단위로 도구 탭에 돌아갑니다. 메뉴는 첫 폼이라 Esc가 `첫 단계입니다. 취소하려면 Ctrl+C를 누르세요.`를\n" +
	"보이고 머뭅니다. 이미 적용한 쓰기는 뒤로가 되돌리지 않습니다. TERM=dumb의 줄 입력에서는 `b`·`back`·`뒤로` 한 줄이\n" +
	"Esc이고 줄 질문에는 뒤로가 없습니다. auto init은 아무 파일도 쓰기 전에 `적용할 설정`(답한 값, 바뀌는 설정, REA)을\n" +
	"보이고 적용·뒤로·취소를 묻습니다(auto init --help)."
