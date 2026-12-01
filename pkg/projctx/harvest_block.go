package projctx

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// workflowBlocks are Stop-hook block kinds about how the agent works (the
// language policy, an owed review or test-first round, a possible secret,
// versions), not about the repository.
var workflowBlocks = map[string]bool{"language": true, "followup": true, "test-first": true, "secret": true, "version": true}

var (
	failedSummary = regexp.MustCompile("^Verification failed: `([^`]*)` \\((.*)\\)\\.?$")
	slowReason    = regexp.MustCompile(`(?i)did not finish within|no progress for|suspected hang|ran out of time|budget`)
	failName      = regexp.MustCompile(`--- FAIL: (Test[A-Za-z0-9_/]*)|\b([A-Za-z0-9_./-]+\.Test[A-Za-z0-9_]*)\b`)
	numbers       = regexp.MustCompile(`\d+(\.\d+)?(ms|s|m|h)?`)
)

// minBlockSessions is how many sessions a failing-test block must recur in
// before it is proposed: one failing test is usually the change's own.
const minBlockSessions = 2

// blockFact reads one Stop block. A verification that ran out of the Stop
// budget is proposed at once. A failure is keyed on the tests that failed
// and the message they printed, and proposed only once that same failure
// blocked a second session; the claim says only that. (Environment
// problems never block a stop: the gate reports them and lets it end.)
// The reason a block is left out is returned instead.
func (s Store) blockFact(in harnessfb.Incident, session string) (Fact, string) {
	if workflowBlocks[in.BlockKind] || strings.HasPrefix(in.BlockKind, "hook:") {
		return Fact{}, "workflow block"
	}
	first, rest, _ := strings.Cut(strings.TrimSpace(in.Reason), "\n")
	m := failedSummary.FindStringSubmatch(first)
	if m == nil {
		return Fact{}, "block names no verification step"
	}
	cmd, why := m[1], m[2]
	ev := []string{"stop-block: " + oneLine(first), "session " + session + " at " + in.At.UTC().Format("2006-01-02T15:04:05Z")}
	if slowReason.MatchString(why) {
		return Fact{ID: Slug("stop-block-slow", cmd), Evidence: ev,
			Claim: "`" + cmd + "` cannot be verified whole within the Stop-hook budget: the Stop hook blocked when it ran out of time."}, ""
	}
	tests, message := failure(rest)
	more, whyMsg := failure(why)
	for _, t := range more {
		if !slices.Contains(tests, t) {
			tests = append(tests, t)
		}
	}
	if message == "" {
		message = whyMsg
	}
	key := cmd + "\x00" + strings.Join(tests, ",") + "\x00" + message
	if n := s.recur("stop-block-"+shortHash(key), session); n < minBlockSessions {
		return Fact{}, "failure seen in one session"
	}
	what := "`" + cmd + "`"
	if len(tests) > 0 {
		what = strings.Join(limit(tests, 3), ", ") + " in `" + cmd + "`"
	}
	return Fact{ID: Slug("stop-block-test", cmd, shortHash(key)), Evidence: append(ev, "message: "+message),
		Claim: what + " blocked the Stop hook with the same failure in more than one session (" + message + ")."}, ""
}

// failure names the failed tests a block reports and its first message
// line, numbers normalised.
func failure(text string) ([]string, string) {
	var tests []string
	message := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if m := failName.FindStringSubmatch(line); m != nil {
			name := m[1] + m[2]
			if !slices.Contains(tests, name) {
				tests = append(tests, name)
			}
			continue
		}
		if message == "" && line != "" && !strings.HasPrefix(line, "=== ") && !strings.HasPrefix(line, "FAIL") {
			message = numbers.ReplaceAllString(line, "N")
		}
	}
	return tests, oneLine(message)
}

// recurDir keeps, per recurring cause, the distinct occurrences (sessions,
// commits) seen, inside the git directory.
const recurDir = "autopus/context/recur"

// maxOccurrences bounds one cause's record.
const maxOccurrences = 20

// recur notes one occurrence of a cause and returns how many distinct
// occurrences it has had.
func (s Store) recur(key, occurrence string) int {
	rel := path.Join(recurDir, Slug(key)+".json")
	var seen []string
	if data, err := harnessfb.ReadFile(s.Git, rel); err == nil {
		_ = json.Unmarshal(data, &seen)
	}
	if occurrence != "" && !slices.Contains(seen, occurrence) {
		seen = append(seen, occurrence)
		if len(seen) > maxOccurrences {
			seen = seen[len(seen)-maxOccurrences:]
		}
		if data, err := json.Marshal(seen); err == nil {
			_ = harnessfb.WriteFile(s.Git, rel, data)
		}
	}
	return len(seen)
}
