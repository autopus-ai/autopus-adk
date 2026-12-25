<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: source_of_truth에 다른 문서가 있어도 DESIGN.md 본문이 먼저 나온다
Given `docs/research.md`에 `OLD-RESEARCH-LINE`이 있고, `DESIGN.md`의 `source_of_truth`에는 `docs/research.md`만 있으며 본문의 `## First Principle` 절에 `PRINCIPLE-LINE`이 있다
When 사용자가 그 프로젝트에서 `auto design context`를 실행한다
Then 종료 코드는 0이다
Then 출력에 `PRINCIPLE-LINE`과 `OLD-RESEARCH-LINE`이 모두 있고, `PRINCIPLE-LINE`이 먼저 나온다

### AC-2: source_of_truth가 비어 있으면 DESIGN.md 본문이 그대로 나온다
Given `DESIGN.md`의 `source_of_truth`가 `[]`이고 본문에 `PRINCIPLE-LINE`이 있다
When 사용자가 `auto design context`를 실행한다
Then 종료 코드는 0이고 출력에 `PRINCIPLE-LINE`이 있다

### AC-3: source_of_truth에 DESIGN.md가 있어도 본문이 중복되지 않는다
Given `DESIGN.md`의 `source_of_truth` 첫 번째 항목이 `DESIGN.md`이고 두 번째 항목이 `docs/research.md`이며, 본문에 `PRINCIPLE-LINE`이 한 번 있다
When 사용자가 `auto design context`를 실행한다
Then 출력에 `PRINCIPLE-LINE`이 정확히 한 번 나오고, `docs/research.md`의 내용은 그 뒤에 나온다

### AC-4: 분량 제한이 있어도 원칙 절은 빠지지 않는다
Given 약 44KB인 `DESIGN.md`의 맨 뒤에 `## First Principle` 절과 `## 원칙` 절이 있고, 각 절에 서로 다른 표시 문구가 있다
When 사용자가 `auto design context`를 실행한다
Then 출력에 두 절의 제목과 본문이 잘리지 않고 모두 있다

### AC-5: 본문이 잘리거나 빠지면 해당 절 이름을 알려 준다
Given `DESIGN.md`가 약 44KB여서 원칙이 아닌 일부 절이 출력에 다 들어가지 않는다
When 사용자가 `auto design context`를 실행한다
Then 종료 코드는 0이다
Then 출력에 본문이 잘렸거나 빠졌다는 안내와 해당하는 모든 절의 제목이 있다

### AC-6: 빠진 내용이 없으면 잘림 안내가 나오지 않는다
Given `DESIGN.md`와 참조 문서가 짧아서 전체가 출력된다
When 사용자가 `auto design context`를 실행한다
Then 출력에 절이 잘렸거나 빠졌다는 안내가 없다

### AC-7: design pack에 원칙 절이 그대로 들어간다
Given `DESIGN.md`의 `## First Principle` 절에 `PRINCIPLE-LINE`이 있고 `source_of_truth`에는 `docs/research.md`만 있다
When 사용자가 `auto design pack --format markdown`을 실행한다
Then 종료 코드는 0이다
Then 출력에 `First Principle` 제목과 `PRINCIPLE-LINE`이 원문 그대로 있고, 기존의 참조 목록과 빠진 설정도 계속 나온다

### AC-8: 새 DESIGN.md에 "설명하지 말고 보여 주기" 원칙이 들어간다
Given `DESIGN.md`가 없는 프로젝트가 있다
When 사용자가 `auto design init`을 실행한다
Then 생성된 `DESIGN.md`에 "설명하지 말고 보여 주기" 원칙 절이 있다
Then 그 절에 요청에 적힌 화면 기준 5개와 팝업 기준 7개가 모두 있다
Then 그 절에 줄여도 남길 것으로 낼 금액, 받는 사람 수, 광고 여부, 되돌릴 수 없는 결과, 법으로 받아야 하는 동의, 접근성 이름이 있다

### AC-9: 새로 만든 기본 원칙이 바로 에이전트용 출력에 나온다
Given 사용자가 `auto design init`으로 `DESIGN.md`를 만들고 수정하지 않았다
When 사용자가 `auto design context`와 `auto design pack --format markdown`을 각각 실행한다
Then 두 출력 모두에 "설명하지 말고 보여 주기" 원칙 절의 본문이 있다

### AC-10: 프로젝트가 기본 원칙을 바꿀 수 있다
Given 사용자가 `DESIGN.md`에서 팝업 본문 기준을 "두 줄까지"에서 "세 줄까지"로 고쳤다
When 사용자가 `auto design context`를 실행한 뒤, 본문이 세 줄인 팝업을 `ux-validator`로 평가한다
Then `auto design context` 출력에는 "세 줄까지"가 있고 "두 줄까지"는 없다
Then 평가 결과는 그 팝업의 본문 줄 수를 위반으로 지적하지 않는다

### AC-11: ux-first와 frontend-verify, ux-validator의 안내에 기본 원칙이 있다
Given 이 변경이 포함된 버전의 하네스가 설치된 프로젝트가 있다
When 사용자가 설치된 `ux-first`, `frontend-verify`, `ux-validator`의 안내 내용을 연다
Then 세 곳 모두에 "설명하지 말고 보여 주기" 기본 원칙과 프로젝트의 `DESIGN.md`가 이를 바꿀 수 있다는 내용이 있다

### AC-12: 화면을 바꾸면 글자 수를 전후로 비교해 보여 준다
Given 변경 전 보이는 글자 수가 100자인 화면을 변경해 80자가 되었다
When 사용자가 그 변경에 `frontend-verify`를 실행한다
Then 결과에 그 화면의 이름과 변경 전 100자, 변경 후 80자가 나온다
Then 글자 수가 크게 늘었다는 알림은 없다

### AC-13: 글자 수가 크게 늘면 알리되 검증을 실패시키지 않는다
Given 변경 전 보이는 글자 수가 100자인 화면이 변경 후 300자가 되었고 다른 문제는 없다
When 사용자가 그 변경에 `frontend-verify`를 실행한다
Then 결과에 그 화면의 전후 글자 수와 글자 수가 크게 늘었다는 경고가 나온다
Then 이 경고만으로 검증 결과가 실패가 되지는 않는다

### AC-14: ux-validator가 글 없이도 판단할 수 있는지 평가한다
Given 상태를 긴 문장으로만 설명하는 화면이 있다
When 사용자가 그 화면을 `ux-validator`로 평가한다
Then 결과에 "글 없이도 판단할 수 있는가" 항목과 그 평가가 있다
Then 그 항목은 문장에만 의존하는 부분을 문제로 지적한다

### AC-15: 필수 정보가 빠지면 글을 줄였어도 문제로 지적한다
Given 결제 팝업의 글을 줄이면서 낼 금액이 사라졌다
When 사용자가 그 팝업을 `ux-validator`로 평가한다
Then 결과는 낼 금액이 빠진 것을 문제로 지적한다

### AC-16: 공통 팝업 부품을 우회한 새 파일을 잡는다
Given 프로젝트가 `lint.shared_components`에 공통 팝업 부품을 선언했고, 새 파일이 그 부품 대신 외부 라이브러리의 팝업을 직접 쓴다
When 사용자가 `auto debt check`를 실행한다
Then 출력에 그 새 파일의 경로와 대신 써야 할 공통 부품이 나온다
Then 종료 코드는 0이 아니다

### AC-17: 공통 팝업 부품을 쓴 새 파일은 잡지 않는다
Given 프로젝트가 `lint.shared_components`에 공통 팝업 부품을 선언했고, 새 파일이 그 공통 부품을 쓰며 다른 위반은 없다
When 사용자가 `auto debt check`를 실행한다
Then 출력에 그 파일에 대한 공통 부품 우회 지적이 없고 종료 코드는 0이다

### AC-18: 이미 있던 우회 파일만으로는 실패하지 않는다
Given 공통 팝업 부품을 우회하는 기존 파일이 80개 있고, 새로 우회한 파일과 다른 위반은 없다
When 사용자가 `auto debt check`를 실행한다
Then 기존 파일의 우회 때문에 검사가 실패하지 않고 종료 코드는 0이다

### AC-19: 공통 부품을 선언하지 않은 프로젝트에는 우회 검사가 적용되지 않는다
Given 프로젝트에 `lint.shared_components` 선언이 없고, 새 파일이 외부 라이브러리의 팝업을 직접 쓰며 다른 위반은 없다
When 사용자가 `auto debt check`를 실행한다
Then 출력에 공통 부품 우회 지적이 없고 종료 코드는 0이다

### AC-20: 같은 디자인 지적이 두 번 나오면 원칙으로 올리자고 제안한다
Given 사용자가 "팝업에 글이 너무 많다"고 한 번 지적했고, 그 내용은 `DESIGN.md`의 원칙에 없다
When 사용자가 이후 작업에서 같은 취지의 지적을 두 번째로 한다
Then 에이전트의 응답에 그 지적을 `DESIGN.md`의 원칙으로 추가하자는 제안과 추가할 문구가 나온다
Then 사용자가 동의하기 전에는 `DESIGN.md`의 내용이 바뀌지 않는다

### AC-21: 디자인 지적이 한 번뿐이면 승격을 제안하지 않는다
Given 사용자가 이전에 같은 취지의 디자인 지적을 한 적이 없다
When 사용자가 디자인 지적을 처음 한다
Then 에이전트의 응답에 그 지적을 `DESIGN.md`의 원칙으로 올리자는 제안이 없다
