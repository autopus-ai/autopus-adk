package harnessfb

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCurrentReviewState_ReviewerFixes(t *testing.T) {
	commit := func(cmd, out string, isErr bool) []string {
		use := `{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"c1","name":"Bash","input":{"command":` + strconv.Quote(cmd) + `}}]}}`
		res := `{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"c1","is_error":` + strconv.FormatBool(isErr) + `,"content":` + strconv.Quote(out) + `}]}}`
		return []string{use, res}
	}
	reviewed := func(verdict string) []string {
		return []string{rvEdit, strings.NewReplacer("ID", "r1").Replace(rvSpawn), strings.NewReplacer("ID", "r1", "BODY", "Verdict: "+verdict).Replace(rvResult)}
	}
	// A commit whose chained push failed still ends the change.
	recs := append(reviewed("APPROVE"), commit(`git commit -m "feat: x" && git push`, "Exit code 1\n[feat/x 1a2b3c4] feat: x\nerror: failed to push some refs", true)...)
	assert.Equal(t, 0, reviewStateOf(t, recs...).Reviews, "a commit with a failed push ends the change")
	recs = append(reviewed("APPROVE"), commit(`git commit -q -F m.txt && gh pr create --fill`, "Exit code 1\naborted: you must first push the current branch", true)...)
	assert.Equal(t, 0, reviewStateOf(t, recs...).Reviews, "a quiet commit with a failed PR create ends the change")
	recs = append(reviewed("APPROVE"), commit(`git commit -m x && git push`, "nothing to commit, working tree clean", true)...)
	assert.Equal(t, 1, reviewStateOf(t, recs...).Reviews, "no commit made: the change goes on")

	// A failed or killed background reviewer, or an errored foreground one, is no review.
	for _, status := range []string{"failed", "killed"} {
		st := reviewStateOf(t, rvEdit, strings.NewReplacer("ID", "r1").Replace(rvSpawn),
			strings.NewReplacer("ID", "r1", "BODY", `Async agent launched\nagentId: abc`).Replace(rvResult),
			`{"type":"user","timestamp":"TS","message":{"role":"user","content":"<task-notification>\n<tool-use-id>r1</tool-use-id>\n<status>`+status+`</status></task-notification>"}}`)
		assert.Equal(t, 0, st.Reviews, status)
	}
	errored := strings.Replace(strings.NewReplacer("ID", "r1", "BODY", "API error").Replace(rvResult), `"tool_use_id":"r1"`, `"tool_use_id":"r1","is_error":true`, 1)
	assert.Equal(t, 0, reviewStateOf(t, rvEdit, strings.NewReplacer("ID", "r1").Replace(rvSpawn), errored).Reviews, "errored")

	// A review still running gives no verdict yet.
	st := reviewStateOf(t, rvEdit, strings.NewReplacer("ID", "r1").Replace(rvSpawn), strings.NewReplacer("ID", "r1", "BODY", `Async agent launched\nagentId: abc`).Replace(rvResult))
	assert.False(t, st.Known, "a running review")

	// A review started before a commit and finished after it reviews the committed change.
	st = reviewStateOf(t, rvEdit, strings.NewReplacer("ID", "r1").Replace(rvSpawn),
		strings.NewReplacer("ID", "r1", "BODY", `Async agent launched\nagentId: abc`).Replace(rvResult), rvCommit, rvCommitOK, rvEdit,
		`{"type":"user","timestamp":"TS","message":{"role":"user","content":"<task-notification>\n<tool-use-id>r1</tool-use-id>\n<status>completed</status>\n<result>Verdict: APPROVE</result></task-notification>"}}`)
	assert.Equal(t, 0, st.Reviews, "the review of the committed change")
}

func TestVerdictOf_TemplatesAndKoreanWords(t *testing.T) {
	for report, want := range map[string]string{
		"리뷰 결과: ✅ 승인 / ⚠️ 수정 요청 / ❌ 거부":                  "",
		"Verdict: APPROVE or REQUEST_CHANGES, once done": "",
		"최종 판정: 변경 필요":                                   VerdictChanges,
		"판정: 반려":                                         VerdictChanges,
		"판정: 통과":                                         VerdictApprove,
		"Verdict: REQUEST_CHANGES":                       VerdictChanges,
	} {
		assert.Equal(t, want, verdictOf(report), report)
	}
}
