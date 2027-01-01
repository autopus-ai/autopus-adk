<div align="center">

# 🐙 Autopus-ADK

### AI가 바꾼 코드를, 직접 돌려 보고 확인합니다.

Autopus-ADK는 AI 코딩 CLI(Claude Code, Codex, Antigravity CLI, OpenCode, Oh My Pi)에 검증 하네스를
설치합니다. 계획과 구현은 지금처럼 에이전트가 합니다. Autopus는 세션이 끝나기 전에 그 결과를 빌드하고
테스트하고, diff를 리뷰하고, 별도의 QA 에이전트가 제품을 실제로 돌려 버그를 찾게 합니다.

[![GitHub Stars](https://img.shields.io/github/stars/autopus-ai/autopus-adk?style=social)](https://github.com/autopus-ai/autopus-adk/stargazers)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://golang.org)
[![Platforms](https://img.shields.io/badge/Platforms-5-orange)](#platforms)
[![Agents](https://img.shields.io/badge/Agents-4-blueviolet)](#installed)
[![Skills](https://img.shields.io/badge/Skills-9-ff69b4)](#installed)

```bash
# macOS / Linux
curl -sSfL https://raw.githubusercontent.com/autopus-ai/autopus-adk/main/install.sh | sh

# Windows (CMD 또는 PowerShell)
powershell -c "irm https://raw.githubusercontent.com/autopus-ai/autopus-adk/main/install.ps1 | iex"
```

[왜 검증인가](#why) · [Stop hook](#stop-hook) · [QA 버그 헌트](#qa-hunt) · [라우트](#routes) · [설치](#install) · [설정](#configuration) · [보안](#security)

[🇺🇸 English](../README.md)

</div>

---

<a id="why"></a>
## 왜 워크플로가 아니라 검증인가

v0.50.x까지 Autopus는 구현 하네스 전체를 설치했습니다. plan/SPEC 문서, `/auto go`, `/auto fix`,
`/auto idea`, 17개 에이전트, 각종 작업 규율 규칙이 그것입니다. 그런데 이제 frontier 모델(Opus급)은
혼자서도 계획과 구현을 잘 해내고, 그 틀은 대부분 비용만 늘렸습니다.

작은 파일럿도 같은 방향을 가리켰습니다. 숨겨진 테스트로 채점하는 실제 upstream PR 과제 4개에서
아무것도 얹지 않은 Claude Code는 약 17분, $3.00로 4/4를 통과했고, 예전 full 하네스는 약 3.6시간 동안
최소 $37를 쓰고 0/4였습니다. 하네스의 plan 단계가 모든 과제에서 시간 상한에 걸려 비용을 남기지 못했으므로
$37는 하한입니다. 작은 Go 변경 4건(n=4)이라 벤치마크가 아니라 방향을 보여 주는 결과입니다.

에이전트가 여전히 못하는 일은 자기 결과를 확인하는 것입니다. 빌드되지 않는 코드, 돌리지 않은 테스트,
한 번도 실행해 보지 않은 동작을 두고 "완료"라고 보고합니다. 그래서 하네스는 이제 한 가지 일만 합니다.
변경을 실제로 돌려 보고, 버티지 못하면 에이전트를 다시 일하게 합니다.

## 하는 일

| 단계 | 무엇이 도는가 | 언제 |
| --- | --- | --- |
| 빌드·테스트 | `auto verify stop`: 바뀐 파일이 속한 toolchain만 | Claude Code 세션이 바뀐 작업 트리를 둔 채 끝나려 할 때마다 |
| 사용자 시나리오 | `auto qa intent`가 요청에서 수락 기준을 쓰고, `auto qa go --no-loop`와 `auto qa exec --all`이 작업 트리에서 실행 | `/auto qa`로 직접, 또는 사용자가 실행할 수 있거나 보안·데이터 손실에 닿는 변경의 full 검증 라운드에서 |
| 리뷰 | `reviewer` 에이전트가 `git diff HEAD`를 검토 | `/auto review`로 직접, 또는 모든 검증 라운드에서(포그라운드, 실제 프로그램을 실행해 대조) |
| Mutation 검사 | `auto verify mutate`가 바뀐 Go 줄을 망가뜨리고 바뀐 테스트를 돌림. 살아남은 변이는 테스트가 증명하지 못한 줄(보고만 함) | Stop hook에서 빌드·테스트가 통과한 뒤 남은 예산 안에서, 또는 직접 |
| 맞는 이유로 실패하는지 | `auto verify red`가 망가뜨린 파일을 Go 소스 위에 덮어 테스트가 지정한 메시지로 실패하는지 확인. 준비 오류, 빌드 실패, 여전히 통과는 종료 코드로 구분 | 직접 |
| 적대적 환경 | `auto verify hostile`이 바뀐 명령을 얕은 clone, linked worktree, 심볼릭 링크 경로, gh 없음, 빈 HOME, 오프라인에서 돌리고 결과가 다른 곳을 보고(보고만 함) | 직접 |
| QA 버그 헌트 | `qa-explorer` 에이전트가 제품을 조작하며 버그·정책 불일치·측정된 비효율을 찾고, `auto qa hunt verify`가 repro를 다시 돌림 | `/auto qa`로 직접, 또는 사용자 시나리오와 같은 조건의 full 검증 라운드에서 |
| 수정 | 작업하던 에이전트가 실패한 시나리오, blocker, 확인된 finding을 고치고 테스트를 다시 돌림 | 같은 라운드 |

빌드·테스트 게이트도, 변경이 제품 코드를 건드렸을 때 그 뒤에 이어지는 검증 라운드(아래)도 사용자가 시작하라고
말할 필요가 없습니다. 어느 쪽이든 에이전트는 정말 사용자가 정해야 하는 결정만, 선택지마다 설명을 붙인
객관식으로 묻도록 지시받습니다.

<a id="stop-hook"></a>
## Stop hook: 세션이 끝나기 전에 빌드하고 테스트한다

[여러 저장소 설정, 변경별 선택 실행, QA 증거와 릴리즈 판정](design/qa-automation.md)

`auto init`은 Claude Code에 `Stop` hook `auto verify stop`을 등록합니다. 에이전트가 세션을 끝내려 할 때
작업 트리가 `HEAD`와 다르면 hook은 다음을 합니다.

1. 바뀐 파일이 속한 toolchain의 명령만 고릅니다.
   - **Go**: `go build ./...`, 그리고 바뀐 패키지의 `go test`
   - **Node**: 프로젝트가 정한 package manager(`packageManager` 필드 → `pnpm-workspace.yaml` → lockfile 순)로
     `typecheck`·`test` script. pnpm·yarn이 PATH에 없으면 `corepack`으로 실행합니다
   - **Python**: `python3 -m pytest -q`
   - **Rust**: `cargo test --quiet`
   - **QA 회귀**: 위 명령이 하나라도 골라졌고 `.autopus/qa/test-scenarios/`에 exec case가 있으면 마지막에
     `auto qa exec --all`을 실행합니다. 명시한 경로로 범위를 좁힐 수 있으면 `--changed`를 사용합니다. QA가 한 번 확인한 동작이 이후 변경으로 깨지면 `Expected:`/`Received:`와 함께 막습니다.
     case 자체를 돌릴 수 없는 경우(종료 코드 2)는 이번 변경 탓이 아니므로 막지 않습니다. CI에서도 같은 명령을 씁니다.
2. 전체 시간 예산(`--budget`, 기본 8분) 안에서 돌립니다.
3. 실패하면 종료를 막고, 실패한 명령과 출력의 마지막 60줄을 에이전트에게 넘깁니다.
4. 한 세션에서 세 번 막은 뒤에는 더 막지 않고, 빌드가 아직 실패한다는 경고를 남기고 끝냅니다. 세션이
   끝없이 돌지 않게 하려는 장치입니다.
5. 통과한 트리를 기억합니다. 마지막 통과 이후 바뀐 것이 없으면 다음 stop에서 다시 돌리지 않습니다.

문서만 바뀐 트리와 설치되지 않은 도구는 건너뜁니다. 의존성이 설치되지 않았거나(`node_modules` 없음) script 안의
명령을 찾지 못한 경우(exit 127)도 코드 실패가 아니라 환경 문제라 종료를 막지 않고 경고만 남기며, 통과로 기록하지
않아 환경을 고친 뒤 다시 검사합니다. 작업 트리를 바꿀 수 있는 백그라운드 서브에이전트·workflow·teammate가 아직
돌고 있으면 검증을 다음 종료로 미룹니다.

**검증 라운드(기본으로 켜짐).** 빌드가 통과하거나, 바뀐 파일을 빌드할 도구가 없으면 hook은 변경 가운데 사용자가 실행하는 동작을 바꿀 수 있는 부분,
즉 `HEAD` 대비 제품 소스 파일의 바뀐 코드 줄을 셉니다. 파일 크기 한도가 세는 모든 언어(Go, Python,
JavaScript/TypeScript, Rust, Java, Kotlin, Swift, C/C++/C#, Ruby, PHP, 셸, CSS)가 대상이고, 게이트가 빌드할 도구가 없는
언어도 포함합니다. 테스트 파일(언어별 관례로 판정), 줄 주석으로 시작하는 줄과 빈 줄, 문서, 설정, 생성 파일
(`Code generated ... DO NOT EDIT.` 또는 ADK 생성 헤더), 하네스 디렉터리(`.autopus/`, `.claude/`, `.omp/` 등)는 세지 않고,
권한 변경·순수 이름 변경·줄바꿈 변환도 세지 않습니다. 한 줄 수정은 두 줄(삭제와 추가)로 셉니다. 크기는 라운드를 얼마나
깊게 할지를 정하고, 세어진 동작 변경은 크기와 상관없이 최소한 light 라운드를 받습니다. 한 줄짜리 로직 수정도 큰 변경만큼
쓰여 있는 정책을 깰 수 있기 때문입니다. 환경 문제(도구를 실행하지 못함)나 test-first 안내로 끝나는 종료에서는 라운드가
돌지 않습니다.

| 변경 | 라운드 |
| --- | --- |
| 테스트·주석·문서·설정·생성 파일만 | 없음. 빌드가 통과하면 끝납니다 |
| 제품 코드 1~39줄 중 위험 경로 제외 | **light**: 리뷰. `reviewer` 하나를 포그라운드로 돌리고, 변경이 외부 프로그램이나 형식(셸, CLI 플래그, git, 파일 형식, 프로토콜)을 흉내 내면 같은 입력으로 실제 프로그램을 실행해 재현한 finding만 보고합니다. 자동 감지되지 않은 보안·데이터 손실 변경과 사용자 요청도 시나리오 QA와 헌트 대상입니다 |
| 인증·권한·결제·삭제 등 위험 경로, 40줄 이상, 또는 새(추가되었거나 추적되지 않은) 제품 소스 파일 | **full**: 같은 리뷰. 변경이 사용자가 실행할 수 있는 것이나 보안·데이터 손실 경로에 닿거나 사용자가 요청했을 때만 이어서 사용자 요청 원문(또는 해당 SPEC)으로 `auto qa intent`, 커밋하지 않은 작업 트리에서 `auto qa go <id> --auto --no-loop`와 `auto qa exec --all`, `qa-explorer` 헌트 |

어느 라운드든 마지막에 에이전트가 확인된 finding을 반영하고 영향받은 테스트를 다시 돌린 뒤 무엇을 확인했는지
요약합니다. 에이전트는 같은 턴에서 reviewer 결과를 기다립니다. 파일럿에서 reviewer가 도는 중에 턴을 끝내 finding을 잃었습니다. 한 변경은 독립 리뷰를 한 번 받고, Claude Code에서는 리뷰가 필요한지를 에이전트가 아니라 hook이 세션 기록으로 정합니다. hook은 진행 중인 변경(마지막 사용자 턴이나 커밋 이후)의 리뷰 횟수와 마지막 리뷰의 판정(`APPROVE`/`REQUEST_CHANGES`)을 세고, 기록은 지난 멈춤 이후 늘어난 부분만 읽습니다. 라운드 문구는 그 결과에 따라 리뷰를 돌리라, 리뷰가 요청한 수정부터 하라, 이미 리뷰했으니 건너뛰라 중 하나를 말합니다. 세션 기록을 읽을 수 없는 곳(Codex, Antigravity)에서는 같은 정책을 글로 전달합니다. 라운드는 세션당 한 번이라, 라운드에서 나온 지적을 고친 것만으로 다음 라운드가 열리지는 않습니다. 예외가
하나 있습니다. light 라운드를 일찍 받은 세션(여러 턴에 걸쳐 기능을 키우는 대화형 세션)은, 그 뒤 제품 코드가 40줄 이상 더
늘거나 제품 파일이 생기면 full 라운드로 한 번 승급합니다. 라운드를 받은 세션이
마지막으로 멈춘 트리를 기록해서, 질문만 하는 다음 세션은 그 트리로 다시 라운드를 받지 않습니다. 제품 코드를 바꾸는 다음
세션은 그 작업까지 포함한 미커밋 diff 전체로 라운드를 받습니다. 라운드를 기록하지 못하면 매 종료를 막는 대신 건너뜁니다.

비용이 큰 것은 full 라운드입니다. 실제 업스트림 Go PR로 돌린 작은 파일럿(두 arm 모두 돈 과제 5개, 과제당 한 번)에서
이전 버전의 full 라운드는 기본 Claude Code가 이미 푸는 네 과제에서 통과율 변화 없이 비용만 약 14배였고, 더 어려운
과제에서는 숨은 테스트가 다루지 않는 확인된 견고성 버그 3개를 찾아 고치며 비용이 약 12배였습니다. light 라운드는 작은
수정도 그 비용 없이 확인하려고 둡니다. Pilot C에서 결과를 바꾼 단계는 독립 리뷰뿐이었습니다. 리뷰가 잡은 결함 대부분은
외부 도구의 의미를 알아야 했고, 그 도구를 실제로 실행해서 찾았습니다. 시나리오 QA는 3번 모두 실패했고 헌트는 결과를 바꾸지
못해서 둘 다 조건부가 되었습니다. 그 거래가 맞지 않는 곳에서는
`AUTOPUS_FOLLOWUP=off`로 끄세요.

두 라운드를 가르는 40줄은 세 저장소의 최근 머지 PR 600개로 확인했습니다. 기준을 옮겨도 비용은 거의 변하지 않습니다. 40줄이면
PR의 60%, 150줄이면 49%가 full을 받아 라운드 비용이 약 5~7% 줄어들 뿐인데, 두 라운드에 공통인 리뷰어가 비용 대부분을 차지하기
때문입니다. 반면 기준을 올리면 기능 추가 PR의 17~27%가 light로 빠져, full 라운드의 목적인 요청 기반 시나리오 생성을 건너뜁니다.
PR 크기로는 기능 추가와 버그 수정이 충분히 갈리지 않아 기준은 40줄로 둡니다.

**omp 세션.** omp에는 Claude Code의 Stop hook이 없어서, `platforms`에 omp가 있으면 `auto update`가 프로젝트 확장
`.omp/extensions/autopus-stop-gate.ts`를 씁니다. 리드 에이전트의 실행이 끝날 때(`agent_end`, subagent 제외)
`auto verify stop`과 `auto verify language`를 같은 입력으로 실행하고, 막히면 그 이유를 followUp 메시지로 돌려보내 이어서
고치게 합니다. 돌려보낸 메시지에 대한 답은 다시 막지 않습니다. 켜고 끄는 방법은 Claude Code와 같습니다(`hooks.verify_stop`,
`hooks.language_stop`, `AUTOPUS_VERIFY_STOP=off`). omp의 print 모드(`-p`)는 `agent_end`를 확장에 전달하기 전에 끝나므로,
이 게이트는 대화형·RPC 세션에서만 동작합니다. OMP context policy를 켠 프로젝트는 `.omp/extensions`를 관리형 런타임의
고정 확장 두 개(bridge, pipeline route)만으로 잠그므로(SPEC-OMP-004), 이 게이트를 설치하지 않습니다.
**자격 증명 확인.** 빌드를 돌리기 전에, 이번 턴이 `HEAD`에 더한 줄(추적 파일의 수정과 gitignore되지 않은
새 파일)을 내장 패턴으로 검사합니다. 개인 키 헤더, AWS access key id, GitHub 토큰(`ghp_`, `gho_`, `ghu_`/`ghs_`,
`ghr_`, `github_pat_`), Slack 토큰과 webhook, Stripe live 키, Google API 키를 찾고, JWT는 자격 증명 이름의 키에
대입되거나 bearer 토큰으로 보낼 때만 봅니다. 몇 개를 놓치더라도 잘못 막지 않는 쪽을 택했고, 외부 도구가
필요 없습니다. 걸리면 값은 빼고 `파일:줄 (규칙)`만 담아 한 번 돌려보내, 값을 환경 변수나 secret 저장소로 옮기게
합니다. 같은 발견이 다시 나오면 경고만 남겨 반복되지 않습니다. 바이너리 파일, 1MiB가 넘는 파일, 하네스 디렉터리는
보지 않습니다. 일부러 둔 테스트 fixture는 그 줄에 `autopus:allow-secret`(또는 `gitleaks:allow`) 주석을 달거나
`.gitleaksignore`에 `file:rule:line`을 적으면 통과합니다.

**기술부채 래칫.** 에이전트는 코드를 지우는 속도보다 빨리 더하고, 남겨 둔 우회 코드는 다음 에이전트에게 이 프로젝트의 관례로
읽힙니다. `auto debt`는 부채를 코드로 셀 수 있는 항목으로 보여 줍니다. 이슈 참조가 없는 TODO/FIXME/HACK/XXX 주석(`TODO(#123)`나
링크가 붙은 것은 추적 중인 부채), `architecture.max_file_lines`의 10% 안까지 찬 제품 파일(프로젝트가 한도를 선언한 경우만), 여러 곳에 반복된 코드 줄 묶음입니다.
병렬 구현도 셉니다. 기존 것을 넓히는 대신 같은 개념을 또 만든 것으로, 같은 값이 3개 이상이고 작은 목록의 절반 이상이 다른 목록과
겹치는 목록(배열·집합·튜플·const와 enum 블록·문자열 유니언 타입·값이 한 종류인 표의 키. 함수 호출 인자, import, 그리고 값의
종류가 섞이거나 any 맵이거나 Go에서 map 타입 뒤가 아닌 키-값 리터럴(`fiber.Map{...}`) 같은 레코드는 제외), 다른 디렉터리의 타입과
필드 대부분이 겹치는 타입, 일반적이지 않은 같은 이름의 내보낸 타입이나 인터페이스가 크기와 상관없이 다른 디렉터리에도 있는 경우(두
번째 `Candidate` 승인 큐)입니다. 목록과 타입은 같은 언어 계열 안에서만 비교하므로 Go 타입의 TypeScript 사본이나 Go 목록의 Python
사본은 병렬 구현이 아니라 `mirror` 항목이 됩니다. 이 항목은 막지 않고, 검증 라운드가 리뷰어에게 하나의 정의(공유 데이터 파일,
OpenAPI·protobuf 스키마)에서 생성할지 판단하게 합니다. 타입은 Go, TypeScript, Python, Rust, Java, Kotlin, C#, Swift에서 읽고,
이 언어들에서 이름만으로 된 enum도 목록으로 셉니다. 이 항목이 추가된 버전으로 올리면 `auto debt baseline --force`를 한 번 실행해 기존 병렬 구현을 기록합니다. 새
병렬 목록·타입은 원본과 같은 파일에 있어도 다른 새 항목처럼 막히며 기존 것을 넓히라고 안내하고, 기존 목록을 넓히거나 옮긴 것은 막지
않습니다. 검증 라운드는 변경이 추가한 줄에 걸친 병렬 구현을 리뷰어에게 보여 주고 기존 것을 넓혀야 했는지 판단하게 합니다. 래칫과 같은
스위치로 꺼지고, 기준선이 있어야 동작합니다. import 줄은 중복에서 빼고, 테스트·문서·생성 파일·하네스 디렉터리·`vendor/` 같은 외부 코드·2MiB가 넘는 파일은 세지 않습니다. 주석은 내용으로
식별해서 줄이나 파일을 옮겨도 그대로이고, 중복은 한 사본을 고치거나 일부를 추출해도 아는 항목으로 남습니다. `auto debt baseline`이 지금 항목을 `.autopus/debt/baseline.json`에
기록하고, 이 파일을 커밋합니다. 그 뒤로 hook은 항목 단위로 비교합니다(위치만 옮긴 항목은 그대로, 하나 지우고 하나 더하면 새
항목). 기준선에 없는 항목이 생기면 `파일:줄`과 종류를 밝혀 막고, 세션에서 아직 막지 않은 항목이 생길 때만 다시 막으며 최대 두 번입니다. 크기 한도 근접은 경고만
합니다. 기준선이 없으면 만들 것을 제안할 뿐 막지 않습니다. 측정은 지난번 이후 바뀐 파일만 읽고(`.autopus/runtime/debt/`의
색인) 0.8초에서 멈추며, 큰 저장소의 첫 측정은 몇 번의 멈춤에 걸쳐 끝납니다. `auto debt baseline`은 `--force` 없이는 새 항목을
받아들이지 않아 기준선은 스스로 줄어들기만 합니다. `auto debt check`는 CI용으로 새 항목이 있으면 exit 1이고, `auto debt
cleanup`은 큰 항목부터 할 일을 출력합니다. 주간 정리는 이 지시대로 정리한 뒤 `auto debt baseline`과 사람이 병합하는 PR 하나로
끝납니다. 막는 것은 이번 변경이 추가하거나 고친 줄에 걸친 항목뿐이고, 다른 곳의 부채는 기준선이 낡았다는 경고만 합니다. hook은 `HEAD`
대비 변경만 보므로, 에이전트가 같은 턴 안에 커밋한 부채는 CI에서 `auto debt check`로 잡아야 합니다.
`AUTOPUS_DEBT_STOP=off`로 끄고, `hooks.debt_stop: false`는 그 설정을 읽는 모든 `auto`가 이 키를 알게 된 뒤에 씁니다(예전 바이너리는 모르는
키를 거부합니다).

**같은 역할을 또 만든 코드와 반쯤 연결된 코드.** `auto debt`는 이름과 모양이 달라도 코드가 하는 역할로 묶습니다. 스케줄러(cron
라이브러리, 저장된 일정 테이블), 승인 대기열(대기·결정 상태와 결정자 열이 있는 테이블), 알림 발송 경로(메일·채팅·푸시 제공자, webhook
POST), 같은 목적의 테이블(`notes`와 `team_notes`)입니다. 한 역할이 두 곳 이상에 있으면 구현마다 `capability` 항목이 되고 다른
항목처럼 래칫이 적용됩니다. `auto debt concepts --draft`는 역할마다 가장 큰 구현을 주인 후보로 적은 `.autopus/concepts.yaml`을 씁니다.
사람이 주인을 확정하면(`draft: true`를 지우면) 주인 밖의 새 구현은 그 자리에 `autopus:capability <role> replaces=<path>`,
`extends=<owner>`, `new` 가운데 하나를 주석으로 선언할 때까지 Stop hook을 막고 `auto debt check`를 실패시킵니다. 확정된 주인은
`.claude/rules/capabilities.md`로 모든 세션에 보입니다. 기준선에 없는 새 테이블도 새 migration의 CREATE TABLE(또는 RENAME) 바로 위에
같은 선언이 필요합니다. 선언은 검사합니다(`extends=`는 주인을, `replaces=`는 있는 구현을, `new`는 아직 없는 역할을 가리켜야 함). 맞지
않는 선언도 막습니다. 규칙이 잡았지만 실제로는 그 역할이 아닌 것(승인 대기열 규칙에 걸린 모델 카탈로그, 이미 적용된 migration이 만들어
주석을 달 수 없는 테이블)은 `.autopus/concepts.yaml`의 그 역할 아래 `not:`에 적습니다. 항목마다 `table: <이름>`이나 `path: <파일
또는 디렉터리>` 하나와 `reason:`(필수)을 씁니다. 적은 구현은 세지도 보고하지도 않고, `auto debt concepts`가 목록을 보여 주며, 더는
아무것도 가리키지 않는 항목은 지울 때까지 잘못된 선언으로 보고합니다. 이 버전 이전에 쓴 기준선에서는 `auto debt check`와 `auto debt baseline`이 변경이 시작된 브랜치(`--base <ref>`, 없으면
`origin/HEAD`와의 merge base) 이후에 더한 줄로 역할과 테이블을 판단합니다. base를 찾지 못하면 `check`는 검사하지 않았다고 경고하고
`baseline`은 `--force`가 있어야 씁니다. 프로젝트는 `match:`
패턴으로 자기 역할을 더합니다. 아무도 부르지 않는 함수, 어떤 클라이언트도 요청하지 않는 라우트(다른 repo의 checkout은 등록부의
`callers:`나 `--callers`로 호출자에 넣습니다), 아무도 읽거나 쓰지 않는 테이블은 `auto debt`, `auto debt orphans`, `auto debt cleanup`이
보고만 하고 막지 않습니다.

**리뷰 교훈과 lint.** 모든 세션은 코드를 쓰기 전에 구현 체크리스트를 읽습니다. 테스트가 통과한 뒤에도 리뷰가 거듭 찾는 다섯 가지
결함(심볼릭 링크를 따라가는 쓰기, git이 추적하거나 사람이 쓴 파일 덮어쓰기, 다른 프로그램의 형식 오해, 공허한 검사, 레지스트리
개수나 메시지 문구처럼 바뀌어도 되는 것을 고정하는 테스트)과 이 프로젝트의
세션에서 리뷰 지적이 반복된 영역이 들어 있습니다. Claude Code는 `.claude/rules/implementation-checklist.md`, omp는 `.omp/rules/`의
`alwaysApply` 규칙, Codex·OpenCode·Antigravity는 adapter가 관리하는 `AGENTS.md`·`GEMINI.md`의 표식 블록으로 읽습니다. `auto init`과
`auto update`가 이를 최신으로 유지하고, 기준선이 없는 프로젝트에는 첫 부채 기준선을 기록해서 아래 검사가 첫 세션부터 동작합니다.
아무것도 단언하지 않거나, 패키지의 어떤 테스트나 helper도 결과를 내는 것을 보이지 않는 함수에 대해 "없음"만 단언하는 Go·TypeScript
테스트는 `vacuous-test` 항목입니다. 안전한 쓰기 헬퍼를 선언한 프로젝트에서는 다른 곳의 원시 파일 쓰기·이름 바꾸기·삭제가
`unsafe-write` 항목입니다. 헬퍼는 그 파일에 `autopus:safe-write-helper <이유>`로 시작하는 주석을 두어(새 선언은 사람이 기준선에
기록할 때까지 막힘) 선언하거나 `autopus.yaml`의 `lint.safe_write_helpers`에 경로로 적습니다(이 키는 v0.52.0 다음 릴리즈의 `auto`가
있어야 하고, 이전 binary는 모르는 키라 거부하므로 모든 기계가 올라갈 때까지 주석을 쓰세요). 둘 다 고치거나 그 줄이나 윗줄에
`autopus:allow unsafe-write <이유>`·`autopus:allow vacuous-test <이유>`로 시작하는 주석으로 허용할 때까지 Stop hook과
`auto debt check`를 막습니다.

**버전 확인.** 에이전트는 현재 버전이 아니라 학습 때 기억한 버전(`postgres:13`, `"react": "^18"`, `go 1.22`,
`node:20-alpine`)을 고정합니다. 빌드를 돌리기 전에, 이번 턴이 바꾸거나 새로 만든 manifest(`go.mod`, `package.json`,
`requirements*.txt`, `pyproject.toml`, `Cargo.toml`, `.nvmrc`, `.python-version`, `.tool-versions`, Dockerfile, YAML의
`image:` 키)를 읽고 `HEAD` 대비 새로 추가하거나 바꾼 고정만 남깁니다. 이번 턴이 건드리지 않은 오래된 고정은 지적하지
않습니다. 남은 항목은 레지스트리에서 최신 stable을 조회합니다([의존성 버전](#의존성-버전)). 최신 stable보다
`hooks.version_stop.max_major_behind`(기본 0, 즉 릴리스 라인 하나라도) 라인을 넘게 뒤처진 항목이 있으면 항목, 고른
버전, 최신 버전, 출처를 담아 한 번 돌려보냅니다. minor만 뒤처진 항목은 경고만 합니다. 일부러 고른 버전은 답변에
`version-pin: <name> <reason>` 한 줄을 쓰거나, 주석을 허용하는 형식이면 그 줄에 `version-pin: <reason>` 주석을 달면
통과합니다. 조회는 모두 합쳐 10초 안에 끝나야 하고, 오프라인·사설·느린 레지스트리는 경고만 남기고 막지 않습니다.

**테스트 먼저 확인(methodology: tdd).** `methodology.mode: tdd`와 `enforce: true`이면, 빌드와 테스트가 통과한 뒤
한 단계를 더 봅니다. 바뀐 테스트 파일만 `HEAD`의 소스 위에 얹어 임시 복사본에서 실행하고, 거기서 실패해야
통과합니다. 변경 전 코드에서 실패하고 변경 후 코드에서 통과했으니 RED → GREEN이 기계적으로 증명됩니다.
에이전트가 RED 실행을 따로 기록할 필요가 없어 토큰이 늘지 않습니다.

- 소스(Go, JS/TS, Python)가 바뀌었는데 테스트 변경이 없으면 돌려보냅니다.
- 바뀐 테스트가 변경 전 코드에서도 통과하면, 변경을 검사하지 않는 테스트이므로 돌려보냅니다.
- 순수 리팩터링, 이름 변경, 생성 파일처럼 검사할 동작이 없으면 응답 끝에 `TDD-exempt: <이유>` 한 줄을 두면 통과합니다.
- 임시 복사본은 `git archive HEAD`로 만들어 저장소의 worktree·index·ref를 건드리지 않고, node 프로젝트는 설치된
  `node_modules`를 연결해 씁니다. 실행할 수 없으면 막지 않고 경고만 남깁니다. Rust는 테스트가 소스 안에 있어 대상이 아닙니다.
- 이 확인만 끄려면 `AUTOPUS_TDD_STOP=off`.

**끄는 방법.**

| 범위 | 방법 |
| --- | --- |
| hook을 아예 등록하지 않기 | `autopus.yaml`에 `hooks.verify_stop: false`를 두고 `auto update` |
| 한 세션이나 셸에서만 끄기 | `AUTOPUS_VERIFY_STOP=off` |
| 자격 증명 확인만 끄기 | `hooks.secret_stop: false`, 또는 `AUTOPUS_SECRET_STOP=off` |
| 버전 확인만 끄기 | `hooks.version_stop: false`, 또는 `AUTOPUS_VERSION_STOP=off`. N 라인까지 허용하려면 `hooks.version_stop: {max_major_behind: N}` |
| 검증 라운드만 끄기 | `AUTOPUS_FOLLOWUP=off`(예: `.claude/settings.json`의 `env` 블록) |
| 게이트에 시간을 더 주기 | `hooks.verify_stop_budget: 15m`(1m~30m, 기본 8m)을 두고 `auto update`. Claude Code hook과 omp extension이 이 값을 `--budget`으로 넘기고, timeout(예산 + 90초, 최소 600초)도 따라갑니다. Claude Code는 세션을 시작할 때 hook을 읽으므로 다음 세션부터 적용됩니다. `--budget` 없이 실행되면 게이트는 이 키로 예산을 줄이기만 합니다. 예전 `auto`는 이 키를 거부하므로 이 파일을 읽는 모든 기계를 먼저 올리세요 |

**시간이 모자랄 때.** 예산을 넘긴 스위트는 테스트가 계속 끝나고 실패가 없으면 막지 않습니다. 그 트리는 끝나지 않은 것으로
기록하고, 통과로 기록하지 않습니다. 마지막 단계 창의 절반 동안 진척이 없는 테스트나 패키지는 hang 의심입니다. 교착이나
끝없이 기다리는 `TestMain`일 수도, 그냥 느린 테스트일 수도 있습니다. 밖에서 보면 둘이 같기 때문입니다. hang 의심은 트리마다
한 번만 막고, 가장 오래 멈춘 테스트를 먼저 보여 줍니다. 같은 트리에서 다시 stop하면 노트만 남기고 세션을 끝내며, 그 트리는
검증되지 않은 채로 남습니다. 내용을 고치면 다시 막습니다. 느린 테스트가 이번 변경이 고친 테스트이면 바뀐 테스트가 먼저
돌아 마지막 단계는 예산의 절반 정도만 받습니다. 설정 파일의 `--budget`을 손으로 고치면 `auto update`가 hook을 다시 써서
되돌립니다.

**응답 언어 확인.** `language.ai_responses`가 `ko`·`ja`·`zh`이면 `auto update`가 Stop hook
`auto verify language`도 등록합니다. 그 턴에 쓴 응답의 산문(코드 블록·인라인 코드·URL 제외)이 그 언어로 쓰이지
않았으면 한 번 돌려보내 다시 쓰게 합니다. 마지막 응답뿐 아니라 도구 호출 사이의 진행 메모도 transcript에서 읽어
검사합니다. 진행 메모가 걸리면 그 메모가 무슨 내용이었는지 설정한 언어로 다시 알리게 합니다. 다시 쓴 응답은 다시 막지 않습니다. 턴이 끝나기를 기다리지 않도록, 도구 호출마다 PostToolUse hook(`auto verify language --note`)이 방금 쓴 진행 메모를 보고, 다른 언어면 바로 다음 메모부터 설정한 언어로 쓰라고 한 번 알립니다. 이 알림은 막지 않고, 메모 하나에 한 번만 나갑니다. 영어 용어가 섞인 한국어 문장은 통과하고,
"Merged."처럼 아주 짧은 응답은 검사하지 않습니다. 끄려면 `hooks.language_stop: false` 뒤 `auto update`,
한 세션에서만 끄려면 `AUTOPUS_LANGUAGE_STOP=off`. Claude Code는 hook 설정을 세션을 시작할 때 읽으므로,
`auto update`로 hook을 새로 등록했으면 세션을 다시 시작하거나 `/hooks`에서 확인해야 적용됩니다.

**깨울 것 없는 약속.** Claude Code에서 `auto verify stop`은 그 턴에 push, PR 생성·ready, `gh pr merge --auto`, `gh workflow run`, `gh run rerun`을 실행하고 그 뒤에 백그라운드 작업·Monitor·`gh run watch`·`gh pr checks --watch`가 하나도 없으면, 바뀐 파일이 없어도 한 번 막습니다. 결과를 이어서 처리할 거면 백그라운드 대기를 걸고, 아니면 끝낸다고 한 줄로 말하게 합니다. 막은 뒤의 응답은 다시 막지 않습니다. 마지막 메시지가 턴 밖의 일을 두고 약속하는데("작업자를 기다리고 있습니다", "빌드가 끝나면 확인하겠습니다", "I'll merge once CI passes") 백그라운드 작업·서브에이전트·Monitor·예약된 깨우기가 하나도 없을 때도 한 번 막습니다. 세션을 기다리는 작업자가 있으면 사용자가 물어볼 때까지 양쪽이 다 멈추기 때문입니다. 사용자의 답을 기다리는 약속은 막지 않습니다. 끄려면 `AUTOPUS_WAITER_STOP=off`.

**Codex 대기.** Codex의 Stop과 SubagentStop은 외부 작업이 끝나면 이어서 하겠다는 약속을 감지하거나, 현재 턴에서 `exec_command`로 직접 실행한 push·PR·워크플로 명령 뒤에 watch가 없으면 한 번 종료를 막습니다. 이때 하위 에이전트 실행 표시는 유지합니다. 종료 후 예약해서 깨우는 기능은 지원하지 않으므로 같은 턴에서 대기 도구나 명령 세션 ID로 결과를 확인합니다. 끄려면 `AUTOPUS_WAITER_STOP=off`를 설정하세요.

**백그라운드 실행 뒤 깨우기.** Claude Code Stop hook에 두 번째 handler `auto verify rewake`(`asyncRewake`, timeout 3600초)가 붙습니다. 턴이 백그라운드 작업(팀원은 아래처럼 따로 봅니다)이나 위와 같은 약속을 남기고 예약된 깨우기 없이 끝나면 뒤에서 기다리다가, 20분(`AUTOPUS_REWAKE_MINUTES`, 최대 50)이 지나도록 세션이 다시 멈추지 않았고 세션 기록에 새 프롬프트·작업 알림·응답이 없으며 기록이 2분 넘게 조용하면, 무엇을 기다렸는지 알리며 세션을 깨워 끝났는지 확인하게 합니다. 에이전트 팀 팀원이 떠 있으면 같은 대기가 10분(`AUTOPUS_REWAKE_TEAM_MINUTES`)부터 hook이 끝나는 58분까지 2분마다 팀원을 보고, 자기가 시작한 실행은 끝났는데 결과를 받지 못한 채 idle인 팀원이 있으면 세션을 깨워 `SendMessage`로 알리게 합니다(같은 정체에는 한 번). Claude Code가 hook을 앞에서 돌리는 `claude -p`에서는 아무것도 하지 않습니다. 같은 작업 묶음에는 한 번만 깨우고, 나중의 stop이 기다림을 넘겨받습니다. Stop hook이 돌지 않는 에이전트 팀 팀원에는 `TeammateIdle`의 `auto verify teammate-idle`이 같은 약속을 깨울 것 없이 남기고 쉬려는 팀원을 계속 일하게 합니다(같은 메시지에 한 번, 한 시간에 최대 세 번). 끄려면 `AUTOPUS_REWAKE=off`, `AUTOPUS_WAITER_STOP=off`([설계](design/rewake.md)).

**진행 중인 작업.** Claude Code가 멈출 때마다 `auto verify stop`은 세션의 백그라운드 작업과 예약된 깨우기를 기록하고(`<사용자 캐시 디렉터리>/autopus/inflight/`), 막지 않는 stop에는 `⏳ 진행 중 3개: gh pr checks 434 --watch (12분) · reviewer · 예약 깨우기 1개` 같은 한 줄을 `language.ai_responses` 언어로 사용자에게 보여 줍니다. ADK statusline도 `auto statusline inflight`로 같은 내용을 5초마다 새로 보여 주며, 그릴 때마다 작업을 하나씩 확인합니다. 도는 글리프(`◴◷◶◵`)는 실제로 일하는 작업이 있다는 뜻이고, `⚠ N 멈춤`은 끝났는데 결과를 아무도 받지 않았거나 아무것도 깨우지 않을 약속을 하고 멈춘 작업 수입니다. 끝난 작업과 쉬고 있는 teammate는 빠집니다. 모델 호출은 없습니다. 끄려면 `AUTOPUS_INFLIGHT=off`([설계](design/inflight-visibility.md)).

Stop hook은 Claude Code, Codex(`.codex/hooks.json`; Stop 입력과 `{"decision":"block"}` 응답이 같습니다. Codex는 백그라운드
작업을 알려 주지 않아 `SubagentStart`/`SubagentStop` hook으로 실행 중인 하위 에이전트를 기록하고, 게이트는 그동안 기다립니다. 중단된 하위 에이전트에는 SubagentStop이 오지 않으므로 하위 에이전트 하나당 stop 두 번까지만 기다리고, 하위 에이전트의 두 번째 턴부터는 SubagentStart가 오지 않아 추적하지 못합니다),
Antigravity CLI(`.agents/hooks.json`; `auto verify stop --dialect agy`가 camelCase 입력을 읽고, `fullyIdle`이 false인 동안 기다리며, 오류·단계 한도·취소로 끝난 실행은 건너뛰고 `{"decision":"continue"}`로 답합니다. `TDD-exempt:`·`version-pin:` 응답 줄은 agy transcript에서 마지막 응답을 읽어 확인하고, 사용자 입력이 없는 하위 에이전트의 Stop은 부모의 Stop에 맡깁니다. agy 응답에는 막지 않는 메모(미검증 등)를 보여 줄 자리가 없고, 언어 검사는 돌지 않습니다), 그리고 확장을 통해 omp에서 돕니다. omp에서 라운드를 끄려면 omp를 시작하는 환경에 `AUTOPUS_FOLLOWUP=off`를 두세요. Codex는 프로젝트
hook을 신뢰한 뒤에만 실행합니다. `auto init` 뒤, 그리고 hook을 바꾼 `auto update` 뒤에 `/hooks`에서 승인하세요. Codex에서
언어 검사는 마지막 응답만 보고, `auto harness`는 그 세션을 재지 않습니다(세션 기록 형식이 Claude Code와 다릅니다). Codex는
프로젝트 루트부터 cwd까지의 `.codex`를 모두 합치므로, 하위 디렉터리에 ADK를 따로 설치하면 게이트가 두 번 돕니다. OpenCode 2.x에서는
생성된 plugin(`.opencode/plugins/autopus-hooks.js`)이 세션 이벤트 스트림을 구독합니다. 세션의 실행이 `session.execution.succeeded`로
끝나면 Claude Code Stop 입력(응답은 그 실행의 `session.text.ended` 이벤트에서 모읍니다)으로 같은 검사를 돌리고, 막으면
`session.prompt`로 이유를 다음 사용자 턴으로 보냅니다. 그 답은 `stop_hook_active`를 켠 채 판정합니다. 실패하거나 중단된
실행은 판정하지 않고, `parentID`가 있는 세션(하위 에이전트)은 부모에게 맡깁니다. OpenCode 1.x에는 게이트가 없습니다(대조할
1.x host가 없었습니다). 거기서는 `/auto review`와 `/auto qa`(아래의 플랫폼별 문법)를 직접 실행하세요.

## Mutation 검사와 적대적 환경

변경을 만든 에이전트가 쓴 테스트는 자기 가정만 확인하기 쉽습니다. 테스트는 다 통과하는데 독립 리뷰가 실제 결함을
찾습니다. 두 가지 보고 전용 검사가 테스트가 아무것도 증명하지 못하는 곳을 보여 줍니다. 둘 다 실행을 실패시키지
않고, 찾은 것을 사람과 리뷰어에게 넘깁니다. 설계 기록: [design/verify-mutation.md](design/verify-mutation.md).

[테스트 작성 전 기존 검사 찾기, 추가 변이 탐지와 반복 준비 비용 측정](design/test-value.md)

**`auto verify mutate`**는 작업 트리가 (`--base`, 기본 `HEAD`에 대해) 추가하거나 고친 Go 줄을 한 번에 하나씩
조금 망가뜨립니다. 비교 뒤집기, 조건 부정, `&&`와 `||` 바꾸기, 반환값을 zero value로 바꾸기,
`if err != nil { return ... }` 건너뛰기, 상수 `0`/`1` 바꾸기입니다. clone에 없는 base(얕은 clone의 부모 커밋
등)는 빈 변경으로 취급하지 않고 그렇다고 보고합니다. 파일을 옮기기만 한 줄(`git mv`든 손으로 옮겼든)은 변이하지
않습니다. 각 변이는 `go test -overlay`로 작업 트리 위에 겹쳐지고(작업 트리는 쓰지 않습니다) 바뀐 `Test` 함수만,
그 패키지가 속한 모듈에서 실행됩니다(중첩된 `go.mod`마다 따로 `go` 명령을 돌립니다). 바뀐 테스트는 먼저 변이 없이
`-json`으로 한 번 돌립니다. 빌드 태그나 `t.Skip` 때문에 실행되지 않은 테스트는 공허한 테스트로 지목하지 않고
실행되지 않았다고 알립니다(`verify.mutation.tags`로 CI가 쓰는 태그를 넘길 수 있습니다). 그 테스트가 여전히
통과하는 변이는 `file:line`과 변경 내용으로 출력됩니다. 바뀐 테스트가 그 줄을 증명하지 못한다는 뜻이고, "없음",
"0", "통과"만 확인하는 테스트가 여기서 드러납니다. 한 패키지의 변이는 차례로 돌립니다(고정 경로를 함께 쓰는
테스트가 서로를 실패시켜 잡힌 것처럼 보이는 일을 막습니다). 다른 패키지끼리는 동시에 돕니다. 패키지에 닿는 바뀐
테스트가 없는 Go 변경은 "이 변경을 증명하는 바뀐 테스트가 없음"으로, 삭제만 한 변경은 망가뜨릴 줄이 없다고,
vendor와 fixture의 Go 코드는 변이하지 않는다고, 다른 언어(Python, TypeScript, Java, Swift, shell 등)는 아직
지원하지 않는다고 알립니다. 어떤 테스트로도 구별할 수 없는 변이라면 그 줄에 `autopus:equivalent-mutant <이유>`
주석을 달거나 바로 윗줄에 그 주석만 두면(여러 줄이어도 됩니다) 건너뜁니다. 개수, 시간, 동시 실행 수에는 상한이
있고(`verify.mutation.max`, `.budget`, `.parallel`; 기본 40개, 5분, 패키지 2개), 바뀐 파일과 줄을 고르게 먼저
뽑습니다. "통과"는 모든 변이가 실행되고 잡혔다는 뜻입니다. 시간이나 개수 상한으로 빠진 변이가 있으면 결과는
개수와 함께 "incomplete"입니다. Ctrl-C로 멈추면 테스트 프로세스를 끝내고 임시 디렉터리를 지웁니다.

빌드와 테스트가 통과하면 Stop hook은 작은 변경에만 같은 검사를 돌립니다. 바뀐 Go 줄이
`verify.mutation.stop_max_lines`(기본 40) 이하일 때, `verify.mutation.stop_budget`(기본 60초)과 남은 예산 안에서
돌리고, 결과를 검증 라운드 메시지에 붙입니다. 그 메시지는 리뷰어가 살아남은 줄부터 읽게 합니다.
`auto verify stop --last`로 다시 볼 수 있습니다. 더 큰 변경에는 에이전트가 `auto verify mutate`를 직접 돌리라는
한 줄만 남기고, 돌리지 않은 것에 대해 결과를 말하지 않습니다. 끄려면 `verify.mutation.stop: false` 또는
`AUTOPUS_MUTATION_STOP=off`를 씁니다.

**`auto verify hostile`**은 변경이 코드나 그 코드가 닿는 함수를 건드린 cobra 명령을 찾습니다. 변수, 등록 helper,
감싼 호출, 인라인 리터럴, 이름을 인자로 받는 생성자로 등록한 명령도 찾고, 테스트가 그 결과를 ADK의 실제 명령
트리와 비교합니다. CLI를 한 번 빌드해 일곱 곳에서 실행합니다. 일반 checkout, 얕은 clone(`git clone --depth 1`,
CI 기본값), linked worktree, 심볼릭 링크로 들어간 경로, `gh`와 git 확장이 없는 `PATH`, 빈 `HOME`(`*_HOME`,
`*_CONFIG_DIR`, `ORCA_*` 변수도 비움), 오프라인입니다. 사용자의 checkout과 `HOME`에서는 `--help`만 실행합니다. 그
밖의 실행(명령이 선언한 `--dry-run`과 `--no-record`, 프로젝트가 선언한 인자)은 모두 커밋하지 않은 변경까지 담은
버리는 clone에서, 실행할 때마다 되돌린 뒤, 각자 격리된 `HOME`으로 돌립니다. `--dry-run`을 무시하는 명령도
사용자의 checkout이나 home에 쓸 수 없습니다. 오프라인은 가능한 경우 macOS에서는 `sandbox-exec`, Linux에서는 새
network namespace(`unshare -rn`)로 네트워크를 막고, 항상 모든 proxy 변수를 닫힌 포트로 보냅니다. proxy만으로는
raw TCP와 DNS가 나가므로 보고서에 어느 쪽인지 적습니다. 종료 코드와 출력을 일반 checkout과 비교하며, 경로, 시각,
측정된 소요 시간(`1.25s`, `took 3s`; `timeout 30s` 같은 설정값은 남김), 그 실행의 임시 디렉터리 아래 경로는
정규화합니다. 다른 곳마다 시나리오와 처음 달라진 줄을 출력합니다. "모든 시나리오가 일치"는 모든 쌍이 실제로
실행됐을 때만 말합니다. 예산에 잘린 실행은 "실행 안 됨"이고, 그때 결과는 "incomplete"입니다. 변경이 건드리지
않은 명령은 실행하지 않습니다. 프로젝트는 `verify.hostile.commands`에 명령, 인자, 그 명령을 건드린 것으로 볼
경로를, `verify.hostile.main`에 main 패키지를 선언할 수 있습니다.

```yaml
verify:
  mutation: {max: 40, budget: 5m, stop_max_lines: 40, stop_budget: 60s, tags: integration}
  hostile:
    commands:
      - {name: "status", args: ["--dry-run"], paths: ["internal/status/**"]}
```

## 없다는 것을 증명하기

"0"이나 빈 출력을 내는 일회성 셸 검사는, 같은 검사가 그것이 있는 곳에서 그것을 찾아낸 뒤에야 증거가 됩니다. 자기
작업을 검증하던 에이전트가 거짓 0을 거듭 보고했습니다. `printf` 인자 안의 `$(…)` 뒤에 읽은 `$?`, `set -- $var`를
나누지 않는 zsh, 경로가 틀려 `null`을 내고 "제안 0건"이 된 jq였습니다. **`auto verify absent`**는 검출기를 먼저 각
`--control`(그것이 있는 입력)에서 돌리고, 하나라도 놓치면 실패하며, 그다음에야 각 `--target`에서 돌립니다.

```bash
auto verify absent --hit count --detector "jq '.data.proposals | length' {}" \
  --control testdata/with-proposals.json --target out/report.json
```

- `{}`는 셸 인용된 control·target으로 바뀝니다(다시 인용하면 사용법 오류, `-`로 시작하는 입력은 `./-name`으로).
  검출기는 로그인 셸이 아니라 `/bin/bash -c`로 돕니다. bash가 없으면 `/bin/sh -c`이고, dash처럼 pipefail이 없는 셸이면
  보고가 그렇다고 말합니다. stdin 없이, 실행마다 `--timeout`(기본 60s) 안에서 돌고, 셸이 끝난 뒤 남은 프로세스는
  죽이고 검출기 오류로 칩니다. hit 판정은 보고에 남기는 64 KiB가 아니라 출력 전체를 봅니다.
- `--hit output`(기본): 공백이 아닌 stdout이 hit. `--hit exit`: 종료 코드 0이 hit, 1이 miss. `--hit count`: stdout이
  정수 하나이고 0보다 크면 hit, `null`·빈 출력은 오류. 어느 규칙이든 답으로 치는 종료 코드는 0과 1뿐이고, stderr
  출력은 `--allow-stderr`가 없으면 오류입니다. timeout·signal·그 밖의 종료 코드는 결코 miss가 아닙니다.
- 종료 코드: 0 absent(증명됨), 1 present, 2 사용법 오류, 3 control 실패(검출기 고장, target은 돌리지 않음),
  4 target에서 검출기 오류. `--json`은 실행 기록을 출력합니다.

구현 체크리스트의 "Vacuous checks" 항목과 `verification` 스킬이 에이전트에게 이 명령을 쓰게 합니다.

## 실제 입력 재생

에이전트는 명령 분류기나 파서를 자기가 떠올린 예시로 시험하고, 리뷰어도 그렇습니다. 이 하네스의 벤치마크에서 하네스를 쓴 팔과
쓰지 않은 팔이 같은 사례를 계속 놓쳤습니다. heredoc 커밋 메시지에 `go test`가 적힌 커밋을 막고, `/usr/bin/time go test`,
`auto qa exec --all`, 줄 이음은 통과시킨 Bash 분류기입니다. 이 기계의 세션이 실행한 Bash 명령 46,990개를 넣자 바로 드러났습니다.
막은 것 중 2,617개가 heredoc 본문 때문이었습니다.

```bash
auto qa replay --driver 'go run /tmp/driver.go'          # 이 기계 세션의 Bash 명령
auto qa replay --driver './replay.sh' --input requests.txt --base v1.4.0
```

드라이버는 표준 입력으로 한 줄에 JSON 문자열 입력 하나를 받고, 입력마다 판정 한 줄을 같은 순서로 냅니다(`AUTOPUS_REPLAY_TREE`는
`base` 또는 `head`). `auto qa replay`는 이것을 작업 트리와 base 커밋(기본: 기본 원격 브랜치와의 merge-base)의 파일에서 실행합니다.
base 파일은 임시 index로 임시 디렉터리에 풀어서 worktree·ref·index를 바꾸지 않고, 추적되는 파일은 모두 들어갑니다. 드라이버는 각
트리의 현재 디렉터리(또는 `--project-dir`)에서 실행됩니다. merge-base가 없는 얕은 clone에서는 기본 원격 브랜치의 끝을 쓰고 그렇다고
알립니다. 기본 입력은 `CLAUDE_CONFIG_DIR`(없으면 `~/.claude`)에서 최신 세션부터 읽고, 20만 개를 넘으면 최신 것만 읽었다고 알립니다.
`--timeout`(기본 10분)은 두 실행을 함께 묶고, 넘으면 드라이버의 프로세스 그룹 전체를 끝냅니다. 판정이 바뀐 입력을 전이(`allow → deny`, 가장 큰 8개. `--transitions`)와
묶음별로 보입니다. 묶음은 Bash 명령이면 실행하는 프로그램(`cd dir &&`와 대입은 건너뜀), 다른 입력이면 첫 단어, 드라이버가 탭 뒤에
적으면 그 이름(`deny\tsql`)입니다. 비교는 줄 전체로 하므로 탭 뒤의 이유만 바뀌어도 바뀐 것으로 셉니다. 예시는 한 줄이고 자격 증명 모양(AWS 키, JWT, bearer 토큰, URL과 플래그의 비밀번호)은 가리되
UUID와 커밋 해시는 두지 않습니다. base에서 드라이버가
돌지 못하면(새 함수) 이 트리의 판정을 같은 묶음으로 보입니다. Go 드라이버는 저장소 밖에 둬도 됩니다. 모듈 안에서 `go run /tmp/driver.go`로
실행하면 import를 찾습니다. internal 패키지를 import하는 드라이버는 Go 규칙상 그렇게 못 하므로 `--copy /tmp/driver.go`로 넘기고
`--driver 'go run ./_autopus_replay_driver'`로 실행합니다. 복사본은 실행 동안만 두 트리에 있다가 지워집니다. 검증 라운드는 변경이 사용자나 세션이 만든 입력을 분류·파싱할 때 리뷰어에게 이것을 돌리게 합니다. 기본 입력은
이 저장소와 그 worktree에서 세션이 실행한 명령이고(`--all-projects`면 모든 프로젝트), 출력한 예시는 다른 도구 출력처럼 세션에 들어가
모델 제공자에게 갑니다. 드라이버는 바뀐 코드를 부를 뿐 입력 자체를 실행하지 않아야 합니다.

<a id="qa-hunt"></a>
## QA 버그 헌트

`/auto qa`를 하위 명령 없이 부르거나 자연어로 요청하면 두 단계가 돕니다.

1. **사용자 시나리오.** 사용자 요청만으로 쓴 수락 기준에 따라, 사용자가 쓰는 방식 그대로 변경을 실행합니다:
   `auto qa intent`(질문의 선택지마다 설명이 붙습니다)나 해당 SPEC으로 기준을 정하고, 커밋하지 않은 변경이면
   `auto qa go <id> --auto --no-loop` 뒤 `auto qa exec --all`로 작업 트리를 돌립니다. 커밋된 깨끗한 트리에서는
   `auto qa go <id> --auto`가 자체 loop 브랜치에서 시나리오를 돌리고 실패를 고칩니다.
2. **헌트.** AI 플레이테스터가 게임 버그를 찾듯이 움직입니다. `qa-explorer` 에이전트는 제품을 어떻게
   조작하는지 알아내려고만 코드를 읽고, 실제로 제품(CLI, 서버, UI, 라이브러리 API)을 실행하고 조작하면서
   작성자가 떠올리지 못한 실패를 찾습니다. 버그 말고도 두 종류를 더 찾습니다.
   - `policy_mismatch`: 제품 정책(SPEC, 문서, `--help`, 비즈니스 규칙)이나 프로젝트 규칙(`CLAUDE.md`,
     `AGENTS.md`, rules)을 어기는 동작. 규칙 원문을 `policy.source`와 `policy.quote`에 그대로 인용하고,
     `auto qa hunt verify`가 인용이 그 파일에 실제로 있는지 확인합니다.
   - `inefficiency`: 같은 결과를 필요 이상의 일로 내는 것(중복 호출, N+1 쿼리, 불필요한 재빌드, 명시된
     예산 초과). 잰 숫자와 기준의 근거를 `measure`에 적습니다.

   `auto qa hunt verify`는 근거가 빠진 두 종류의 finding을 받지 않습니다. 인용하거나 잴 수 없는 것은
   `.autopus/qa/hunt/observations.md`에 관찰로만 남고, 버그로 치지 않으며 자동으로 고치지 않습니다.

- 의심 하나마다 `.autopus/qa/hunt/findings/<id>/finding.json`과 `repro.sh`를 남깁니다. `repro.sh`는 버그가
  있으면 exit 1, 고쳐졌으면 exit 0으로 끝납니다.
- `qa-explorer`는 `.autopus/qa/hunt/` 아래에만 씁니다. 제품 코드, 테스트, 설정은 고치지 않습니다. 만든
  사람과 확인하는 사람을 나누는 것이 이 에이전트를 따로 둔 이유입니다.
- `auto qa hunt verify`가 repro를 모두 다시 돌리고 이렇게 분류합니다.

| 판정 | 뜻 |
| --- | --- |
| `confirmed` | repro가 매번 실패한다. 버그다. |
| `flaky` | 일부 실행에서만 실패한다. |
| `not_reproduced` | repro가 통과한다. 처음부터 버그가 아니었거나 고쳐졌다. |
| `broken_repro` | repro 자체가 제대로 돌지 못했다. |

인정하는 것은 `confirmed`뿐이고, 나머지는 의심으로 따로 보고합니다. 작업하던 에이전트는 확인된 finding을
고치고 `auto qa hunt verify`가 `not_reproduced`를 낼 때까지 다시 돌립니다. 통과시키려고 repro를 고치지는
않습니다.

```bash
auto qa hunt verify                       # 모든 finding을 다시 실행 (기본 각 2회)
auto qa hunt verify --id <id> --runs 3    # finding 하나를 더 여러 번
auto qa hunt verify --json --fail-on-confirmed   # CI: 확인된 버그가 있으면 exit 1
```

그 밖의 flag: `--dir`(프로젝트 루트), `--timeout`(repro 1회당, 기본 2분).

**시나리오가 버그를 잡는지 재기.** `auto qa mutate`는 제품 소스에 작은 결함을 하나씩 심은 임시 복사본에서
exec case를 돌리고, 아무 case도 못 잡은 결함을 보고합니다. 원본은 쓰지 않습니다.

```bash
auto qa mutate                    # 기본 20개, 살아남은 결함을 파일:줄·바뀐 코드·힌트와 출력
auto qa mutate --max 50 --min-score 0.7   # CI: 잡은 비율이 70% 미만이면 exit 1
```

`auto qa`의 나머지(QAMESH journey, `auto qa run`, `auto qa release`, `auto qa report` 등)는 선언된 journey와
릴리스 근거용으로 그대로 있습니다. `auto qa --help`를 보세요.

<a id="routes"></a>
## 교훈이 조건부 점검이 된다

테스트·리뷰·SPEC을 모두 통과했는데 나중에 실제 실행에서 드러난 결함을 *escape*라고 부릅니다. 검증 라운드가 이것을
기록하고, 프로젝트는 그 기록에서 점검을 키웁니다. 검증이 강제하는 내용을 바꾸는 단계는 모두 사람이 정합니다.

```bash
auto checklist record --pattern "publish-back이 provider가 쓸 수 있는 심볼릭 링크를 따라감" \
  --missed-by "stub provider로 돈 단위 테스트" --when-path "internal/publish/**" \
  --evidence-command ./repro.sh --evidence-before-exit 1 --evidence-after-exit 0
auto checklist propose        # 두 커밋에서 반복됐거나 재현됨 → 관찰 모드 후보
auto checklist refute --all   # 초안을 쓴 provider와 다른 provider가 후보마다 반증을 시도
auto checklist status         # 교훈, 후보, 승인 대기열, 점검 상태
auto checklist approve CHK-001-3fa9c1   # 사람: 관찰 모드로 점검 추가 (접미사 이전 id인 CHK-001도 그대로 동작)
auto checklist run            # diff 조건에 맞는 점검만 적용
```

- 교훈은 서로 다른 커밋에서 반복됐거나, 재현 명령이 수정 전 실패·수정 후 통과했을 때만 후보가 됩니다. 나머지는
  `후보 조건 미충족` 또는 `재현 실패`로 보고됩니다.
- 반증된 후보는 승인 대기열에서 빠지지만 기록은 남습니다. 초안을 쓴 provider 말고 쓸 수 있는 provider가 없으면 후보는
  대기 상태로 남습니다.
- `run`은 기준 커밋 트리에서 점검을 읽습니다. 그래서 변경이 자신을 평가하는 점검을 바꿀 수 없습니다. 점검은 diff가
  `when`(경로 glob 또는 추가된 줄의 키워드, 둘 다 있으면 맞은 파일 안의 키워드)에 맞을 때만 적용됩니다.
  - 관찰 모드 점검이 문제를 잡으면 기록만 하고 실패시키지 않습니다.
  - `auto checklist promote`로 강제 모드가 된 점검이 문제를 잡으면 exit 1입니다.
  - `verify` 명령이 없는 점검은 리뷰어의 기준이 됩니다.
- `status`는 관찰 모드에서 두 번 잡은 점검의 승격을 제안합니다. 50번 적용되는 동안 잡은 것이 없는 점검은 퇴역 후보로
  보고합니다(`--retire-after`). `retire`해도 파일은 남습니다.

## 세션의 낭비가 하네스 규칙이 된다

Claude Code Stop hook은 세션 시간이 어디에 쓰였는지도 잽니다. 백그라운드에서, 모델 호출 없이 잽니다. 테스트 대기, 리뷰,
다시 리뷰했지만 그 뒤에 고친 것이 없는 변경, 이유별 Stop hook 차단, timeout을 `.autopus/runtime/harness/`에 기록합니다.

```bash
auto harness report           # 시간 비중, 세션 3개 이상에서 나온 낭비 패턴, 승인한 규칙의 효과
auto harness status           # 후보: 승인 대기열 먼저, 나머지는 상태별, 모델 비용 포함
auto harness approve HL-001   # 사람: 임시 규칙을 .claude/rules/harness-lessons.md에 씀
auto harness encode HL-001    # 교훈을 이 저장소의 검사로 바꾸는 방법
auto harness encode HL-001 --layer lint --check 'sh scripts/lint-timers.sh' --repro "$p"
auto harness retire HL-001    # 규칙을 다시 뺌
```

- 패턴이 처음 세션 3개에 이르면, 같은 백그라운드 실행이 review provider 하나로 규칙 초안을 쓰고 다른 provider에게
  반증을 맡깁니다. 반증된 후보는 승인 대기열에 오르지 않습니다. 초안을 쓴 provider 말고 쓸 수 있는 provider가 없으면
  후보는 대기 상태로 남습니다.
- 리뷰 지적도 출처입니다. 같은 백그라운드 실행이 리뷰어의 보고서(동기 리뷰 결과, 백그라운드 리뷰어의 메시지)에서
  `파일:줄` 지적을 읽습니다. 프로젝트 밖 경로, 코드 블록 안의 재현 명령, 재리뷰의 상태 표는 세지 않습니다. 한 영역(경로의
  앞 두 단계)에서 세션 3개 이상에 지적이 나오면 `review-area:<영역>` 패턴이 됩니다. 그 초안은 lint·타입 검사·테스트로
  잡을 수 있는 하나의 반복된 실수를 써야 하고, 그런 실수가 없으면 NONE으로 답합니다. NONE이면 후보를 만들지 않고 실패한
  초안처럼 기다립니다. 경로는 저장소의 worktree와 파일 목록으로 해석하고, 지적 속 비밀값은 기록할 때 가리며, 리뷰 영역
  교훈은 retire 후보로 올리지 않습니다. 이렇게 나온 교훈은 `encode`로 검사가 되는 것을 전제로 합니다.
- 승인할 때 git 디렉터리 안에 남긴 반증 기록을 확인합니다. 그래서 후보 파일을 고쳐 판정을 꾸밀 수 없습니다.
  승인 기록은 기계마다 따로 남기 때문에, 이 순환은 자기가 쓴 규칙 파일만 고치고 git이 추적하는 파일은 건드리지 않습니다.
  `auto update`는 규칙 파일을 쓰지도 지우지도 않습니다.
- 승인한 교훈은 임시 글 규칙입니다. 승인하면 작업 에이전트용 지시가 나오고, 에이전트가 코드베이스를 읽어 가장 강한 층에서
  교훈을 막습니다. 층의 순서는 실수 자체를 쓸 수 없게 하는 API, lint·타입 검사, 테스트, hook이고, 어느 것도 맞지 않을 때만
  글로 남깁니다. `encode`는 검사를 직접 세 번 실행합니다. 지금 트리에서 통과해야 하고, 그 복사본에서 통과해야 하고, 복사본에
  실수를 재현한 patch를 커밋하면 실패해야 합니다. 복사본은 프로젝트의 object만 빌려 쓰는 임시 저장소라서 지금 트리, index,
  worktree 목록, stash, hook을 건드리지 않습니다. 복사본에는 git이 무시하는 파일(node_modules, venv, 빌드 산출물)이 없으니,
  그것이 필요한 검사는 직접 준비해야 합니다. 검사가 실행하는 스크립트를 고치는 patch나, 적용하면 검사가 아예 시작되지 않는
  patch는 거부합니다. 검사가 읽는 설정 파일을 고친 patch는 잡지 못하므로, `status`가 patch마다 바꾼 파일을 보여 줍니다. 이 증명이 있어야 교훈이 규칙 파일에서 빠지고, 기록은 승인 기록 옆 git 디렉터리에 남습니다.
  `--layer text --reason`은 글 규칙을 남기고 검사가 맞지 않는 이유를 기록합니다. 나중에 증명하면 그 기록을 대신합니다.
- 보고서는 승인한 규칙마다 그 패턴을 승인 전후로 비교합니다(패턴이 나온 세션 비율, 세션당 분). 승인 뒤 세션이 5개 쌓이면
  낭비가 5분의 1 이상 줄었는지 판정하고, 줄지 않았으면 retire 후보로 표시합니다.
- provider는 빈 임시 저장소에서 초안을 쓰고 반증합니다. 프롬프트에 측정값이 다 들어 있어 둘러볼 파일이 필요 없기 때문입니다
  (claude 초안이 프로젝트 안에서는 약 5.1만 토큰, 빈 저장소에서는 1.1만~2만 토큰).
- `AUTOPUS_HARNESS_FEEDBACK=off`로 끕니다. Stop hook이 세션 기록을 넘겨 주는 Claude Code 세션만 잽니다.

## 라우트

코딩 에이전트의 채팅창에서 실행합니다.

| 라우트 | 하는 일 |
| --- | --- |
| `/auto review` | 바뀐 코드를 TRUST 5(Tested, Readable, Unified, Secured, Trackable) 기준으로 검토하고, 프로젝트의 build·test·lint 명령 결과를 근거로 씁니다. 여러 provider에 나눠 맡길 수 있습니다. |
| `/auto qa` | 기본은 QA 버그 헌트, 선언된 journey와 릴리스 근거에는 QAMESH. |
| `/auto secure` | 보안 헌트: `auto secure scan --json`으로 스캐너 단서를 모으고, 바뀐 범위의 위협 모델을 짧게 세운 뒤, 사용자 소유의 로컬·스테이징 대상에 실제 공격을 시도합니다. `auto qa hunt verify`가 재현 스크립트로 확인한 것만 취약점으로 보고하고, 나머지는 "확인되지 않음"으로 따로 적습니다. `--multi`는 `auto orchestra secure`를 더하고, 경로를 주면 범위를 좁힙니다. |
| `/auto verify` | 프론트엔드 UX 검증: 바뀐 UI의 Playwright 스크린샷과 시각 분석. |
| `/auto test` | `.autopus/project/scenarios.md`의 E2E 시나리오를 `auto test run`으로 실행. |
| `/auto sync` | diff를 읽고 그 변경이 낡게 만든 문서(README, ARCHITECTURE, CHANGELOG, `docs/`, `.autopus/project/*.md`)만 고친 뒤, 문서가 이름 붙인 명령·flag·경로가 실제로 있는지 확인합니다. SPEC이 없어도 됩니다. |
| `/auto update` | 생성된 하네스 파일을 새로 고칩니다. |
| `/auto doctor` | 설치된 플랫폼 연결을 점검합니다. |
| `/auto browse` | browser-automation 스킬의 별칭. |

플랫폼별 문법:

- **Claude Code, Antigravity CLI, Oh My Pi**: `/auto <route>`
- **OpenCode**: `/auto <route>` 또는 `/auto-<route>`
- **Codex**: `$codex-auto-<route>`, 또는 `.agents/plugins/marketplace.json`의 로컬 플러그인을 설치한 뒤
  `@auto <route>`

<a id="installed"></a>
## 설치되는 것

| 종류 | 설치 내용 |
| --- | --- |
| 에이전트 (4) | `reviewer`, `qa-explorer`, `frontend-specialist`, `ux-validator` |
| 규칙 (4) | `language-policy`, `lore-commit`, `file-size-limit`, `autonomy` |
| 스킬 (11, +2) | `review`, `verification`, `qa-hunt`, `secure-hunt`, `stack-freshness`, `qa-autopilot`, `frontend-verify`, `browser-automation`, `playwright-cli`, `testing-strategy`, `lore-commit`; `machine_ops`가 켜져 있으면 `disk-triage`, `ci-optimize`도 |
| 라우트 | `review`, `qa`, `secure`, `verify`, `test`, `sync`, `update`, `doctor`, 그리고 `browse` 별칭 |
| Hook | Claude Code Stop hook `auto verify stop`, Lore `commit-msg` git hook |

`autonomy` 규칙은 에이전트가 단계마다 허락을 구하지 말고 일을 끝까지 진행하게 합니다. 결정이 정말
사용자의 몫일 때는 객관식으로 물어야 하고(Claude Code에서는 추천 선택지를 맨 앞에 둔 `AskUserQuestion`
도구), 열린 질문은 하지 않습니다. 데이터 삭제, force-push, 배포, 메시지 전송처럼 되돌리기 어렵거나
바깥으로 나가는 행동은 여전히 사용자 확인을 받습니다.

Claude Code에서 `lore-commit`은 항상 켜진 규칙이 아니라, 에이전트가 셸 명령을 실행할 때 불러오는 조건부
규칙으로 들어갑니다.

### Lore 커밋

`commit-msg` hook은 Lore 형식을 검사합니다. type과 scope가 있는 제목(`feat`, `fix`, `refactor`, `test`,
`docs`, `chore`, `perf`, `merge`, `revert`), `🐙 Autopus <noreply@autopus.co>` 서명, `lore.required_trailers`에
적힌 trailer(기본 `Constraint`), 그리고 `lore.forbidden_trailers`(기본 `Co-Authored-By`)에 든 trailer가 없는지를
봅니다. `auto check --lore`도 같은 검사를 합니다.

### 멀티프로바이더 리뷰

`/auto review`는 `auto orchestra review`를 통해 여러 provider CLI에 리뷰를 맡기고, consensus나 debate 전략과
judge로 결과를 모을 수 있습니다. provider는 `orchestra.providers`에서 정합니다. 새 설정에는 `claude`, `codex`,
`gemini`(`agy` 바이너리)가 들어가고, provider를 OMP를 거쳐(`backend: omp`) 돌릴 수도 있습니다. provider별 리뷰
model은 `auto quality review model <provider> <model>`로 바꿉니다.

<a id="platforms"></a>
## 플랫폼

`auto init`이 찾아낸 지원 CLI마다, `autopus.yaml` 하나에서 그 CLI의 네이티브 파일을 만듭니다.

| 플랫폼 | 생성되는 표면 |
| --- | --- |
| **Claude Code** | `.claude/agents/autopus/`, `.claude/rules/autopus/`, `.claude/skills/<name>/SKILL.md`, `.claude/hooks/autopus/`, `.claude/settings.json`(Stop hook), `CLAUDE.md` |
| **Codex** | `.codex/skills/codex-<name>/SKILL.md`, `.codex/agents/`, `.codex/hooks.json`, `.codex/config.toml`, `.agents/plugins/marketplace.json`, `.autopus/plugins/auto/`, `AGENTS.md` |
| **Antigravity CLI** | `.agents/plugins/autopus/`, `.agents/hooks.json`, 그리고 호환용 `.gemini/`·`GEMINI.md` |
| **OpenCode** | `.opencode/agents/`, `.opencode/commands/`, `.opencode/rules/`, `.opencode/plugins/`, `.agents/skills/`, `AGENTS.md`, `opencode.json` |
| **Oh My Pi (OMP)** | `.omp/agents/`, `.omp/rules/autopus-*.md`, `.omp/skills/<name>/SKILL.md`, `.omp/commands/` |

플랫폼마다 hook이 싣는 것. 규칙 버전 알림과 OpenCode 게이트는 설치된 CLI(Codex 0.170.0, Antigravity CLI 1.5.18,
Gemini CLI 0.52.0, OpenCode 2.0.10, omp 18.18.6)에서 loopback 모델로 실제로 도는 것을 확인했습니다.

| 플랫폼 | Stop 게이트(`auto verify stop`) | 규칙 버전 알림 |
| --- | --- | --- |
| Claude Code | `.claude/settings.json`의 `Stop` | `UserPromptSubmit`: `auto rules sticky`(규칙 본문도 다시 붙임) |
| Codex | `.codex/hooks.json`의 `Stop` | `UserPromptSubmit`: `auto rules notice --platform codex`(`/hooks`에서 hook을 신뢰한 뒤) |
| Antigravity CLI | `.agents/hooks.json`의 `Stop`(`--dialect agy`) | `PreInvocation`: `auto rules notice --platform agy`. 모델 호출마다 불리므로 턴의 첫 호출에만 답합니다 |
| Gemini CLI(호환용 `.gemini/settings.json`) | 없음: Antigravity adapter는 Gemini `AfterAgent` 게이트를 등록하지 않습니다 | `BeforeAgent`: `auto rules notice --platform gemini`(신뢰한 폴더에서) |
| OpenCode 2.x | plugin, `session.execution.succeeded`에서 | plugin: 세션 `prompt` hook, `context` hook의 system prompt로 전달 |
| OpenCode 1.x | 없음(확인할 1.x host가 없음) | 없음(같은 이유) |
| omp | 확장 `.omp/extensions/autopus-stop-gate.ts`, `agent_end`에서 | 같은 확장, `before_agent_start`에서. Stop 검사가 하나라도 켜져 있을 때만, 그리고 `.omp/extensions`를 잠그는 OMP context policy에서는 없음 |

알림은 세션의 첫 프롬프트에서 그 세션이 읽은 지시(루트 문서, 규칙, 에이전트 정의; 스킬은 제외)를 어느 `auto` 버전이
만들었는지 말하고, 그 파일이 바뀌면 한 번 알립니다. 막지 않습니다. `AUTOPUS_RULE_NOTICE=off`로 끕니다. 같은 기계에
`rules notice`가 없는 옛 `auto`가 있으면 업그레이드할 때까지 hook이 실패(막지 않는 경고)합니다.

플랫폼 목록은 `auto platform add|remove|list`로 관리하고, `auto doctor`로 생성 파일이 제대로 연결됐는지
확인합니다. Antigravity에는 선택 기능인 REA 역공학 MCP를 위한 `rea-mcp-guard` 규칙도 남아 있습니다. REA MCP는
`--rea`(또는 wizard에서 Yes)를 고르고 Node 버전이 맞을 때만 `auto init`이 등록합니다.

<a id="install"></a>
## 설치

이 페이지 맨 위의 한 줄 명령을 에이전트 채팅창에 붙여넣거나 터미널에서 실행하세요. 설치 스크립트는 `auto`
CLI와 `autopus` 별칭을 설치하고, 필요한 도구를 확인해 `git`, GitHub CLI처럼 빠진 필수 도구를 설치합니다.
`auto init`은 실행하지 않습니다.

<details>
<summary>다른 설치 방법</summary>

```bash
# Homebrew (macOS)
brew install --cask Insajin/autopus/auto

# go install (Go 1.26 이상)
go install github.com/insajin/autopus-adk/cmd/auto@latest

# 소스에서 빌드
git clone https://github.com/autopus-ai/autopus-adk.git
cd autopus-adk && make build && make install
```

`make install`은 `$(go env GOPATH)/bin`에 복사합니다. 다른 곳에 두려면 `INSTALL_DIR=...`를 넘기세요.

설치 스크립트 환경 변수: `INSTALL_DIR`(기본 `/usr/local/bin`), `VERSION`(기본 최신).

Homebrew 6 이상에서는 기존 설치가 ADK cask를 명시적으로 신뢰해야 할 수 있습니다. Homebrew가
`Refusing to load cask insajin/autopus/auto from untrusted tap`을 보이면
`brew trust --cask insajin/autopus/auto`를 실행하세요. `auto doctor`는 이 상태를
`doctor.homebrew.tap_trust`로 보고합니다.

</details>

그다음 프로젝트를 초기화합니다.

```bash
cd your-project
auto init          # 대화형. 기본값으로는 --yes, 플랫폼 선택은 --platforms claude-code,codex
auto doctor        # 설치된 연결 점검
```

자주 쓰는 `auto init` flag: `--yes`, `--platforms`, `--project`, `--dir`, `--no-review-gate`,
`--statusline-mode keep|merge|replace`, `--rea` / `--no-rea`.

### 최신 상태로 유지하기

```bash
auto update --self   # auto 바이너리 업데이트 (publisher 서명과 SHA256 검증)
auto update          # 설치된 바이너리의 템플릿으로 이 프로젝트의 하네스 파일을 다시 생성
```

`auto update --preview`(`--plan`, `--dry-run`도 같음)는 쓰지 않고 바뀔 파일만 보여 줍니다. `CLAUDE.md`,
`AGENTS.md` 같은 파일에서 `AUTOPUS:BEGIN` / `AUTOPUS:END` 마커 밖에 쓴 내용은 남습니다. 그 밖의 생성 파일은
덮어쓰고, 원본은 `.autopus/backup/<timestamp>/` 아래에 백업합니다. `--workspace`는 메타 워크스페이스 안의
하위 Git 리포까지 업데이트합니다.

### 0.50.x에서 올라올 때

v0.51.0부터 하네스는 위에 적은 검증 표면만 설치합니다. 프로젝트마다 `auto update --self && auto update`를
실행하세요.

- `auto update`는 플랫폼 manifest에 기록된 예전 표면을 지웁니다. 라우트 `plan`, `go`, `fix`, `idea`, `setup`,
  `status`, `goal`, `map`, `why`, `secure`, `dev`, `canary`, `reverse`, 은퇴한 에이전트 14개(planner, executor,
  tester, architect, spec-writer 등), 은퇴한 스킬과 규칙(`branding`, `subagent-delegation`, `worktree-safety`
  등), Claude `.claude/workflows/*.js`가 대상입니다.
- 한 번도 업데이트하지 않은 설치는 `auto platform remove <platform>`으로 정리할 수 있습니다.
- 새 설정의 기본값은 `methodology.mode: none`입니다. `tdd` + `enforce: true`는 `auto verify stop`의 테스트 먼저 확인으로
  집행되고, 그 밖의 예전 방법론 설정은 `auto doctor`와 `auto check`에서 실패가 아니라 안내로 보고됩니다.
- CLI 명령은 바이너리에 그대로 있고 계속 동작합니다. 생성되는 스킬·규칙·hook이 부르지 않는 구현 하네스 명령
  16개(`auto pipeline`, `auto fix`, `auto experiment`, `auto learn` 등)는 `auto --help`에 더 이상 나오지 않고,
  다음 릴리즈에서 지웁니다.

<a id="configuration"></a>
## 설정

모든 설정은 `autopus.yaml`에 있습니다. 검증과 관련된 key만 남긴 예시입니다.

```yaml
project_name: my-project
platforms: [claude-code, codex]

language:
  comments: en          # 코드 주석
  commits: en           # 커밋 메시지
  ai_responses: en      # 에이전트 응답

architecture:
  max_file_lines: 300   # file-size-limit의 선택적 상한. 없거나 0이면 권고만

hooks:
  verify_stop: true     # Claude Code Stop hook (없으면 켜짐)
  verify_stop_budget: 8m # Stop hook 검증 예산, 1m~30m (없으면 8m)
  secret_stop: true     # Stop hook 안의 자격 증명 확인 (없으면 켜짐)
  version_stop: true    # Stop hook 안의 버전 확인. {max_major_behind: N}도 가능 (없으면 켜짐, N=0)
  language_stop: true   # 응답 언어 Stop hook (없으면 켜짐, ai_responses가 ko·ja·zh일 때만)
  pre_commit_lore: true # Lore commit-msg hook
  pre_commit_arch: true

lore:
  enabled: true
  required_trailers: [Constraint]
  forbidden_trailers: [Co-Authored-By]   # 기본값. []이면 허용

orchestra:              # 멀티프로바이더 리뷰용 provider
  enabled: true
  default_strategy: consensus
  judge: claude
  providers:
    claude:
      binary: claude
    codex:
      binary: codex
```

설정 하위 명령은 `auto config --help`에서, 품질 프리셋과 리뷰 model 선택은 `auto quality`에서 합니다.

프리셋, 에이전트별 model, OMP model pin, 리뷰 model, REA MCP flag는 [docs/quality.ko.md](quality.ko.md)에 정리했습니다.

<a id="security"></a>
## 보안 스캔

`auto secure scan`은 이미 설치된 보안 스캐너를 실행하고 결과를 하나로 요약합니다.

```bash
auto secure scan                    # 현재 디렉터리
auto secure scan --dir ./service --json
auto secure scan --staged           # gitleaks: stage된 변경만
auto secure scan --log-opts origin/main..HEAD --fail-on critical
```

`--dir`의 파일로 생태계를 알아내고, 설치된 스캐너를 실행합니다.

| 스캐너 | 조건 | 명령 |
| --- | --- | --- |
| gitleaks | 항상 | git 작업 트리면 `gitleaks git`, 아니면 `gitleaks dir` (8.19 이전 릴리스는 `detect`/`protect`) |
| govulncheck | `go.mod` | `govulncheck -format json ./...` |
| npm / pnpm / yarn | `package.json`과 lockfile | `npm audit --json`, `pnpm audit --json`, `yarn audit --json`, `yarn npm audit --json`(Berry) |
| cargo audit | `Cargo.lock` | `cargo audit --json` |
| pip-audit | `requirements*.txt` | `pip-audit -f json --no-deps --disable-pip -r ...` |

설치되지 않은 스캐너나, lockfile·requirements 파일이 없는 프로젝트는 이유를 적고 건너뜁니다. 아무것도 설치하지
않습니다. pip-audit는 환경을 만들지 않고 적힌 버전 그대로 검사합니다. audit 명령과 govulncheck는 advisory
데이터베이스를 네트워크로 조회합니다. 각 스캐너는 프로젝트 디렉터리에서 시간 제한(`--timeout`, 기본 5분) 안에 돕니다.

발견은 한 가지 모양(`tool`, `kind`(secret 또는 vuln), `id`, `severity`, `package`/`file`, `location`,
`fixed_version`, `summary`)으로 모입니다. secret 값은 출력하지 않습니다. gitleaks는 `--redact`로 실행하고, 파서는
`Secret`·`Match` 필드를 읽지 않으며, secret은 `파일:줄`, 규칙, fingerprint(`.gitleaksignore`에 쓰는 형식)로만 보입니다.

종료 코드: 발견이 `--fail-on`에 닿으면 1(기본 `high`: secret 전부, 또는 high·critical 취약점. govulncheck, cargo
audit, pip-audit는 등급을 주지 않으므로 high로 셉니다), 다른 문제 없이 스캐너가 실패했으면 2, 그 밖에는 0입니다.
설치된 스캐너가 하나도 없어도 0입니다. `--fail-on`은 `none`, `secret`, `critical`, `high`, `medium`, `low`를 받습니다.

## 의존성 버전

`auto deps`는 모델의 기억 대신 레지스트리에 묻습니다.

```bash
auto deps latest npm:react             # 19.x, 출처 URL과 조회 시각
auto deps latest image:postgres        # Docker Hub 공식 이미지, 숫자 릴리스 태그만
auto deps latest toolchain:node        # current와 active LTS
auto deps latest django                # 생태계 없이 쓰면 프로젝트 manifest에서 찾는다
auto deps outdated                     # 직접 의존성, 툴체인 고정, 이미지를 최신 stable과 비교
auto deps outdated --dir ./service --json
```

| 생태계 | 출처 |
| --- | --- |
| `go:` 모듈 | `GOPROXY`(기본 proxy.golang.org)의 `/@latest` |
| `npm:` | registry.npmjs.org의 `dist-tags.latest`, 또는 단순한 `.npmrc`가 지정한 registry(전역 또는 scope별) |
| `pypi:` | pypi.org JSON API |
| `crates:` | crates.io API(`max_stable_version`) |
| `image:` | Docker Hub 태그. `node`, `golang`, `python` 이미지는 아래 툴체인 출처를 쓴다 |
| `toolchain:go` | go.dev/dl |
| `toolchain:node` | nodejs.org/dist/index.json. `engines`, `.nvmrc`, `node:` 이미지는 active LTS와 비교한다 |
| `toolchain:python` | endoflife.date(릴리스 주기) |

릴리스 cooldown: 라이브러리(`npm:`, `pypi:`, `crates:`, `go:`)의 "latest"는 나온 지 7일이 지난 가장 새 stable입니다.
악성 버전은 대개 배포 뒤 며칠 안에 발견되어 회수되기 때문입니다. `auto deps latest`는 이 정착된 버전을 먼저 보이고,
더 새 버전이 아직 기간 안이면 `newest` 줄에 날짜와 함께 적습니다. 정착된 버전이 없으면 언제 정착되는지 알려 줍니다.
배포 시각은 npm 문서의 `time`, PyPI 업로드 시각, crates.io 버전 목록, Go proxy의 `.info`에서 읽고, 이미지와 툴체인은
대상이 아닙니다. Stop hook은 새로 고정한 라이브러리 버전이 기간 안이면 한 번 막고 정착된 버전을 알려 줍니다
(`version-pin: <name> <reason>`이면 보안 수정처럼 통과). "뒤처짐" 판정도 정착된 버전을 기준으로 해서 그것을 고른 것은
막지 않습니다. 레지스트리가 회수한 버전(npm의 unpublish·deprecated, PyPI·crates.io의 yanked)은 권하지 않고, 그 버전을 고정하면
경고합니다. `numpy<2`처럼 배타적 상한만 있는 범위는 특정 버전을 고정하지 않으니 판정하지 않고, `^19.3.1`·`~=19.3.1`·
`>=19.3.1`은 적힌 버전으로 판정합니다. 배포 시각을 모르면 정착됐다고 하지 않고 경고만 하며, 그런 답은 캐시하지 않습니다. `AUTOPUS_DEPS_COOLDOWN_DAYS`로 일수를 바꾸고(0이면 끔, 잘못된 값은
경고하고 7일), 이 아이디어는 npm의 `min-release-age`에서 왔습니다.

pre-release는 "latest"가 되지 않습니다. `outdated`는 각 고정을 `current`, `minor-behind`, `major-behind (N)`(릴리스
라인 N개 뒤. Go·Python 툴체인과 `0.x` 패키지는 minor 하나가 한 라인), `unknown`, `skipped`로 나누고 항상 0으로
끝납니다. 개인정보: `GOPRIVATE`, `GONOPROXY`, `GONOSUMDB`(환경 변수나 `go env -w`)에 걸린 Go 모듈은 proxy로 보내지
않고, `GOPROXY=off`/`direct`이면 unknown입니다. `PIP_INDEX_URL`이 사설 index를 가리키면 PyPI 조회를 건너뛰고,
Docker Hub가 아닌 registry의 이미지, digest, 변수는 보지 않습니다. 요청은 각각 5초 timeout으로 네 개씩 돌고,
답은 `$XDG_STATE_HOME/autopus/deps`(없으면 `~/.local/state/autopus/deps`, `AUTOPUS_DEPS_CACHE_DIR`로 변경)에
24시간 캐시합니다. `AUTOPUS_DEPS_OFFLINE=1`이면 캐시로만 답합니다. 언제 조회하고 어떻게 의도적으로 고정하는지는
`stack-freshness` 스킬이 알려 줍니다.

## 머신 운영 도구 (`machine_ops`)

`auto init`으로 새로 만든 프로젝트에는 `machine_ops: false`가 들어가고, 검증 핵심만 설치됩니다. 여러 에이전트 세션이
함께 쓰는 머신(CI 호스트, 공용 작업 머신)에서는 `machine_ops: true`로 디스크 게이트, 자동 디스크 회수, `disk-triage`·
`ci-optimize` 스킬을 더하세요. `autopus.yaml`에 이 키가 없는 프로젝트(키가 생기기 전에 만든 것)는 지금처럼 모두
켜져 있습니다. `hooks.disk_gate`나 `disk.reclaim.auto`를 직접 적으면 어느 쪽이든 그 값이 이기고,
`skills.compiler.bundles: [ops]`로 두 스킬만 다시 넣을 수 있습니다. `auto disk` 명령은 모든 프로젝트에서 동작합니다. CPU 게이트(`AUTOPUS_CPU_GATE=on`)는 디스크 게이트의 hook을 통해 돌므로, `machine_ops`가 꺼져 있으면 `hooks.cpu_gate: true`도 필요합니다.
이 키를 모르는 오래된 `auto`는 파일을 거부하므로, 그 파일을 읽는 모든 머신의 `auto`를 먼저 올리세요.

## 디스크 공간

에이전트는 빌드하고, 테스트하고, 패키지를 설치하고, worktree를 만듭니다. 한 머신에서 세션 여러 개가 함께
돌면 여유 공간이 한 시간 안에 수십 GiB씩 오르내릴 수 있습니다. 디스크가 차면 빌드가 `no space left on
device`로 실패하는데, 이 실패는 코드 문제처럼 보입니다. `auto disk`는 무엇이 늘고 있는지 보여 주고, 공간이
모자랄 때 무거운 명령이 시작되지 않게 막고, 끝난 작업을 작업 중에 정리합니다.

```bash
auto disk status                       # 여유 공간, 모든 소비자, 지난 한 시간 동안 늘어난 것
auto disk check --need 8               # 8 GiB(또는 disk.min_free_gb)가 없으면 exit 3
auto disk reclaim                      # dry run: 회수 대상 목록
auto disk reclaim --apply              # 실제로 지운다
auto disk trim --apply                 # 쉬고 있는 Go 빌드 캐시 항목을 지운다
auto disk lease --need 8 -- go test ./...   # 머신 전체 예약을 잡고 무거운 단계를 실행한다
auto disk log                          # trim, reclaim, 경고, 게이트가 한 일
```

**status가 재는 것.** Go 빌드 캐시와 작업 디렉터리, linked worktree(그 안의 `node_modules`와 Cargo
`target`), 세션 scratchpad(그 안의 1 GiB 이상 파일), 그리고 내 머신에 있는 것만: Go 모듈 캐시, npm, pnpm,
yarn, bun, Cargo registry, pip, uv, Gradle, Maven, Xcode DerivedData와 시뮬레이터(macOS), Docker Desktop,
colima, lima, podman의 VM 디스크, 읽을 수 있을 때 `/var/lib/docker`(Linux). VM 디스크 이미지는 sparse이므로
할당된 크기를 셉니다. 각 측정에는 시간 예산이 있고, 예산 안에 다 세지 못한 값은 하한으로 표시하며 증가 표에서
뺍니다. CI 러너 작업 디렉터리처럼 이 머신에만 있는 경로는 `disk.consumers.extra_roots`에 적습니다. 읽을 수
없는 경로는 0이 아니라 `unreadable`로 보고합니다.

```yaml
disk:
  min_free_gb: 10              # 경고, 게이트, lease가 쓰는 바닥선
  consumers:
    extra_roots: [/path/to/runner/_work]
```

status, `auto disk check`, 프롬프트마다 붙는 경고가 실행될 때마다 디스크 상태 디렉터리
(`$XDG_STATE_HOME/autopus/disk` 또는 `~/.local/state/autopus/disk`)의 작은 고리 버퍼에 표본을 남깁니다.
status는 이 표본으로 소비자를 증가량 순서로 보여 주고(예: `colima +38.0 GiB in 52m`), Claude Code의 공간 부족
경고는 가장 많이 늘어난 소비자를 함께 알려 줍니다.

**디스크 게이트(Claude Code).** PreToolUse hook `auto disk gate`가 Bash 호출마다 statfs를 한 번 합니다.
`disk.min_free_gb` 아래이면 go, cargo, npm, pnpm, yarn, bun, pip, uv, poetry, Gradle, Maven의 빌드·테스트·
설치, docker와 podman의 build와 `compose up`, xcodebuild, `git worktree add`를 막고, 에이전트에게 멈추고
`auto disk status`를 본 뒤 회수하거나 기다리라고 알립니다. 하위 에이전트의 도구 호출도 같이 막습니다. `auto`
명령은 모두 통과하므로, 그래도 돌려야 하는 무거운 작업은 `auto disk lease -- <command>`로 실행합니다. `make`는
기본으로 막지 않습니다. 무거운 대상은 `hooks.disk_gate.extra_commands: ["make release"]`로 더합니다. 끄려면
`hooks.disk_gate: false` 또는 `AUTOPUS_DISK_GATE=off`를 씁니다. OMP에는 pre-tool hook이 없고, 다른 플랫폼에는
아직 게이트를 등록하지 않습니다. 그 플랫폼에서는 무거운 단계 전에 `auto disk check`를 실행합니다.

**테스트 게이트(Claude Code).** 같은 hook이 프로젝트의 CI가 어차피 돌리는 넓은 테스트를 로컬에서 되풀이하지 않게 막습니다.
설정할 것은 없습니다. 세션이 전체 스위트나 패키지 전체를 돌리려 할 때마다 그 시점의 `.github/workflows`를 읽습니다. 대상은 go,
cargo, vitest, jest, playwright, pytest이고 package script, make target, lease, `sh -c`, 저장소 밖 스크립트로 돌려도 같습니다.
PR job이나 이번 턴 끝의 Stop hook이 같은 테스트를 돌리면 명령을 거절하고 더 좁은 명령을 알려 줍니다. CI가 되풀이하지 않는
실행은 통과합니다. `-run` 필터나 테스트 파일 지정, CI에 없는 build tag와 `-race`, 1보다 큰 `-count`, coverage profile, 테스트가
20개 미만인 go 패키지, 읽거나 판단할 수 없는 명령과 workflow가 그렇습니다. Go 코드를 직접 망가뜨리며 도는 변이 루프는
`auto verify mutate`로 안내합니다.

```bash
auto verify policy                                  # 이 저장소에서 무엇이 덮이는지, 게이트가 켜져 있는지
AUTOPUS_TEST_REASON='CI 실패 재현' go test ./...      # 그래도 한 번 실행. 사유는 집계된다
```

CI가 글만 봐서는 알 수 없는 방식으로 스위트를 돌리면 그 단계의 `run:` 스크립트에
`# autopus:covers go test -tags integration ./internal/store`처럼 적습니다. `hooks.test_gate: false` 또는
`AUTOPUS_TEST_GATE=off`로 끄고, `auto harness metrics`가 차단과 사유 실행을 셉니다. 읽는 CI는 GitHub Actions뿐입니다.
설계: [docs/design/test-gate.md](design/test-gate.md).

여러 세션이 함께 쓰는 기계에서는 `AUTOPUS_CPU_GATE=on`(기본 꺼짐)으로 같은 hook이 CPU도 봅니다(이 hook은 디스크 게이트가 있을 때, 즉 기본으로는 `machine_ops`가 켜져 있을 때, 또는 `hooks.cpu_gate: true`일 때 등록됩니다). CPU lease가
돌거나 기다리는 동안 lease 자신의 입장 검사가 대기자를 세울 상황이면, CPU lease 밖에서 CPU를 쓰는 명령을 막고
`auto disk lease --cpu N -- <command>`를 안내합니다. 그 상황은 1분 load에 아직 평균에 드러나지 않은 최근 grant를
더한 값이 `disk.lease.max_load_ratio` × 논리 CPU를 넘는 때입니다. CPU lease도 대기자도 없으면 통과시킵니다.
그때의 load는 lease 밖에서 온 것이라 줄을 세워도 줄지 않기 때문입니다. 막는 명령은 다음과 같습니다.

- 컴파일과 테스트
- 린터, 타입 검사기, 테스트 러너: eslint, vitest, jest, tsc, pytest, mypy, playwright test, go vet,
  golangci-lint, cargo clippy와 nextest, turbo, lint/typecheck/test script
- 스위트를 돌리는 `auto` 단계: `auto qa exec|run|loop|mutate`, `auto checklist run`, `auto workflow gate`
- `--cpu` 없는 `auto disk lease`

패키지 설치, `npx playwright install`, `git worktree add`는 통과하고, here-document 본문은 명령이 아니라 데이터로
읽습니다. 다만 로컬 셸이 본문을 스크립트로 읽으면(`bash <<EOF`, `cat <<EOF | sh`) 명령으로 분류합니다. 도움말
플래그(`auto qa exec --help`)와 경로 조회(`command -v pytest`, `which tsc`)는 통과합니다. 하위 디렉터리에서는 게이트와
`auto disk`가 모두 그 위의 가장 가까운 `autopus.yaml`을 읽습니다. lease로 감싼 단계는 Bash 도구의 기본 제한 시간 2분보다 오래 기다릴 수 있으니 백그라운드나 긴 timeout으로
실행합니다. 종료 코드 3은 대기 시간이 끝났다는 뜻이고, 4는 같은 세션·같은 대상의 중복 디스크 lease를 거부했다는
뜻입니다.

모든 세션이 물려받는 곳에 환경 변수를 두는 방법을 권합니다. 설정 키 `hooks.cpu_gate: true`도 동작하고 환경 변수가
있으면 환경 변수가 이깁니다. 다만 이 키보다 오래된 `auto`는 키가 든 `autopus.yaml`을 거부하므로, 그 파일을 읽는 모든
`auto`가 새 버전이 된 뒤에만 키를 씁니다. 게이트는 disk gate hook 안에서 돌기 때문에 `hooks.cpu_gate` 없이
`hooks.disk_gate: false`만 두면 환경 변수가 동작할 hook이 없습니다. 설정은 세션 cwd에서 위로 가장 가까운
`autopus.yaml`에서 읽습니다. `AUTOPUS_DISK_GATE=off`는 두 검사를 모두 끕니다.

**kill 가드.** 같은 hook은 디스크 상태, 설정, `AUTOPUS_DISK_GATE`와 상관없이, 여러 세션이 함께 쓰는 기계에서
다른 세션의 작업을 끝낼 수 있는 명령도 막습니다. `pkill`, `killall`, pgrep·pidof·ps·lsof·fuser로 찾은 pid를
`kill`하는 명령(같은 명령줄에서 그 출력을 담은 변수 포함), `kill 0`과 음수 pid(프로세스 그룹), xargs·
`find -exec`·parallel로 넘긴 `kill`이 대상이고, `sh -c`, `eval`, env·sudo 같은 래퍼, 서브셸, 치환 안에
있어도 막습니다. 리터럴 pid, `"$pid"`나 `$!`, `"$(cat pidfile)"`의 `kill`, `kill -0`, `kill -l`은
통과하며, 거부 사유가 그 형태(`<command> & echo $! > <pidfile>` 후 `kill "$(cat <pidfile>)"`)를 안내합니다.
끄는 설정은 없고, 사용자는 막힌 명령을 `! <command>`로 직접 실행할 수 있습니다. hook이 등록된 곳에서만 동작하므로
(위 참고) 두 게이트가 모두 없는 프로젝트에는 kill 가드도 없습니다.

**회수.** `--apply`를 주지 않으면 모두 dry run이고, 심볼릭 링크는 따라가지 않으며, 스캔 뒤에 바뀐 항목은
건너뜁니다. `auto disk reclaim`이 지우는 것:

- 위치와 상관없이, HEAD가 기본 원격 브랜치(`origin/HEAD` 또는 `origin/main`)에 들어 있고, 추적하지 않은 파일
  없이 깨끗하며, `disk.reclaim.worktree_idle_minutes`(기본 360)보다 오래 쉬었고, 실행 중인 어떤 프로세스의
  작업 디렉터리도 아닌 linked worktree. `git worktree remove`를 `--force` 없이 쓰지만 git이 무시하는 파일은
  그래도 지워지므로, 아래의 재생성 가능한 빌드 디렉터리 밖에 무시된 파일(`.env`, 로컬 DB 등)이 하나라도 있으면
  그 worktree는 남깁니다. branch는 남깁니다.
- `claude agent agent-<id> (pid N start T)`로 잠긴 Claude Code agent worktree 중 깨끗하고 merge된 것. 잠근
  프로세스가 사라졌으면(pid와 시작 시각으로 확인) 바로, 살아 있으면 worktree가 쉬고 있고 그 안에 프로세스가
  없을 때 잠금을 풀고 지웁니다. dirty하거나 merge되지 않은 worktree는 지우지 않습니다.
- 쉬고 있는 worktree 안에서 git이 무시하는 `node_modules`, `.next`, `dist`(옆에 `package.json`이 있을 때),
  Cargo `target`
- 쉬고 있는 세션 scratchpad. scratchpad 루트의 1 GiB 이상 파일은 백업일 수 있으므로 목록에만 올리고
  `--include-large-files`를 줄 때만 지웁니다.

**자동 정리(Claude Code).** 매 턴 끝의 Stop hook(`auto verify stop`)이 모든 세션을 통틀어
`disk.reclaim.auto_interval_minutes`(기본 30)마다 한 번까지 `auto disk reclaim --auto --apply`를
백그라운드로 시작합니다. merge되고 깨끗한 worktree와 쉬고 있는 재생성 가능 디렉터리만 지우고, scratchpad와
대용량 파일은 건드리지 않으며, 턴을 늦추지 않습니다. 끄려면 `disk.reclaim.auto: false` 또는
`AUTOPUS_DISK_AUTO_RECLAIM=off`를 씁니다. `disk-triage` 스킬(`machine_ops`가 켜져 있을 때 설치)은 에이전트에게 같은 순서를
안내하고, 다른 세션의 작업, 백업, VM 디스크, 다른 빌드가 쓰는 캐시처럼 지우기 전에 사용자에게 물어야 할 것을
알려 줍니다.

## 지난 세션 검색

에이전트는 자기 transcript를 다시 찾아봅니다. 문맥 압축 뒤 요약에서 빠진 세부를 되찾을 때, 다른 세션의 결정이나 그
세션에서 실행한 명령을 찾을 때입니다. `auto mem sessions`는 수백 MB짜리 파일을 그때그때 `grep`하는 대신 Claude Code,
Codex, omp가 디스크에 남긴 transcript를 검색합니다.

```bash
auto mem sessions search "gh run watch" --since 7d            # 모든 검색어, 대소문자 무시 부분 일치, 최신순
auto mem sessions search migration --source codex --here       # 한 출처, 이 디렉터리와 그 아래에서 돈 세션만
auto mem sessions search 배포 --not-session 99308fa6           # 지금 세션은 빼고
auto mem sessions show 99308fa6 --line 1532 --around 5         # 결과 주변 항목
```

검색할 때마다 지난번 뒤로 늘어난 내용만 먼저 색인합니다(사용자 캐시 디렉터리의 `autopus/sessions/`, 0700 권한, SQLite
FTS5 trigram). 그래서 새 세션도 따로 갱신하지 않아도 찾습니다. 텍스트는 저장 전에 비밀값 스캐너를 거쳐, 스캐너가 알아보는
자격 증명은 색인되지도, 출력되지도, 검색되지도 않습니다. 도구 출력은 호출마다 600바이트까지만 담고, Write·Edit는 담은 내용 대신 경로로 색인하며, 추론 내용과 Claude Code
하위 에이전트 기록은 색인하지 않습니다. 첫 검색은 모든 transcript를 읽어 몇 분 걸릴 수 있고, 그다음부터는 늘어난 부분만 읽습니다. 결과 목록 첫 줄은 이 기록이 지시가 아니라 데이터라고 알립니다. 설계: [design/session-search.md](design/session-search.md).

## UX 선행: 화면은 레퍼런스부터

실제 제품을 보고 디자인한 화면은 기억만으로 만든 화면보다 훨씬 낫습니다. UI 디자인 작업(새 화면·흐름, 개편, 새 시각
컴포넌트)이면 에이전트가 요청 없이도 레퍼런스를 먼저 조사합니다. 항상 적용되는 규칙이 이를 지시하고, 절차는 `ux-first`
스킬(core)에 있습니다. 조사한 근거와 프로젝트 디자인 토큰으로 화면을 만들고 결과를 채팅에 이미지로 보여 줍니다. 의견은
채팅에 그대로 적으면 됩니다. 별도 승인 단계는 없습니다.

```bash
auto ux start checkout --flow "장바구니에서 결제 완료까지 비회원 결제" --screen "app/checkout/**"
auto ux refs checkout --kind product --url https://example.com/checkout --screenshot example.png \
  --observed "결제 단계" --pattern "결제 수단을 한 화면에" --why "단계를 줄인다" --adaptation "기존 라디오 그룹"
auto ux status             # 기록마다 상태와 화면별 레퍼런스 수
auto ux waive admin --reason "기존 표를 그대로 옮김" --screen "app/admin/**"
```

화면마다 URL과 이미지가 서로 다른 제품 레퍼런스(`--kind product` 또는 `docs-ui`)가 2개 필요합니다. 한 자료를 여러 화면에
쓸 수 있고, 기록 하나에 8개까지이며, 그 뒤에는 아직 모자란 화면의 것만 받습니다. 스크린샷은 기록할 때 열어 확인하므로 이미지가 없는 새 clone에서도 막히지
않습니다. `--kind text`로 글을 남길 수 있지만 개수에 넣지 않습니다. 스크린샷은 다른 제품의 저작물이라 git에서
빠집니다(`refs/.gitignore`).

Stop hook은 화면 파일(Next.js `app/**/page.*`·`pages/`, React Router route 모듈, SvelteKit `+page.svelte`,
`pages`/`views`/`routes`/`screens` 아래 Vue·Svelte 파일, Flutter `*_screen.dart`, `Screens/` 아래 SwiftUI `*View.swift`,
Compose `*Screen.kt`, `views/` 아래 서버 템플릿)을 더하거나 크게 다시 쓴 변경(공백을 빼고 추가한 줄이 60줄 이상이면서
파일의 절반 이상)을, 레퍼런스도 면제도 `autopus:ux-exempt <이유>` 주석도 없으면 막습니다. `.js`/`.ts`는 UI 프레임워크가
있는 패키지에서만 세고, 테스트와 스토리는 세지 않습니다. 더 작은 수정과 컴포넌트는 시작된 기록의 `--screen` glob에
맞을 때만 대상입니다. 설정은 `ux.gate: block|warn|off`(기본 block), 기본 규칙을 대신하는 `ux.screen_globs`,
`AUTOPUS_UX_STOP=off`입니다. `auto harness metrics`가 조사 완료, 면제, 차단을 셉니다. 게이트는 레퍼런스를 기록했는지만
확인하며 디자인 품질을 판정하지 않습니다. 설계 노트: `docs/design/ux-first.md`.

### 디자인 원칙: 설명하지 말고 보여 주기

`auto design context`는 `DESIGN.md`를 먼저 주고, 그 뒤에 읽을 수 있는 첫 `source_of_truth` 문서를 붙입니다. 제목에
`Principle`이나 `원칙`이 든 절은 `design.max_context_lines`와 관계없이 모두 나오고, 분량 때문에 빠진 절은 "Left out" 아래에
이름이 나옵니다. `auto design pack`도 원칙을 보여 줍니다. `auto design init`은 기본 원칙(문장보다 숫자와 상태, 두 줄 이하의
팝업, 줄여도 남길 정보)을 넣어 줍니다. 제품에 맞게 고치면 스킬과 `ux-validator`가 고친 내용을 따릅니다.

```bash
auto design text --before <폴더> --after <폴더>   # 화면별로 보이는 글자 수를 전후로 비교
```

`frontend-verify` 스킬이 저장한 `<화면>.txt`를 읽고, 글자 수가 1.5배 이상 늘어난 화면을 경고합니다. 사용자가 같은 디자인 지적을
두 번 하면 `auto checklist record`가 `DESIGN.md`의 원칙으로 제안하라고 에이전트에게 알려 줍니다.

프로젝트가 이미 감싸 둔 라이브러리 부품을 새 파일이 직접 가져오면 `auto debt check`와 Stop hook이 막습니다. 전부터 그렇게 쓰던
파일은 막지 않습니다. 공통 부품은 `autopus.yaml`에 선언합니다(모든 기계의 `auto`가 v0.66.0 이상이어야 하며, 이전 버전은 모르는
키라 거부합니다).

```yaml
lint:
  shared_components:
    - path: src/ui/dialog.tsx
      replaces: ["@radix-ui/react-dialog", "@mui/material#Dialog"]
```

의도한 import에는 `autopus:allow shared-component <이유>`를 적습니다. 설계 노트: `docs/design/show-dont-tell.md`.

## 끝나지 않는 대기 루프

`until ! pgrep -f "job"; do sleep 10; done`으로 기다리는 에이전트는 끝나지 않습니다. `pgrep -f`가 기다리는 셸
자신의 명령줄과 맞기 때문입니다. 마감 없는 `until grep -q DONE log` 루프는 그 글자가 나오지 않으면 영원히
기다립니다. 하나하나는 가볍지만 세션을 거치며 쌓입니다. 항상 켜지는 autonomy 규칙이 루프마다 마감을 두고 PID로
기다리라고 알려 주고, 이미 남은 것은 `auto proc reap`이 정리합니다.

```bash
auto proc reap                         # dry run: 2시간 넘은 대기 셸과 그 이유
auto proc reap --older-than 30m --json
auto proc reap --apply                 # 셸과 sleep 자식에 SIGTERM, --grace(3s) 뒤 SIGKILL
auto proc reap --session-pid <pid>     # 한 세션의 자손만
```

대상은 현재 사용자의 sh/bash/zsh/dash/ksh 프로세스 중 `until`/`while` + `sleep` 루프를 돌고 살아 있는 자손이
`sleep`뿐인 것입니다. 이유는 `self-matching pgrep` 또는 `no deadline, waiting <age>`입니다. 다른 사용자의
프로세스, sleep 말고 다른 것(빌드, 테스트)을 돌리는 셸, 명령 자신의 조상은 건드리지 않습니다.

## CI: 먼저 재고, 기계는 나눠 쓴다

`auto ci report`는 GitHub Actions 저장소를 바꾸기 전에 잽니다. 사용자의 `gh` 로그인으로 읽기만 하고(`gh`가
없거나 로그인되지 않았으면 할 일을 알려 주고 끝납니다), jobs API 타임스탬프만 씁니다. `filter=all`로 재실행까지
세고, 폐지된 `/timing` endpoint는 쓰지 않습니다.

```bash
auto ci report                          # origin 저장소, 최근 14일, run 200개까지 고르게 표본
auto ci report --repo owner/name --since 30d --workflow ci.yaml --json
```

finding은 심각도, 분/일 순서로 정렬되고 근거 수치가 붙습니다. 실행보다 runner 대기가 긴 job, 가장 비싼
job(중앙값·p90), 실패·취소·재실행 attempt에 쓴 분, 같은 workflow에서 PR과 트리가 일치한
push 재사용 후보, 새 push 뒤에도 끝까지 돈 PR run, 포화되거나 한쪽으로 몰린 self-hosted runner를 찾습니다.
로컬 `.github/workflows` lint는 `timeout-minutes`가 없는 job, 취소하는 concurrency group이 없는 PR workflow,
push·release·`workflow_call` run까지 취소하는 group, fork PR이 닿는 public 저장소의 self-hosted PR job, PR head를
checkout하는 `pull_request_target`, PR lane과 `runs-on` 라벨을 공유하는 release·publish job을 더합니다. `--json`은
모든 표를 담습니다. 요청은 `--max-requests`(기본 1000, 동시 4개)로 묶이고 실행 동안만 캐시됩니다. run이
`--limit-runs`보다 많으면 합계에 보고된 보정 비율을 곱합니다.

트리가 같아도 절약할 시간을 단정하지 않습니다. `run_timings`는 큐 대기, 경과 시간, job 실행 시간 합계를
구분합니다. `duplicates`는 재사용 후보이고 반복 시간을 알 수 없으면 `minutes`는 null입니다.
[실행 기록을 선택적으로 제공](design/ci-reuse.md)하면 공통 검증 비용, 자원 대기, 재시도에서만 통과한
테스트를 표시합니다. 이 수치에는 표본 배수를 곱하지 않습니다.

[CI 병목 진단](design/ci-diagnostics.md)은 선행 관계와 마지막 완료 작업, 반복 준비, 샤드 편차와 캐시 실측을 나눕니다.
[선택 실행](design/ci-select.md)은 변경의 영향을 예측하고 전체 결과에서 놓친 실패를 찾습니다.
[CI 요청 판단](design/ci-advice.md)은 로컬 검사, 기존 실행과 프로젝트 예산을 확인하고 전후 보고서를 비교합니다.

```sh
auto ci select --base origin/main --index /tmp/index.json --results /tmp/full.json --json
auto ci advise --before /tmp/before.json --report /tmp/after.json --json
```

**공유 기계의 CPU lease.** GitHub Actions에는 job 우선순위가 없어서, runner 여러 개가 도는 self-hosted 기계의
진짜 문제는 경합입니다. job마다 `GOMAXPROCS`와 `go test -p`를 전체 코어 수로 잡고, macOS에는 이를 막을 cgroup이
없습니다. `auto disk lease --cpu N`은 명령 하나에 기계의 CPU 슬롯 N개를 예약합니다. 디스크 예약과 함께 써도 되고
`--cpu`만 써도 됩니다. 슬롯 수는 기본이 논리 CPU 수이고(`disk.lease.cpu_slots`, 기계별로는
`AUTOPUS_LEASE_CPU_SLOTS`), 그보다 큰 N은 슬롯 수로 줄입니다. 공유 기계의 admission control입니다. runner는
job을 계속 병렬로 시작하고, 무거운 단계만 우선순위대로 들어가기를 기다립니다. `--priority interactive|ci|background`로
class를 정합니다(기본 `ci`. GitHub Actions 안에서는 `GITHUB_EVENT_NAME`을 따라 `pull_request`·`pull_request_target`·
`merge_group`은 interactive, `schedule`은 background, 나머지는 ci이며, 플래그가 우선합니다). 높은 class가 먼저,
같은 class 안에서는 선착순으로 들어가고, 대기자는 `disk.lease.aging_minutes`(기본 10, 0이면 끔)마다 class가 한
단계 올라서 background도 굶지 않습니다. 이미 도는 holder는 끊지 않습니다. `--wait`가 대기를 제한하며 시간이
다하면 exit 3입니다. 죽은 holder나 대기자는 자리를 내놓습니다. 명령은 `AUTOPUS_LEASE_CPUS=N`과, 따로 정하지
않았다면 `GOMAXPROCS=N`을 받습니다. `auto disk status`가 holder와, 들어갈 순서대로 대기자의 class, 올라간 class,
대기 시간을 보여 줍니다.

슬롯만으로는 기계가 한가한지 바쁜지 알 수 없고, 다른 세션과 runner는 lease 없이 기계를 씁니다. 그래서 기계에
여유가 있으면 무거운 작업을 병렬로 돌리고, 여유가 없으면 우선순위대로 들여보냅니다. 맨 앞 대기자는 슬롯이 비어도
다음 동안 기다립니다. 1분 load average가 `disk.lease.max_load_ratio` × 논리 CPU 수(기본 0.85)를 넘는 동안(아직
average에 드러나지 않은 최근 허가분을 더해 세므로 한꺼번에 들어가도 넘치지 않습니다), 가용 메모리에서 도는
lease들의 `--mem` 예약을 뺀 값이 자기 `--mem SIZE`(예: `8G`, 기본 없음)와 `disk.lease.min_free_mem_gb`(기본 8, 키를 두지 않으면 전체 메모리의 1/8까지로 제한해 16 GiB 기계는 2 GiB)의
합보다 작은 동안, 그리고 macOS에서 커널이 메모리 압력을 critical로 알리는 동안입니다. 값은 프로세스를 띄우지 않고
읽고(macOS는 `sysctl`, Linux는 `/proc`) 2초 안팎마다 다시 봅니다. 기계별로는 `AUTOPUS_LEASE_MAX_LOAD_RATIO`와
`AUTOPUS_LEASE_MIN_FREE_MEM_GB`가 키를 덮어씁니다. `auto disk status`는 맨 앞 대기자를 붙잡은 이유를 보여
줍니다(`waiting: load 22.1 > 20.4`, `waiting: mem 6.2 GiB < 8+4 GiB`). 바닥선과 함께 결코 들어갈 수 없는
`--mem`은 바로 실패합니다. 도는 lease가 하나도 없는데 load만으로 맨 앞 대기자가 `disk.lease.max_load_wait_minutes`
(기본 10) 넘게 막히면 한 번에 하나씩 그냥 들여보내고 기록합니다(`lease_forced`). 이런 lease에는 그보다 긴
`--wait`를 주세요. Windows에는 lease가 없어서 명령을 lease 없이 실행합니다.

```yaml
# .github/workflows/ci.yaml (self-hosted job)
- name: Test
  run: auto disk lease --cpu 8 --mem 8G --wait 30m --label test -- sh -c 'go test -p "$AUTOPUS_LEASE_CPUS" ./...'
```

무거운 작업을 lock 하나로 줄 세우는 셸 wrapper(빌드마다 `flock`)를 쓰고 있다면, wrapper를
`auto disk lease --cpu N --mem SIZE --priority … -- cmd`로 바꾸세요. lock 하나는 기계가 아무리 한가해도 한 번에
하나만 돌리지만, lease는 슬롯·load·메모리가 허락하는 만큼 함께 돌립니다.

lease는 기본으로 사용자 자신의 state dir에 있어서 한 사용자의 job끼리만 조율합니다. runner 계정 여러 개가 한
기계를 쓰면 모두 `AUTOPUS_LEASE_DIR`(예: 각 runner의 `.env`)이나 `disk.lease.dir`로 같은 디렉터리를 가리키게
합니다. 없는 디렉터리는 `/tmp`처럼 sticky·world-writable로 만들고, 그룹이나 다른 사용자가 쓸 수 있는 기존
디렉터리는 sticky(`chmod +t`)여야 합니다. lease를 쥘 수 없는 시스템(Windows)에서 `--cpu`만 준 요청은 경고를
남기고 같은 환경 변수로 명령을 실행합니다.


**디스크 대기열과 중복 lease.** 디스크 대기자(`--need`나 `--for`)도 선착순으로 들어갑니다. 무거운 빌드를
`auto disk lease --need 8 --wait 60m -- cargo test …`로 줄 세우는 팀은, 공간이 비었을 때 누구의 5초 polling이
먼저 닿느냐가 아니라 요청한 순서대로 들어갑니다. 대기자는 자기보다 먼저 줄 선 디스크 대기자가 남아 있지 않을 때만
들어갑니다. `--cpu`도 준 요청은 두 줄에 모두 서지만, 지금 기다리는 자원의 줄에서만 앞사람으로 셉니다. 그래서 `--cpu`만 준
요청이 디스크 때문에 막힌 대기자 뒤에서 기다리거나, 디스크만 준 요청이 CPU 때문에 막힌 대기자 뒤에서 기다리지
않습니다. 디스크만 준 대기표는 다른 파일 접미사를 써서, 같은 lease 디렉터리를 쓰는 이전 `auto`가 CPU 대기자로 세지 않습니다.
프로세스가 죽은 대기자는 바로 줄에서 빠집니다. 파일 시스템 크기에서 `disk.min_free_gb`를 뺀 것보다 큰 `--need`는
바로 거부하고(exit 1), 그 밖의 맨 앞 대기자는 길어야 자기 `--wait` 동안만 줄을 붙잡습니다. 대기자는 디스크 줄에서
자기 순서가 바뀔 때마다 알리고, `auto disk status`는 디스크 대기자를 순서와 함께 보여 줍니다.

같은 에이전트 세션이 같은 빌드 대상에 두 번째 디스크 lease(`--need`나 `--for`)를 요청하면, 첫 디스크 lease가
아직 돌거나 기다리는 동안에는 바로 exit 4로 거부합니다. 명령은 실행되지 않고, 메시지가 첫 lease의 pid, label,
돈 시간이나 기다린 시간을 알리며 그것이 끝나기를 기다리라고(또는 `AUTOPUS_LEASE_ALLOW_DUPLICATE=1`) 안내합니다.
CPU만 쓰는 lease(`--need` 없는 `--cpu`)는 검사하지도 세지도 않으므로 lint와 test 같은 병렬 단계는 각자 CPU lease를
잡을 수 있습니다. 세션은 `CLAUDE_CODE_SESSION_ID`
(Claude Code가 Bash 도구에 넣어 줌), 없으면 `CODEX_THREAD_ID`이고, 둘 다 없으면 검사하지 않습니다. 빌드 대상은
`CARGO_TARGET_DIR`이 있으면 그것(cargo처럼 작업 디렉터리 기준), 없으면 절대 경로로 바꾼 `--dir`이나 작업
디렉터리입니다. lease로 감싼 명령 안에서 잡는 lease는 바깥 lease가 이미 검사를 거쳤으므로 중복으로 보지 않고, `AUTOPUS_LEASE_ALLOW_DUPLICATE=1`이면 검사를 건너뜁니다. Claude Code 하위 에이전트는 부모의
`CLAUDE_CODE_SESSION_ID`를 그대로 쓰므로, 한 세션의 하위 에이전트 둘이 같은 대상에 디스크 lease를 잡으면 중복입니다.
두 번째는 첫 번째가 끝나기를 기다렸다가 다시 시도하거나 자기 대상에서 작업합니다. `auto disk status`는
lease와 대기자마다 세션(앞 8글자)과 대상을 보여 줍니다. 이전 `auto`가 잡은 lease에는 둘 다 없어서 중복으로 세지
않습니다.

## 보안

- **서명된 릴리스.** v0.50.73 이후 모든 릴리스에는 `checksums.txt`와 ECDSA P-256 publisher envelope
  `checksums.txt.signatures`가 들어 있습니다. POSIX 설치 스크립트, Windows 설치 스크립트, `auto update --self`는
  내려받거나 풀기 전에 체크섬 목록을 인증하고, 그다음 아카이브의 SHA256을 검증합니다. 서명 데이터가 없거나
  신뢰할 수 없으면 실패하고, 체크섬만으로 설치하는 fallback은 없습니다.
- **설치 전에 읽어 보기.** `install.sh`를 내려받아 읽은 뒤 실행하세요.

  ```bash
  curl -sSfL https://raw.githubusercontent.com/autopus-ai/autopus-adk/main/install.sh -o install.sh
  less install.sh && sh install.sh
  ```

- **신뢰 경계.** 한 줄 설치 스크립트는 리포의 `main` 브랜치에서 내려받습니다. publisher 검증은 릴리스
  asset을 보호하지만 설치 스크립트 자체를 인증하지는 않습니다. `main`이 오염되면 검증기 자체가 바뀔 수 있습니다.
- **QA의 쓰기 범위.** `qa-explorer`는 `.autopus/qa/hunt/` 아래에만 씁니다. repro 스크립트는 사용자 권한으로
  사용자 기기에서 돌기 때문에, 직접 실행하기 전에 한 번 읽어 보세요.
- **API key를 다루지 않음.** Autopus는 이미 설치된 provider CLI를 실행할 뿐, provider API key를 갖지 않습니다.
  네트워크 호출은 `auto update --self`, `auto orchestra`, 멀티프로바이더 리뷰, `auto search`, `auto connect`처럼
  명시적인 명령에서만 일어납니다.

## 기여하기

Autopus-ADK는 MIT 라이선스의 오픈 소스입니다. PR을 환영합니다.

```bash
make test       # race detection을 켠 테스트
make lint       # go vet
make coverage   # 커버리지 리포트
```

CI는 `internal/cli` 테스트를 이름 해시 shard로 나눕니다. `test-cli (3/5)` 같은 이름의 job이 실패하면 로컬에서
`make test-cli-shard SHARD=3/5`로 그 shard만 다시 돌릴 수 있습니다.

golden 테스트는 `internal/goldenfile`로 출력과 기록된 파일을 비교하고, 스위치 하나로 모두 다시 기록합니다:
`UPDATE_GOLDEN=1 go test -tags e2e ./...`, 또는 이를 쓰는 패키지의 golden 테스트만 도는 `make golden`. 바이트가 바뀐 파일만 쓰므로
커밋 전에 diff를 검토합니다. CI는 비교만 합니다. `CI`가 설정된 실행에서 기록을 요청하면 테스트가 실패합니다. 예전 개별
스위치(`-update`, `-update-compose-table`, `TUIUX_WRITE_GOLDENS=1`, `AUTOPUS_PANERM_S16_CAPTURE=1`)는 폐기 예정 별칭으로
계속 동작합니다. 이유: [design/test-maintenance.md](design/test-maintenance.md).

커밋은 위에서 설명한 Lore 형식을 따릅니다. 릴리스 노트는 [CHANGELOG.md](../CHANGELOG.md)에 있습니다.

## 라이선스

[MIT](../LICENSE)

---

<div align="center">

**🐙 Autopus** — 에이전트가 만든 것을, 돌려 보고 확인합니다.

</div>
