"남은것 다 완주하자."

(합의한 방향, docs/design/context-harness.md의 "A fact is debt: the ladder") 맥락 사실은 부채다. 각 사실을 가능한 가장 높은 칸으로 올린다: 없앤다(환경·스크립트·도구를 고쳐 함정 제거) > 강제한다(검사·hook·테스트로 막음) > 알린다(.autopus/context/의 공유 사실, 증거와 만료 검사) > 기억한다(개인 에이전트 기억, 최하단). 성공 지표는 쌓인 사실의 수가 아니라 위로 올라가 사라진 사실의 수다.

이번에 할 것:
1. 사건 수확: 비용을 치른 자리에서 repo 사실 제안을 만든다. 에이전트가 기억을 쓰는 순간(Claude Code auto memory 먼저), Stop hook이 막은 순간, CI가 실패한 순간. 머신 사실과 개인·작업방식 기억은 repo 제안으로 만들지 않는다. 기존 auto context 제안 저장소와 승인 흐름(사람 승인, 독립 검사)을 그대로 쓴다.
2. 사다리 라벨: 모든 제안과 사실에 오를 수 있는 가장 높은 칸과 그 방법을 붙이고, 칸이 올라가 사라진 사실을 센다.
3. auto context의 남은 한계: 세션 색인 로딩을 Claude Code 외 플랫폼(Codex, Antigravity, OpenCode, OMP)에도 하고, CI가 Makefile target으로 준비하는 테스트(바이너리를 먼저 빌드하는 e2e)를 probe가 실패로 오보하지 않고 "CI는 이렇게 준비한다"는 사실로 보고한다.
