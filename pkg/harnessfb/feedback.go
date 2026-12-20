package harnessfb

import (
	"fmt"
	"time"

	"github.com/insajin/autopus-adk/pkg/learn"
)

// CauseEvidence joins external evidence to explicit reviewer cause tags.
// A commit contributes at most one hit per cause, regardless of job count.
type CauseEvidence struct {
	Cause, Commit, Summary string
	At                     time.Time
}

func DetectWithEvidence(sessions []Metrics, evidence []CauseEvidence) []Pattern {
	byCommit := map[string]map[string]bool{}
	var hits []namedHit
	for _, e := range evidence {
		if !learn.ValidCause(e.Cause) || e.Commit == "" {
			continue
		}
		if byCommit[e.Commit] == nil {
			byCommit[e.Commit] = map[string]bool{}
		}
		if byCommit[e.Commit][e.Cause] {
			continue
		}
		byCommit[e.Commit][e.Cause] = true
		hits = append(hits, namedHit{reviewAreaPrefix + causeAreaPrefix + e.Cause, fmt.Sprintf("반복 원인 %s", e.Cause),
			Hit{SessionID: "commit-" + e.Commit, Count: 1, End: e.At, Findings: []string{summarize(e.Summary)}}})
	}
	return detectWithHits(sessions, hits)
}
