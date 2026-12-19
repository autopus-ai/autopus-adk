package harnessfb

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// Assessment is an explicit judgment of one rule's signal in one session.
// A rejected candidate, an absent fix or a lifted unrelated block is not a judgment.
type Assessment struct {
	SessionID string    `json:"session_id"`
	Verdict   string    `json:"verdict"`
	Evidence  string    `json:"evidence"`
	At        time.Time `json:"at"`
}

const falsePositive = "false-positive"

func (a Assessment) valid() bool {
	return a.SessionID != "" && (a.Verdict == "confirmed" || a.Verdict == falsePositive) &&
		strings.TrimSpace(a.Evidence) != "" && len(a.Evidence) <= 2000
}

// A decision stops applying when the approval, pattern or observed hit changes.
func assessmentKey(c Candidate, m Metrics, h Hit) string {
	data, _ := json.Marshal([]any{c.ID, digest(c), c.Decided, c.Pattern, m.SessionID, m.Platform, m.Start, h})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func assessmentRel(id string) string {
	return path.Join("autopus/harness-assessments", id+".jsonl")
}

type assessmentEntry struct {
	Key string `json:"key"`
	Assessment
}

// Assess records a correction or confirmation locally, never touching the
// approved rule. Only sessions showing its signal after approval are eligible.
func Assess(root, id, sessionID, verdict, evidence string, now time.Time) error {
	evidence, _ = secretscan.Redact(strings.Join(strings.Fields(evidence), " "))
	a := Assessment{SessionID: sessionID, Verdict: verdict, Evidence: evidence, At: now.UTC()}
	if !a.valid() {
		return errors.New("provide --session, --verdict confirmed|false-positive and --evidence (1–2000 bytes)")
	}
	c, err := ApprovedCandidate(root, id)
	if err != nil {
		return err
	}
	data, err := readFile(root, sessionRel(sessionID))
	if err != nil {
		return err
	}
	var m Metrics
	if json.Unmarshal(data, &m) != nil || m.SessionID != sessionID || c.ID != id || c.Decided == nil || !m.Start.After(*c.Decided) {
		return fmt.Errorf("expected a recorded session after approval of %s", id)
	}
	hit, ok := hitOf(m, c.Pattern)
	if !ok {
		return fmt.Errorf("the session has no matching signal for %s", id)
	}
	git, err := GitDir(root)
	if err != nil {
		return err
	}
	line, err := json.Marshal(assessmentEntry{Key: assessmentKey(c, m, hit), Assessment: a})
	if err != nil {
		return err
	}
	return appendFile(git, assessmentRel(id), append(line, '\n'))
}

// MeasuredEffects includes only locally recorded judgments of matching
// samples. Reassessment replaces the previous verdict for the same hit.
func MeasuredEffects(root string, sessions []Metrics, approved []Candidate) ([]Effect, error) {
	git, err := GitDir(root)
	if err != nil {
		return nil, err
	}
	judgments := make(map[string]Assessment)
	for _, c := range approved {
		if !ValidID(c.ID) {
			return nil, errors.New("invalid harness rule ID")
		}
		data, err := readFile(git, assessmentRel(c.ID))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(bytes.NewReader(data))
		for sc.Scan() {
			var entry assessmentEntry
			if json.Unmarshal(sc.Bytes(), &entry) != nil || !entry.valid() || entry.Key == "" {
				return nil, fmt.Errorf("invalid assessment for %s", c.ID)
			}
			judgments[entry.Key] = entry.Assessment
		}
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	return effects(sessions, approved, judgments), nil
}

func (e *Effect) assessedFalse(c Candidate, m Metrics, hit Hit, judgments map[string]Assessment) bool {
	if len(judgments) == 0 {
		return false
	}
	a, found := judgments[assessmentKey(c, m, hit)]
	if !found || a.SessionID != m.SessionID {
		return false
	}
	e.Assessments = append(e.Assessments, a)
	if a.Verdict == falsePositive {
		e.FalsePositives++
		return true
	}
	return false
}
