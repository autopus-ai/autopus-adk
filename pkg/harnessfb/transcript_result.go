package harnessfb

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

// foldMeta reads a harness-written user record only for a background
// reviewer's report, which Claude Code delivers as one.
func (s *Session) foldMeta(rec record) {
	text, list := blocks(rec.Message)
	for _, b := range list {
		if b.Type == "text" {
			text += b.Text
		}
	}
	s.readReports(text, rec.Timestamp)
}

var (
	agentIDLine = regexp.MustCompile(`agentId: ([A-Za-z0-9_-]+)`)
	// A named teammate's spawn result names it instead of an agentId.
	teammateIDLine = regexp.MustCompile(`(?m)^\s*(?:agent_id|name): ([A-Za-z0-9_.-]+)(@[A-Za-z0-9_.-]+)?\s*$`)
)

func (s *Session) result(b block, at time.Time) {
	var text string
	if json.Unmarshal(b.Content, &text) != nil {
		var parts []block
		_ = json.Unmarshal(b.Content, &parts)
		for _, p := range parts {
			text += p.Text
		}
	}
	if s.Commits[b.ToolUseID] {
		delete(s.Commits, b.ToolUseID)
		// A commit closes a change: a review after it reviews another. Git's
		// summary line proves one; a quiet commit (git commit -q) succeeded
		// when the call printed no failure. One whose chained push or PR
		// create failed is left to the Stop hook, which reads the reflog.
		if commitMade.MatchString(text) || (!b.IsError && !commitFailed.MatchString(text)) {
			s.endChange()
		}
	}
	sp, ok := s.Open[b.ToolUseID]
	if !ok {
		return
	}
	if m := timedOut.FindStringSubmatch(text); m != nil && (sp.Kind == "test" || sp.Kind == "bash") {
		s.Timeouts++
		s.TimeoutSeconds += timeoutSeconds(m)
	}
	if sp.Kind == "review" {
		if s.Reviewers == nil {
			s.Reviewers = map[string]bool{}
		}
		var ids []string
		if m := agentIDLine.FindStringSubmatch(text); m != nil {
			ids = append(ids, m[1])
		}
		for _, m := range teammateIDLine.FindAllStringSubmatch(text, -1) {
			ids = append(ids, m[1])
		}
		for _, id := range ids {
			s.Reviewers[id] = true
			if sp.Model != "" {
				if s.ReviewerModels == nil {
					s.ReviewerModels = map[string]string{}
				}
				s.ReviewerModels[id] = sp.Model
			}
			if sp.Gen == s.Gen {
				if s.CurReviewers == nil {
					s.CurReviewers = map[string]bool{}
				}
				s.CurReviewers[id] = true
			}
		}
	}
	if m := teammateIDLine.FindStringSubmatch(text); m != nil && strings.Contains(text, "Spawned successfully") {
		// A teammate spawned: its work arrives as teammate messages, so the
		// spawn itself is neither a review nor a finished agent.
		if s.Teammates == nil {
			s.Teammates = map[string]bool{}
		}
		for _, m := range teammateIDLine.FindAllStringSubmatch(text, -1) {
			s.Teammates[m[1]] = true
		}
		delete(s.Open, b.ToolUseID)
		return
	}
	// A background command or agent ends when its notification arrives.
	background := strings.Contains(text, "running in background with ID") || strings.Contains(text, "Async agent launched") ||
		strings.Contains(text, `"resumedAgentId"`)
	if background {
		return
	}
	if sp.Kind == "review" && !b.IsError {
		found := reviewFindings(text, s.Cwd, s.Paths)
		s.addFindings(found)
		s.noteResult(text, found, at)
		if sp.Gen == s.Gen {
			s.noteReview(text, at)
		}
	}
	s.closeAs(b.ToolUseID, at, !b.IsError)
}

// closeAs ends a span; ok is false for an agent that failed, was killed or
// errored: a review that did not finish is no review.
func (s *Session) closeAs(id string, at time.Time, ok bool) {
	sp, found := s.Open[id]
	if !found {
		return
	}
	delete(s.Open, id)
	if sp.Kind == "review" && (!ok || sp.Gen != s.Gen) {
		if ok {
			s.Reviews++ // a finished review of a change already ended
		}
		return
	}
	secs := at.Sub(sp.Start).Seconds()
	if secs < 0 {
		secs = 0
	}
	switch sp.Kind {
	case "test":
		s.TestRuns++

	case "agent":
		// A sub-agent's own edits are not in this transcript; one that
		// ran may have fixed what a review found.
		s.LastEdit = at
	case "review":
		// Reviews started side by side are one round; a review started after
		// one finished (Repeat) is the next.
		if sp.Repeat || s.TurnRevs == 0 {
			s.TurnRevs++
		}
		s.Reviews++
		if at.After(s.LastReviewEnd) {
			s.LastReviewEnd = at
		}
		if sp.Model != "" {
			s.LastReviewModel = sp.Model
		}

		if sp.Repeat {
			s.RepeatReviews++
			s.RepeatReviewSeconds += secs
			s.Pending = append(s.Pending, pendingRepeat{End: at, Seconds: secs})
		}
	}
}
