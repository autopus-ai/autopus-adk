package harnessfb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerdictOf(t *testing.T) {
	cases := map[string]string{
		"Verdict: REQUEST_CHANGES | Issues: 5":                 VerdictChanges,
		"리뷰 결과: **APPROVE**":                                   VerdictApprove,
		"Verdict: REJECT":                                      VerdictChanges,
		"리뷰 결과: APPROVE / REQUEST_CHANGES / REJECT (template)": "",
		"리뷰 결과: 수정 요청":                                         VerdictChanges,
		"**판정**: 승인":                                           VerdictApprove,
		"**Verdict**: APPROVE":                                 VerdictApprove,
		"the change is fine. APPROVE":                          VerdictApprove,
		"APPROVE or REQUEST_CHANGES, undecided":                "",
		"no verdict here":                                      "",
	}
	for in, want := range cases {
		assert.Equal(t, want, verdictOf(in), in)
	}
}

const (
	rvSpawn    = `{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"ID","name":"Agent","input":{"subagent_type":"reviewer"}}]}}`
	rvResult   = `{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"ID","content":"BODY"}]}}`
	rvEdit     = `{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"e1","name":"Edit","input":{"file_path":"a.go"}}]}}`
	rvCommit   = `{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"c1","name":"Bash","input":{"command":"git commit -m x"}}]}}`
	rvCommitOK = `{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"c1","content":"[main 1a2b3c4] x"}]}}`
	rvCommitNo = `{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"c1","content":"[ERROR] commit message missing sign-off"}]}}`
)

func review(id, verdict string) []string {
	r := strings.NewReplacer("ID", id, "BODY", "Verdict: "+verdict)
	return []string{r.Replace(rvSpawn), r.Replace(rvResult)}
}

func writeTranscript(t *testing.T, p string, recs []string) {
	t.Helper()
	t0 := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	var b strings.Builder
	for i, r := range recs {
		b.WriteString(strings.Replace(r, "TS", t0.Add(time.Duration(i)*time.Minute).Format(time.RFC3339), 1) + "\n")
	}
	require.NoError(t, os.WriteFile(p, []byte(b.String()), 0o600))
}

func TestCurrentReviewState_CountsTheChangesReviews(t *testing.T) {
	cases := []struct {
		name string
		recs []string
		want ReviewState
	}{
		{"none", []string{rvEdit}, ReviewState{Known: true}},
		{"approved", append([]string{rvEdit}, review("r1", "APPROVE")...), ReviewState{Known: true, Reviews: 1, Verdict: VerdictApprove}},
		{"changes then edit", append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), rvEdit),
			ReviewState{Known: true, Reviews: 1, Verdict: VerdictChanges, EditedAfter: true}},
		{"two", append(append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), rvEdit), review("r2", "APPROVE")...),
			ReviewState{Known: true, Reviews: 2, Verdict: VerdictApprove}},
		{"commit starts a new change", append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), rvCommit, rvCommitOK, rvEdit), ReviewState{Known: true}},
		{"a refused commit does not", append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), rvCommit, rvCommitNo, rvEdit),
			ReviewState{Known: true, Reviews: 1, Verdict: VerdictChanges, EditedAfter: true}},
		{"grep for git commit is not one", append(append([]string{rvEdit}, review("r1", "APPROVE")...),
			strings.Replace(rvCommit, "git commit -m x", `grep -rn \"git commit\" .`, 1), strings.Replace(rvCommitOK, "[main 1a2b3c4] x", "README.md:3: git commit", 1)),
			ReviewState{Known: true, Reviews: 1, Verdict: VerdictApprove}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			p := filepath.Join(t.TempDir(), "t.jsonl")
			writeTranscript(t, p, tc.recs)
			got := CurrentReviewState(root, "s", p)
			got.LastEnd = time.Time{}
			assert.Equal(t, tc.want, got)
		})
	}
}

// A background reviewer's verdict arrives in its report message.
func TestCurrentReviewState_BackgroundReviewerVerdict(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	writeTranscript(t, p, []string{
		rvEdit,
		strings.NewReplacer("ID", "r1").Replace(rvSpawn),
		strings.NewReplacer("ID", "r1", "BODY", `Async agent launched\nagentId: abc`).Replace(rvResult),
		`{"type":"user","timestamp":"TS","isMeta":true,"message":{"role":"user","content":"<agent-message from=\"abc\">\nVerdict: REQUEST_CHANGES\n</agent-message>"}}`,
		`{"type":"user","timestamp":"TS","message":{"role":"user","content":"<task-notification>\n<tool-use-id>r1</tool-use-id>\n<status>completed</status></task-notification>"}}`,
		rvEdit,
	})
	got := CurrentReviewState(root, "s", p)
	assert.Equal(t, 1, got.Reviews)
	assert.Equal(t, VerdictChanges, got.Verdict)
	assert.True(t, got.EditedAfter)
}

// The hook keeps its own parse and reads only what was appended since.
func TestCurrentReviewState_ReadsOnlyNewBytes(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	writeTranscript(t, p, append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...))
	first := CurrentReviewState(root, "s/../x", p)
	require.True(t, first.Known)
	assert.False(t, first.EditedAfter)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString(strings.Replace(rvEdit, "TS", "2026-11-28T10:00:00Z", 1) + "\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	second := CurrentReviewState(root, "s/../x", p)
	assert.Equal(t, 1, second.Reviews)
	assert.True(t, second.EditedAfter)
	assert.FileExists(t, filepath.Join(root, filepath.FromSlash(reviewCacheRel("s/../x"))))
	assert.NoFileExists(t, filepath.Join(root, filepath.FromSlash(sessionRel("s/../x"))), "the observe run's record is not written")
	assert.False(t, CurrentReviewState(root, "s", filepath.Join(t.TempDir(), "missing.jsonl")).Known)
	odd := filepath.Join(t.TempDir(), "odd.jsonl")
	require.NoError(t, os.WriteFile(odd, []byte("not json\n{\"kind\":\"note\"}\n"), 0o600))
	assert.False(t, CurrentReviewState(root, "odd", odd).Known, "nothing the parser understands")
}

func reviewStateOf(t *testing.T, recs ...string) ReviewState {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	writeTranscript(t, p, recs)
	return CurrentReviewState(t.TempDir(), "s", p)
}

// A reviewer teammate: spawning it and messaging it are not reviews; its
// report with a verdict is. Another teammate's reply may follow an edit.
func TestCurrentReviewState_Teammates(t *testing.T) {
	spawn := func(id, name, kind string) []string {
		return []string{
			`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Agent","input":{"subagent_type":"` + kind + `","name":"` + name + `"}}]}}`,
			`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"Spawned successfully.\nagent_id: ` + name + `@team\nname: ` + name + `"}]}}`,
		}
	}
	send := func(id, to string) []string {
		return []string{
			`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"SendMessage","input":{"to":"` + to + `"}}]}}`,
			`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"Message sent"}]}}`,
		}
	}
	msg := func(from, body string) string {
		return `{"type":"user","timestamp":"TS","message":{"role":"user","content":"Another Claude session sent a message:\n<teammate-message teammate_id=\"` + from + `\">\n` + body + `\n</teammate-message>"}}`
	}
	var recs []string
	recs = append(recs, rvEdit)
	recs = append(recs, spawn("a1", "rev", "reviewer")...)
	recs = append(recs, spawn("a2", "fixer", "executor")...)
	recs = append(recs, send("m1", "rev")...)
	recs = append(recs, msg("rev", "progress: reading the diff"))
	recs = append(recs, msg("rev", "Verdict: REQUEST_CHANGES"))
	st := reviewStateOf(t, recs...)
	assert.Equal(t, 1, st.Reviews, "spawn and message are not reviews; the verdict is")
	assert.False(t, st.EditedAfter)

	recs = append(recs, send("m2", "fixer")...)
	recs = append(recs, msg("fixer", "done: applied the fix"))
	st = reviewStateOf(t, recs...)
	assert.Equal(t, 1, st.Reviews)
	assert.True(t, st.EditedAfter, "a working teammate's reply may follow its edits")
}

func TestCurrentReviewState_ReadOnlyWorkIsNotAnEdit(t *testing.T) {
	ro := strings.NewReplacer("ID", "q1", `"subagent_type":"reviewer"`, `"subagent_type":"qa-explorer","description":"QA hunt: review decision"`)
	st := reviewStateOf(t, append(append([]string{rvEdit}, review("r1", "APPROVE")...),
		ro.Replace(rvSpawn), strings.NewReplacer("ID", "q1", "BODY", "no bugs").Replace(rvResult),
		strings.Replace(rvCommit, `git commit -m x`, `go test ./... 2>&1 | tee /tmp/qa.log; auto verify stop --last > $TMPDIR/last.txt`, 1))...)
	assert.Equal(t, ReviewState{Known: true, Reviews: 1, Verdict: VerdictApprove}, ReviewState{Known: st.Known, Reviews: st.Reviews, Verdict: st.Verdict, EditedAfter: st.EditedAfter})
	assert.True(t, writesTree("echo x > pkg/a.go", "/repo"))
	assert.True(t, writesTree("cat x | tee /repo/b.txt", "/repo"))
	assert.False(t, writesTree("go test 2>&1 > /dev/null", "/repo"))
}

func TestCurrentReviewState_UnknownShapesFallBack(t *testing.T) {
	assert.False(t, reviewStateOf(t, `{"type":"user","timestamp":"TS","content":"no message field"}`).Known)
}

// A large transcript is read over several stops within the budget; until
// caught up the state is not Known. A newer observe record is a head start.
func TestCurrentReviewState_ReadsWithinABudget(t *testing.T) {
	old := reviewReadBudget
	reviewReadBudget = -time.Second // past already: one line per call at most
	t.Cleanup(func() { reviewReadBudget = old })
	root := t.TempDir()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	writeTranscript(t, p, append([]string{rvEdit}, review("r1", "APPROVE")...))
	assert.False(t, CurrentReviewState(root, "s", p).Known, "not caught up")

	reviewReadBudget = time.Minute
	obs := Session{Metrics: Metrics{SessionID: "s2"}}
	require.NoError(t, ReadClaudeTranscript(p, &obs))
	require.NoError(t, prepareDir(root, SessionsDir))
	require.NoError(t, writeJSON(root, sessionRel("s2"), obs))
	st := CurrentReviewState(root, "s2", p)
	assert.True(t, st.Known)
	assert.Equal(t, 1, st.Reviews)
}

// Reviewers run side by side are one round, and its request for changes
// outweighs the other's approval.
func TestCurrentReviewState_SideBySideReviewsAreOneRound(t *testing.T) {
	r := func(id, body string) string {
		return strings.NewReplacer("ID", id, "BODY", body).Replace(rvResult)
	}
	sp := func(id string) string { return strings.NewReplacer("ID", id).Replace(rvSpawn) }
	st := reviewStateOf(t, rvEdit, sp("r1"), sp("r2"), r("r1", "Verdict: REQUEST_CHANGES"), r("r2", "Verdict: APPROVE"), rvEdit)
	assert.Equal(t, 1, st.Reviews)
	assert.Equal(t, VerdictChanges, st.Verdict)
	assert.True(t, st.EditedAfter)
	st = reviewStateOf(t, rvEdit, sp("r1"), sp("r2"), r("r1", "Verdict: REQUEST_CHANGES"), r("r2", "Verdict: APPROVE"), rvEdit,
		sp("r3"), r("r3", "Verdict: APPROVE"))
	assert.Equal(t, 2, st.Reviews, "a review started after the round finished is the next round")
	assert.Equal(t, VerdictApprove, st.Verdict)
}

// git commit -q prints nothing when it commits; a hook's refusal or "nothing
// to commit" is no commit.
func TestCurrentReviewState_QuietCommitEndsTheChange(t *testing.T) {
	res := func(body string) string { return strings.Replace(rvCommitOK, "[main 1a2b3c4] x", body, 1) }
	quiet := strings.Replace(rvCommit, "git commit -m x", "git commit -q -F msg.txt", 1)
	base := append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...)
	assert.Equal(t, 0, reviewStateOf(t, append(base, quiet, res(""), rvEdit)...).Reviews)
	assert.Equal(t, 1, reviewStateOf(t, append(base, quiet, res("nothing to commit, working tree clean"), rvEdit)...).Reviews)
	errored := strings.Replace(res("lore: missing prefix"), `"tool_use_id":"c1",`, `"tool_use_id":"c1","is_error":true,`, 1)
	assert.Equal(t, 1, reviewStateOf(t, append(base, quiet, errored, rvEdit)...).Reviews)
}

func TestIsEdit_FilesOutsideTheTreeAreNotEdits(t *testing.T) {
	assert.True(t, isEdit("Write", toolInput{FilePath: "/repo/a.go"}, "/repo"))
	assert.True(t, isEdit("Edit", toolInput{FilePath: "a.go"}, "/repo"))
	assert.False(t, isEdit("Write", toolInput{FilePath: "/tmp/notes.md"}, "/repo"))
	assert.False(t, isEdit("NotebookEdit", toolInput{NotebookPath: "/home/u/scratch.ipynb"}, "/repo"))
}

func tmSpawn(id, name, kind string) []string {
	return []string{
		`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Agent","input":{"subagent_type":"` + kind + `","name":"` + name + `"}}]}}`,
		`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"Spawned successfully.\nagent_id: ` + name + `@team\nname: ` + name + `"}]}}`,
	}
}

func tmMsg(from, body string) string {
	b, _ := json.Marshal("Another Claude session sent a message:\n<teammate-message teammate_id=\"" + from + "\">\n" + body + "\n</teammate-message>")
	return `{"type":"user","timestamp":"TS","message":{"role":"user","content":` + string(b) + `}}`
}

// R11: a reviewer teammate's verdict after the fixes is the second round.
func TestCurrentReviewState_TeammateSecondRound(t *testing.T) {
	recs := append([]string{rvEdit}, tmSpawn("a1", "rev", "reviewer")...)
	recs = append(recs, tmMsg("rev", "Verdict: REQUEST_CHANGES"), rvEdit, tmMsg("rev", "Verdict: APPROVE"))
	st := reviewStateOf(t, recs...)
	assert.Equal(t, 2, st.Reviews)
	assert.Equal(t, VerdictApprove, st.Verdict)
	assert.False(t, st.EditedAfter)
	recs = append(recs, tmMsg("rev", "still here, idle"))
	assert.False(t, reviewStateOf(t, recs...).EditedAfter, "a message with no verdict does not move the review")
}

// R12: an edit of a repository file after cd into a subdirectory is an edit.
func TestCurrentReviewState_EditAfterCdIsAnEdit(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	edit := `{"type":"assistant","timestamp":"TS","cwd":"` + root + `/sub","message":{"content":[{"type":"tool_use","id":"e9","name":"Edit","input":{"file_path":"` + root + `/m.go"}}]}}`
	writeTranscript(t, p, append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), edit))
	st := CurrentReviewState(root, "s", p)
	assert.True(t, st.EditedAfter)
}

// R13: a commit with environment variables in front is a commit.
func TestCurrentReviewState_EnvPrefixedCommit(t *testing.T) {
	c := strings.Replace(rvCommit, "git commit -m x", "GIT_COMMITTER_NAME=a GIT_COMMITTER_EMAIL=a@b git commit -q -F msg", 1)
	sub := strings.Replace(rvCommit, "git commit -m x", "(cd sub && git commit -q -m y)", 1)
	ok := strings.Replace(rvCommitOK, "[main 1a2b3c4] x", "", 1)
	base := append(append(append([]string{rvEdit}, review("r1", "REQUEST_CHANGES")...), rvEdit), review("r2", "APPROVE")...)
	assert.Equal(t, 0, reviewStateOf(t, append(base, c, ok, rvEdit)...).Reviews)
	assert.Equal(t, 0, reviewStateOf(t, append(base, sub, ok, rvEdit)...).Reviews)
}

// R14: a read-only teammate's messages and any teammate's status message
// are not edits.
func TestCurrentReviewState_TeammateStatusIsNotAnEdit(t *testing.T) {
	recs := append([]string{rvEdit}, tmSpawn("a1", "scout", "Explore")...)
	recs = append(recs, tmSpawn("a2", "impl", "general-purpose")...)
	recs = append(recs, review("r1", "APPROVE")...)
	recs = append(recs, tmMsg("scout", "found 3 callers"), tmMsg("impl", `{"type":"idle_notification","from":"impl"}`))
	assert.False(t, reviewStateOf(t, recs...).EditedAfter)
	recs = append(recs, tmMsg("impl", "applied the change to m.go"))
	assert.True(t, reviewStateOf(t, recs...).EditedAfter)
}

// R15: a teammate's verdict that names the other verdict later in its
// sentence is still a review, and edits after it are seen.
func TestCurrentReviewState_VerdictWithAnotherWordLater(t *testing.T) {
	recs := append([]string{rvEdit}, tmSpawn("a1", "rev", "reviewer")...)
	recs = append(recs, tmMsg("rev", "Verdict: REQUEST_CHANGES (APPROVE once the nil check is added)"))
	st := reviewStateOf(t, recs...)
	assert.Equal(t, 1, st.Reviews)
	assert.Equal(t, VerdictChanges, st.Verdict)
	st = reviewStateOf(t, append(recs, rvEdit)...)
	assert.True(t, st.EditedAfter)
}
