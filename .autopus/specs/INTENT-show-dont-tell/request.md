# DESIGN.md의 디자인 원칙이 에이전트에게 전달되지 않음, 그리고 "설명하지 말고 보여 주기"를 기본 원칙으로 제안

## 요약

웹 콘솔을 만들면서 사용자가 같은 말을 여러 번 했습니다. **"화면과 팝업에 글이 너무 많다."** 고쳐도 다음 작업에서 다시 늘어났습니다. 원인을 보니 두 가지였습니다.

1. **`DESIGN.md`에 쓴 원칙이 에이전트에게 전달되지 않습니다.** `auto design context`가 `DESIGN.md` 본문 대신 다른 문서를 출력합니다. (재현)
2. **하네스에 "글을 줄여라"라는 기본 원칙과 검사가 없습니다.** 에이전트는 놔두면 설명을 계속 덧붙입니다. (제안)

`auto` 0.65.0 기준입니다.

## 1. `source_of_truth`에 파일이 있으면 `DESIGN.md` 본문이 빠짐 (재현)

```bash
mkdir demo && cd demo && git init -q . && mkdir docs
printf '# Old research\nOLD-RESEARCH-LINE\n' > docs/research.md
printf -- '---\nsource_of_truth:\n  - docs/research.md\n---\n\n# Design\n\n## First Principle\n\nPRINCIPLE-LINE\n' > DESIGN.md
auto design context
```

| `source_of_truth` | `DESIGN.md`의 원칙이 나오는가 | 나온 것 |
|---|---|---|
| `docs/research.md` | **아니요** | 옛 조사 문서만 |
| `[]` | 예 | `DESIGN.md` 본문 |
| `DESIGN.md`가 첫 번째 | 예 | `DESIGN.md` 본문 |

실제 프로젝트에서는 몇 달 전 조사 문서가 1만 자 넘게 나왔고, 최신 디자인 원칙은 한 줄도 나오지 않았습니다. 오류나 경고도 없습니다.

함께 본 것 두 가지입니다.
- `auto design pack --format markdown`은 참조 목록과 빠진 설정만 보여 줍니다. 원칙의 본문도, 원칙이 있는지도 나오지 않습니다.
- 약 44KB인 `DESIGN.md`는 뒷부분이 잘려 나옵니다. 잘렸다는 안내는 없습니다.

**제안**
- `source_of_truth`가 있어도 **`DESIGN.md` 본문을 항상 먼저** 넣고, 참조 문서는 그 뒤에 붙입니다.
- `First Principle`, `원칙` 같은 절은 분량 제한이 있어도 빼지 않습니다.
- 본문이 잘리거나 빠지면 어느 절이 빠졌는지 출력합니다.
- `auto design pack`에도 원칙 절을 그대로 넣습니다.

## 2. 기본 디자인 원칙 제안: "설명하지 말고 보여 주기"

`auto design init`이 만드는 `DESIGN.md`와 `ux-first`, `frontend-verify`, `ux-validator`에 기본값으로 넣으면 좋겠습니다. 프로젝트가 바꿀 수 있는 기본값이면 됩니다.

**화면**
1. 숫자, 막대, 상태 표시, 스위치를 먼저 씁니다. 이것으로 말할 수 없을 때만 문장을 씁니다.
2. 제목을 되풀이하는 설명을 두지 않습니다. 입력칸마다 설명을 달지 않습니다.
3. 한 항목은 한 줄로 보여 줍니다. 아이콘, 이름, 상태만 두고 자세한 내용은 열었을 때 보여 줍니다.
4. 규칙, 법 조항, 기술 설명은 없애지 않고 `?`나 "자세히" 뒤로 옮깁니다.
5. 빈 화면은 한 줄과 버튼 하나, 실패는 이유 한 줄과 할 일 하나로 끝냅니다.

**팝업**
1. 제목이 곧 할 일입니다. "삭제할까요?"보다 "도메인 삭제"로 씁니다.
2. 본문은 두 줄까지만 쓰고, **지금 이 경우**의 결과만 적습니다. 다른 경우의 규칙을 나열하지 않습니다.
3. 인원, 금액, 전후 변화는 문장 대신 숫자로 보여 주고 세 개까지만 둡니다.
4. 버튼은 하는 일을 그대로 적습니다. "확인"이나 "완료"를 쓰지 않습니다.
5. 빨간색은 잃거나 되돌릴 수 없을 때만 씁니다.
6. 팝업 위에 팝업을 띄우지 않습니다.
7. 되돌릴 수 있는 일은 묻지 않고 실행한 뒤 "되돌리기"를 줍니다.

**줄여도 반드시 남길 것:** 낼 금액, 받는 사람 수, 광고 여부, 되돌릴 수 없는 결과, 법으로 받아야 하는 동의. 접근성 이름도 줄이지 않습니다.

이 기준으로 시안을 만들어 보니 팝업 다섯 개의 글자 수가 620자에서 221자로, 설정 화면은 649자에서 76자로 줄었습니다. 시안의 수치이고, 실제 사용자로 시험한 결과는 아닙니다.

## 3. 하네스가 잡아 주면 좋은 것

- **글자 수 전후 비교:** 화면을 바꾸면 `frontend-verify`가 화면별로 보이는 글자 수를 전후로 재고, 크게 늘면 알려 줍니다.
- **채점 기준:** `ux-validator`의 평가 항목에 "글 없이도 판단할 수 있는가"를 넣습니다.
- **공통 부품 우회 검사:** 프로젝트가 공통 팝업 부품을 선언하면, 외부 라이브러리의 팝업을 직접 쓴 새 파일을 `auto debt check`가 잡습니다. 저희는 약 80개 파일이 공통 부품을 우회하고 있어서 디자인을 바꿔도 반영되지 않았습니다. `lint.safe_write_helpers`처럼 `lint.shared_components`로 선언하는 방식이면 될 것 같습니다.
- **되풀이된 지적 승격:** 사용자가 같은 디자인 지적을 두 번 하면 `DESIGN.md`의 원칙으로 올리자고 제안합니다.

## 참고한 자료

- [Vercel Geist: Modal](https://vercel.com/geist/modal), [Destructive Action Modal](https://vercel.com/geist/destructive-action-modal)
- [Carbon: Modal](https://carbondesignsystem.com/components/modal/usage/)
- [Atlassian: Modal dialog](https://atlassian.design/components/modal-dialog/usage)
- [Shopify Polaris: Help content](https://polaris.shopify.com/content/help-content)
- [앱인토스: UX 라이팅](https://developers-apps-in-toss.toss.im/design/ux-writing.html)

관련: #495
