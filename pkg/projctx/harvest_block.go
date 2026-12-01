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
	envReason     = regexp.MustCompile(`(?i)not installed|does not exist|command not found|executable file not found|connection refused|cannot connect|no such host|permission denied`)
	numbers       = regexp.MustCompile(`\d+(\.\d+)?(ms|s|m|h)?`)
)

// minBlockSessions is how many sessions a failing-test block must recur in
// before it is proposed: one failing test is usually the change's own.
const minBlockSessions = 2

// blockFact reads one Stop block. A verification that ran out of the Stop
// budget or failed for an environment reason is proposed at once; a failing
// test only once the same normalised cause blocked a second session. The
// reason a block is left out is returned instead.
func (s Store) blockFact(in harnessfb.Incident, session string) (Fact, string) {
	if workflowBlocks[in.BlockKind] || strings.HasPrefix(in.BlockKind, "hook:") {
		return Fact{}, "workflow block"
	}
	first, _, _ := strings.Cut(strings.TrimSpace(in.Reason), "\n")
	m := failedSummary.FindStringSubmatch(first)
	if m == nil {
		return Fact{}, "block names no verification step"
	}
	cmd, why := m[1], m[2]
	norm := numbers.ReplaceAllString(why, "N")
	key := cmd + "\x00" + norm
	ev := []string{"stop-block: " + oneLine(first), "session " + session + " at " + in.At.UTC().Format("2006-01-02T15:04:05Z")}
	switch {
	case slowReason.MatchString(why):
		return Fact{ID: Slug("stop-block-slow", cmd), Evidence: ev,
			Claim: "`" + cmd + "` cannot be verified whole within the Stop-hook budget: the Stop hook blocked when it ran out of time."}, ""
	case envReason.MatchString(why) || envReason.MatchString(in.Reason):
		return Fact{ID: Slug("stop-block-env", cmd), Evidence: ev,
			Claim: "`" + cmd + "` fails here for an environment reason before any code is judged: " + oneLine(norm) + "."}, ""
	}
	if n := s.recur("stop-block-"+shortHash(key), session); n < minBlockSessions {
		return Fact{}, "failing test seen in one session"
	}
	return Fact{ID: Slug("stop-block-test", cmd, shortHash(key)), Evidence: ev,
		Claim: "`" + cmd + "` blocked the Stop hook in several sessions with the same failure (" + oneLine(norm) +
			"): it fails without the change at hand, so fix it on the base branch rather than in an unrelated change."}, ""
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
