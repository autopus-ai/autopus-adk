package cli

// initCmdLong is the help of `auto init`; the composition step it describes
// is SPEC-MODELUX-001 and SPEC-MODELUX-002.
const initCmdLong = "코딩 CLI에 Autopus 하네스를 설치합니다. autopus.yaml을 생성하고 플랫폼 파일을 설치합니다.\n\n" +
	"새 프로젝트는 각 도구에서 선택한 모델과 추론 강도를 사용합니다. Balanced와 Ultra를 골라도\n" +
	"코드 리뷰, 탐색 QA, 프론트엔드 QA, UX 판정에 별도 모델을 지정하지 않습니다.\n" +
	"리뷰만 다르게 실행하려면 auto quality에서 코드 리뷰 또는 설계 문서 리뷰를 고릅니다.\n" +
	"코드 리뷰 모델을 바꾸면 auto update --local 후 새 세션을 엽니다.\n" +
	"기존 품질 설정은 고급 메뉴에서 확인합니다. --yes, TTY가 아닌 입력, --quality <preset>은\n" +
	"대화형 구성을 건너뜁니다. Ctrl+C는 init cancelled.를 출력하고 초기화를 취소합니다.\n" +
	"OMP 프로필이 없으면 생성 에이전트 4개도 세션 설정을 따릅니다. task.disabledAgents는 그대로 관리합니다.\n\n" +
	"OMP 탭은 프로필·계열을 묻지 않고 생성 에이전트가 있는 역할 그룹이나 에이전트별로 그대로 · OMP 세션 모델 그대로 ·\n" +
	"모든 provider의 증명된 설치 model을 고르며, thinking은 고른 model이 보고한 단계만 보입니다. 결과는 프로필 없는\n" +
	"pin(role_model_policy: {version: v1, agents: …})이고 task는 자기 pin이 없으면 OMP 세션 모델을 씁니다.\n\n" +
	"wizard의 Review Gate가 예이고 orchestra.providers가 둘 이상이며 CI가 아니면 품질 단계에서 무엇을 골랐든 구성 단계\n" +
	"뒤에 리뷰어 단계가 나옵니다(SPEC-REVMODEL-001 멀티프로바이더 리뷰 탭). 리뷰 모델은 기본적으로 각 도구 설정을 따릅니다.\n" +
	" Review Gate 답과 감지한 provider는\n" +
	"구성 단계 전에 들어가고, 이 단계는 auto spec review와 auto orchestra review에 참여하는 provider\n" +
	"(spec.review_gate.providers), provider마다 model과 effort, judge(spec.review_gate.judge)를\n" +
	"init 설정에 넣어 init이 함께 씁니다. backend: omp provider는 증명된 model과 thinking(orchestra.providers.<p>.model),\n" +
	"CLI backend의 claude는 --model·--effort, codex는 Codex catalog model의 -m·model_reasoning_effort와 model_policy:\n" +
	"pinned, agy는 agy models가 보인 id의 --model만 바꾸고, omp가 그 family의 model을 증명하면 OMP backend로 전환할 수\n" +
	"있습니다. 끈 provider도 orchestra secure와 auto spec review --multi에서는 계속\n" +
	"돕니다. 확인 호출을 고르면 provider n개에 요청 1회씩(재시도 포함 최대 3n회 model 호출) 보내고 결과 줄만 씁니다.\n" +
	"--yes나 TTY가 아닌 입력의 init은 Review Gate가 켜지고 provider가 둘 이상이면 요약 표 뒤에 리뷰 model을 바꾸는 곳\n" +
	"(터미널의 auto quality, 또는 auto quality review model <provider> <model>)을 한 줄로 알립니다." +
	"\n\n" + tuiuxInitHelp + "\n\n" + reaInitHelp

// tuiuxInitHelp is init's navigation, frame, and review (SPEC-TUIUX-001).
const tuiuxInitHelp = "wizard와 구성 단계의 폼마다 맨 위에 `init · 4/6 리뷰 게이트`나 `init · 모델 구성 › 구성 편집 › Codex`\n" +
	"같은 단계 header, 그 아래 지금까지 고른 값, 맨 아래 `방향키 이동 · Enter 선택 · Esc 뒤로 · Ctrl+C 취소` footer가\n" +
	"터미널 높이 안에 보입니다(SPEC-TUIUX-001). Esc는 한 폼 뒤로 가고 다시 보인 폼은 앞 답을 고른 채입니다. 첫 단계의\n" +
	"Esc는 `첫 단계입니다. 취소하려면 Ctrl+C를 누르세요.`를 보이고 머뭅니다. 구성 메뉴의 Esc는 wizard 마지막 단계로\n" +
	"돌아가고 그 구성을 버립니다. TERM=dumb의 줄 입력에서는 `b`·`back`·`뒤로` 한 줄이 Esc입니다.\n\n" +
	"폼으로 묻는 init은 아무 파일도 쓰기 전에 `적용할 설정`을 보입니다: 답한 값, 그 값이 바꾸는 설정 key 전부\n" +
	"(새 설정과의 YAML 차이), REA 결정과 동작(등록·그대로·제거). 그 뒤 `이대로 진행할까요?`에 적용(기본값)·뒤로·취소를\n" +
	"고릅니다. 뒤로는 구성 단계가 폼을 물었으면 그 메뉴를 이어 하고 아니면 wizard 마지막 단계로 가며, 취소와 Ctrl+C는\n" +
	"init cancelled.를 쓰고 아무것도 만들거나 바꾸지 않습니다. 확인 화면에 없는 것: 그 뒤의 orchestra 정규화,\n" +
	"statusLine·parent rule 질문과 그 결과, 생성 뒤 정하는 features.rea, 생성 파일. --yes, TTY가 아닌 입력, 줄 질문(파이프\n" +
	"stdout의 구성 단계 포함)에는 뒤로와 확인 화면이 없습니다."
