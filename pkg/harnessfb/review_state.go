package harnessfb

import (
	"encoding/json"
	"path"
	"regexp"
	"strings"
	"time"
)

// The Stop hook decides whether a change needs its independent review from
// the transcript, not from a sentence asking the agent to check: a prose
// instruction is followed or not, a count is the same every time.

// Review verdicts as the parser records them.
const (
	VerdictApprove = "approve"
	VerdictChanges = "changes"
)

var (
	verdictLine = regexp.MustCompile(`(?im)^.*?(?:verdict|리뷰 결과|판정)\**\s*[:：][^\p{L}\p{N}\n]{0,8}(REQUEST_CHANGES|REJECT|APPROVE|수정 요청|변경 요청|수정 필요|변경 필요|반려|거부|승인).*$`)
	verdictWord = regexp.MustCompile(`\b(REQUEST_CHANGES|REJECT|APPROVE)\b`)
	// verdictList is what follows a verdict word in a template that lists
	// them: a slash, bar, "or" or "또는" (emoji and marks around it), then
	// another verdict.
	verdictList = regexp.MustCompile(`^[^\p{L}\p{N}\n]*?(?:[/|]|\s(?:or|또는)\s)[^\p{L}\p{N}\n]*(REQUEST_CHANGES|REJECT|APPROVE|수정 요청|변경 요청|수정 필요|변경 필요|반려|거부|승인)`)
)

// verdictOf reads a review report's verdict: a "Verdict:" (or 리뷰 결과,
// 판정) line first; otherwise the one verdict word the report uses, since a
// template that lists all three says nothing.
func verdictOf(report string) string {
	word := ""
	for _, m := range verdictLine.FindAllStringSubmatchIndex(report, -1) {
		// A template line lists the verdicts ("APPROVE / REQUEST_CHANGES")
		// and decides nothing; a verdict with another word later in its
		// sentence ("REQUEST_CHANGES (APPROVE once ...)") still decides.
		if verdictList.MatchString(report[m[3]:m[1]]) {
			continue
		}
		word = strings.ToUpper(report[m[2]:m[3]])
		break
	}
	if word == "" && !verdictLine.MatchString(report) {
		seen := map[string]bool{}
		for _, m := range verdictWord.FindAllString(report, -1) {
			seen[m] = true
		}
		if len(seen) == 1 {
			for w := range seen {
				word = w
			}
		}
	}
	switch word {
	case "APPROVE", "승인":
		return VerdictApprove
	case "REQUEST_CHANGES", "REJECT", "수정 요청", "변경 요청", "수정 필요", "변경 필요", "반려", "거부":
		return VerdictChanges
	}
	return ""
}

// noteReview records a finished review of the current change: its verdict,
// when known, and when it ended.
func (s *Session) noteReview(report string, at time.Time) {
	v := verdictOf(report)
	if v == "" {
		return // a progress note or an idle message ends no review
	}
	// Within a round, a request for changes outweighs an approval.
	if v == VerdictChanges || s.LastVerdict == "" {
		s.LastVerdict = v
	}
	if at.After(s.LastReviewEnd) {
		s.LastReviewEnd = at
	}
}

// ReviewState is what the transcript says about the change under work: the
// independent reviews it had, the last one's verdict, and whether anything
// was edited after it.
type ReviewState struct {
	Known       bool
	Reviews     int
	Verdict     string
	EditedAfter bool
	// LastEnd is when the last review ended: it names the review a
	// follow-up request was made for, so the request is made once.
	LastEnd time.Time
	// Model is the model the last review ran on, "" when the transcript
	// does not say (a background reviewer's notification names none).
	Model string
}

// reviewCacheRel is the Stop hook's own copy of a session's parse, kept
// apart from the record the background observe run writes and locks.
func reviewCacheRel(id string) string {
	return path.Join(RuntimeDir, "review", unsafeID.ReplaceAllString(id, "_")+".json")
}

// reviewReadBudget bounds the transcript reading one stop does: a long
// session's first stop would otherwise parse hundreds of MB in the
// foreground. Until the parse has caught up, the state is not Known.
var reviewReadBudget = time.Second

// CurrentReviewState folds the transcript bytes the Stop hook has not read
// yet into its cached parse and reports the change's reviews. It starts
// from the background observe run's record when that has read further, and
// reads for at most reviewReadBudget per stop. Anything it cannot read, or
// has not caught up with, gives a state that is not Known.
func CurrentReviewState(root, id, transcript string) ReviewState {
	if id == "" || transcript == "" {
		return ReviewState{}
	}
	rel := reviewCacheRel(id)
	s := Session{Metrics: Metrics{SessionID: id}}
	if data, err := readFile(root, rel); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	if data, err := readFile(root, sessionRel(id)); err == nil {
		var obs Session
		if json.Unmarshal(data, &obs) == nil && obs.Offset > s.Offset {
			s = obs
		}
	}
	s.Root = root
	done, err := ReadClaudeTranscriptUntil(transcript, &s, time.Now().Add(reviewReadBudget))
	if err != nil {
		return ReviewState{}
	}
	if prepareDir(root, path.Dir(rel)) == nil {
		_ = writeJSON(root, rel, s)
	}
	if !done || s.Records == 0 {
		return ReviewState{} // not caught up yet, or not a transcript the parser knows
	}
	for _, sp := range s.Open {
		if sp.Kind == "review" {
			return ReviewState{} // a review still running: its result is not known yet
		}
	}
	return ReviewState{
		Known:       true,
		Reviews:     s.TurnRevs,
		Verdict:     s.LastVerdict,
		EditedAfter: s.TurnRevs > 0 && s.LastEdit.After(s.LastReviewEnd),
		LastEnd:     s.LastReviewEnd,
		Model:       s.LastReviewModel,
	}
}

// noteSpanModel keeps the model a review agent runs on: Claude Code
// records it as the tool result's resolvedModel, on the launch of a
// background agent or teammate as on a finished foreground one. A context
// suffix such as "[1m]" is not part of the model's name.
func (s *Session) noteSpanModel(id string, result json.RawMessage) {
	sp, ok := s.Open[id]
	if !ok || sp.Kind != "review" || len(result) == 0 {
		return
	}
	var r struct {
		ResolvedModel string `json:"resolvedModel"`
	}
	if json.Unmarshal(result, &r) != nil || r.ResolvedModel == "" {
		return
	}
	model, _, _ := strings.Cut(r.ResolvedModel, "[")
	sp.Model = strings.TrimSpace(model)
	s.Open[id] = sp
}
