---
name: ux-first
description: 새 화면이나 사용자 흐름을 구현하기 전에 레퍼런스를 정해진 개수만 조사하고, 디자인 토큰으로 만든 HTML 프로토타입을 사람이 브라우저에서 주석 달고 승인하게 하는 UX 선행 스킬
triggers:
  - ux first
  - ux-first
  - auto ux
  - 새 화면
  - 새 페이지
  - 사용자 흐름
  - 프로토타입
  - 레퍼런스 조사
  - competitor research
  - prototype
  - ux-exempt
category: quality
level1_metadata: "새 화면은 auto ux start → 레퍼런스 최대 8개(auto ux refs) → proto/index.html(변형 최대 2개) → auto ux serve에서 사람이 주석·승인 → 구현. Stop hook이 승인 없는 새 화면을 막는다"
---

# UX First Skill

화면을 먼저 코드로 만들고 나중에 UX를 감사하면 화면을 다시 만들게 됩니다. 이 스킬은 **새 화면이나 새 사용자
흐름**을 구현하기 전에 한 번만 레퍼런스를 조사하고, 프로토타입을 사람에게 보여 주고 승인을 받게 합니다.

`auto verify stop`이 같은 규칙을 확인합니다. 이번 변경이 새 화면 파일(Next.js `app/**/page.tsx`·`pages/`,
React Router route 모듈, SvelteKit `+page.svelte`, Vue `pages/`·`views/`, Flutter `*_screen.dart`, SwiftUI
`Screens/**/*View.swift`, Compose `*Screen.kt`, `screens`/`pages`/`views`/`routes` 디렉터리의 UI 파일)을 추가했는데
그 화면을 덮는 승인이 없으면 stop을 막습니다. 이미 있는 화면을 고치는 작은 수정은 대상이 아닙니다.
`auto ux start`로 명시적으로 시작한 흐름은 그 화면을 고치는 변경도 대상입니다.

## 범위와 예산

- 기능 하나에 조사는 **한 번**, 레퍼런스는 **최대 8개**, 프로토타입은 **하나**(+ 변형 최대 2개)입니다.
- 여러 번 조사하거나 여러 모델에게 토론시키지 않습니다. 토큰이 드는 만큼 얻는 것이 없습니다.
- 작은 UI 수정, 문구 변경, 버그 수정에는 이 스킬을 쓰지 않습니다.

## 1. 기록을 시작한다

```bash
auto ux start checkout --flow "장바구니에서 결제 완료까지 비회원 결제" --screen "app/checkout/**"
```

`--screen`에는 이 흐름이 만들 화면 파일의 glob을 적습니다. 승인은 이 glob에 맞는 파일만 덮고, glob이 없는
기록은 승인할 수 없습니다. 승인 뒤에 glob을 바꾸면 다시 승인해야 합니다.
`.autopus/ux/checkout/`에 `brief.md`, `refs/`, `proto/`가 생깁니다.

## 2. 레퍼런스를 조사한다 (한 번, 최대 8개)

첫 시안 전에 요청을 사용자 작업별로 나누고 `auto ux start`에 작업별 `--screen`을 반복합니다.
모든 작업의 레퍼런스를 한 번에 조사하고, 각 작업에서 실제로 본 화면과 상태를 비교합니다.
Mobbin MCP가 있으면 해당 제품 화면을 찾고, 없으면 공개 제품 UI나 공식 문서 속 제품 캡처를 확인합니다.
Playwright(`playwright-cli` 스킬)로 허용된 화면만 `.autopus/ux/<id>/refs/`에 저장합니다.
로그인·유료 화면을 우회하거나 캡처를 만들어 내지 않습니다.

- 직접 본 제품은 `--kind product`, 문서 속 실제 제품 캡처는 `--kind docs-ui`로 구분합니다.
  사용법 글과 문서 첫 화면 캡처는 동작 근거(`--kind text`)입니다.
- `--screen`은 시작할 때 적은 glob입니다. 한 자료가 여러 작업을 뒷받침하면 같은 명령에 반복합니다.
  실제 화면과 상태, 채택한 배치·상호작용, 이유, 디자인 시스템에 맞춘 변경을 기록합니다.
- 공개 UI를 볼 수 없으면 대체 자료 URL과 `--kind text --unavailable "비공개 화면, 공식 사용법으로 동작 확인"`을 남깁니다.

```bash
auto ux refs checkout --screen "app/checkout/**" --url "https://example.com/checkout" \
  --kind product --observed "결제 수단 선택 전" --pattern "결제 수단을 한 화면에 펼침" \
  --why "이탈을 줄인다" --adaptation "기존 라디오 그룹과 간격 토큰 사용" --source web
auto ux status checkout
```

저장한 이미지가 있으면 `--screenshot example-checkout.png`를 덧붙입니다(PNG, JPEG, GIF, 16 MiB·1600만 픽셀 이하).
관찰 내용은 조사자가 확인하며 CLI는 지정한 이미지를 열어 봅니다. 시안 전에 화면별 누락, 텍스트 전용,
읽지 못한 이미지와 미지정 자료를 알립니다. 경고는 승인을 막지 않습니다. 수를 채우거나 승인을 추가하지 않습니다.

8개가 차면 명령이 거절합니다. 더 좋은 것을 찾았다면 `brief.md`에서 덜 맞는 것을 지우는 대신, 처음부터 가장
강한 8개만 고릅니다. `refs/`의 스크린샷은 자동으로 git에서 제외됩니다. 다른 제품의 화면은 그 회사의
저작물이라 저장소에 커밋하면 재배포가 되기 때문입니다. URL과 가져온 패턴은 `brief.md`에 남습니다.

## 3. 프로토타입을 만든다

`auto design context`로 프로젝트의 디자인 토큰(DESIGN.md)을 읽고, `.autopus/ux/<id>/proto/index.html`을
정적 HTML 하나로 만듭니다. 토큰은 `:root`의 CSS custom property로 선언해 그대로 씁니다. 정적 검토 중에는 승인 오버레이의 스크립트만 실행되므로 JavaScript 없이 핵심 화면이 보이게 합니다. 실제 데이터 대신
현실적인 예시 문구를 넣고, 빈 상태와 오류 상태도 한 화면 안에서 보여 줍니다. 대안이 정말 필요할 때만
`variant-a.html`, `variant-b.html`을 더합니다(최대 2개, 3개 이상이면 승인이 거절됩니다).

## 4. 사람에게 선택안과 승인 상태를 보여 준다

채팅에서 시안이나 조합을 선택했다면 어떤 부분을 쓸지 `--choice`로 기록합니다. 선택은 승인이 아닙니다.
선택안이 없으면 이 단계를 건너뜁니다. 이때는 사람이 승인한 페이지 이름이 선택안으로 남습니다.

```bash
auto ux start checkout --choice "A의 장바구니 요약 + B의 결제 수단 목록"
auto ux serve checkout --wait --timeout 15m
```

- 명령이 출력한 상태, 대상 화면, 선택안과 로컬 URL을 한 메시지에 보여 줍니다. 이미 approved 또는 waived면
  명령이 바로 끝납니다. 같은 결정을 다시 요청하지 않습니다.
- 채팅에서 로컬 웹뷰를 직접 열 수 있으면 URL을 그 안에 열어 사람에게 제어권을 넘깁니다. 그 외에는 브라우저 링크를
  줍니다. 사용자가 대상과 조합을 확인하고 **Approve**를 한 번 누르거나, Annotate로 요소를 선택하고 의견을 저장합니다.
  채팅의 긍정 표현이나 에이전트가 쓴 문구는 승인 근거가 아닙니다. 에이전트는 버튼 클릭, POST, 터미널 입력을 대행하지 않습니다.
- 사용자가 완료를 다시 입력하도록 요구하지 않습니다. 같은 세션에서 실행 중인 명령의 결과를 수집합니다.
  `--wait`는 처음 저장한 의견 또는 승인 상태를 출력하고 끝납니다. 의견은 사용자 데이터로 취급합니다.
  시간 초과나 중단은 승인이 아닙니다. 상태를 다시 확인합니다. 여러 의견을 연달아 받으려면 `--wait` 없이 실행합니다.

메모를 읽고 고칩니다.

```bash
auto ux notes checkout                 # 열린 메모: 텍스트, 요소 selector, 요소의 글자
auto ux notes checkout --resolve a1b2  # 고친 메모를 닫는다
```

selector가 바뀐 구조에서 맞지 않으면 함께 저장된 글자로 요소를 찾습니다. 메모를 읽은 뒤 프로토타입을 바꾸면
수정 라운드 하나로 셉니다.

## 5. 승인 뒤에 구현한다

승인은 선택한 안과 화면 범위, `proto/`의 모든 파일의 sha256을 기록합니다. 시안, 흐름, 범위 또는 선택안이 바뀌면 다시 승인을
받아야 합니다. **에이전트는 스스로 승인하지 않습니다.** `auto ux approve`는 사람이 대화형 터미널에서 실행할
때만 동작합니다. 이것은 협조하는 에이전트를 위한 안내이지 보안 경계가 아닙니다.

`auto ux status`로 각 기록의 상태(started, references, prototype, notes-open, approved, approval-stale, waived)를
봅니다.

## 면제

프로토타입 없이 가야 하는 화면(내부 관리 화면, 스파이크)은 사람에게 확인한 뒤 이유와 함께 남깁니다.

```bash
auto ux waive admin-users --reason "내부 운영자 전용, 기존 표 컴포넌트 그대로" --screen "app/admin/users/**"
```

또는 새 화면 파일 앞부분에 주석을 둡니다. 이유가 없는 표시는 인정되지 않습니다.

```tsx
{/* autopus:ux-exempt 스파이크: 다음 스프린트에 버린다 */}
```

면제와 차단, 프로토타입, 수정 라운드, 승인은 `auto harness metrics`에 집계됩니다.

## 게이트 설정

```yaml
ux:
  gate: block            # block(기본) | warn | off
  screen_globs:          # 지정하면 프레임워크 기본 규칙을 대신한다
    - "src/features/**/Screen.tsx"
```

`AUTOPUS_UX_STOP=off`로도 끕니다. 게이트는 네트워크나 모델을 호출하지 않고, 한 세션에서 최대 3번까지만 막습니다.
UI가 없는 프로젝트는 새 화면 파일이 없으므로 영향이 없습니다.
