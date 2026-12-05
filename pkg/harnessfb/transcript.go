package harnessfb

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

// idleGap is the longest gap between two transcript records that still
// counts as session time; a longer one is a user away.
const idleGap = 30 * time.Minute

// span is a tool call still running: a test, a review, or another call
// whose end only a later record shows.
type span struct {
	Kind   string    `json:"kind"` // test | review | other
	Start  time.Time `json:"start"`
	Repeat bool      `json:"repeat,omitempty"`
	// Model is the model a review agent runs on, from its launch or
	// completion result; it becomes the review's when the span closes.
	Model string `json:"model,omitempty"`
	// Gen is the change the span started in: a review started before a
	// commit or user turn reviews that change, even if it ends after.
	Gen int `json:"gen,omitempty"`
}

// pendingRepeat is a repeat review of the current turn whose verdict (did
// anything get edited after it?) waits for the turn to end.
type pendingRepeat struct {
	End     time.Time `json:"end"`
	Seconds float64   `json:"seconds"`
}

// Session is a session's metrics plus the parser state that lets the next
// stop read only the transcript bytes appended since.
type Session struct {
	Metrics
	Offset    int64           `json:"offset"`
	LastTS    time.Time       `json:"last_ts"`
	Open      map[string]span `json:"open,omitempty"`
	Reviewers map[string]bool `json:"reviewers,omitempty"`
	TurnRevs  int             `json:"change_reviews"` // finished reviews of the current change
	Pending   []pendingRepeat `json:"pending,omitempty"`
	LastEdit  time.Time       `json:"last_edit"`
	// LastVerdict and LastReviewEnd are the current change's last review;
	// LastReviewModel the model it ran on, when the transcript names it.
	LastVerdict     string `json:"last_verdict,omitempty"`
	LastReviewModel string `json:"last_review_model,omitempty"`
	// Records counts the user and assistant records read: a transcript with
	// none is not one the parser understands.
	Records int `json:"records,omitempty"`
	// Teammates are named teammates (their messages arrive as teammate
	// messages); Commits are git commit calls whose result is not read yet.
	Teammates map[string]bool `json:"teammates,omitempty"`
	Commits   map[string]bool `json:"commits,omitempty"`
	// Gen counts the changes ended (commits, user turns); CurReviewers are
	// the reviewer teammates spawned in the current one.
	Gen          int             `json:"gen,omitempty"`
	CurReviewers map[string]bool `json:"cur_reviewers,omitempty"`
	// ReviewerModels are the models reviewer teammates were spawned on.
	ReviewerModels map[string]string `json:"reviewer_models,omitempty"`
	ReadOnlyMates  map[string]bool   `json:"readonly_teammates,omitempty"`
	// Root is the repository an edit must be under; Observe and the Stop
	// hook set it. Without it the session's cwd stands in.
	Root          string    `json:"-"`
	LastReviewEnd time.Time `json:"last_review_end,omitzero"`
	Cwd           string    `json:"cwd,omitempty"`
	// Paths resolves cited paths against the repository; Observe sets it.
	Paths *PathIndex `json:"-"`
	// Blocked is the Stop block whose redo runs until the next Stop event.
	Blocked *openBlock `json:"blocked,omitempty"`
	// Incidents are the memory writes and Stop blocks of the bytes this
	// read covered (see Incident).
	Incidents []Incident `json:"-"`
	// Reviewed are the finished review reports of the bytes this read
	// covered, with their findings counted per checklist class.
	Reviewed []ReviewTally `json:"-"`
}

// record is the part of a Claude Code transcript line the parser reads.
type record struct {
	Type          string          `json:"type"`
	Timestamp     time.Time       `json:"timestamp"`
	IsSidechain   bool            `json:"isSidechain"`
	IsMeta        bool            `json:"isMeta"`
	Cwd           string          `json:"cwd"`
	Message       json.RawMessage `json:"message"`
	Attachment    json.RawMessage `json:"attachment"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
}

type block struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	Text      string          `json:"text"`
	IsError   bool            `json:"is_error"`
}

// ReadClaudeTranscript reads the transcript bytes s has not read yet and
// folds them into s. A partly written last line is left for the next
// read. A transcript shorter than s.Offset (rewritten) is read again from
// the start.
func ReadClaudeTranscript(path string, s *Session) error {
	_, err := ReadClaudeTranscriptUntil(path, s, time.Time{})
	return err
}

// ReadClaudeTranscriptUntil is ReadClaudeTranscript that stops at deadline
// (zero means none) after a whole line; it reports whether it reached the
// end, so a caller with a time budget can continue at the next call.
func ReadClaudeTranscriptUntil(path string, s *Session, deadline time.Time) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() < s.Offset {
		*s = Session{Metrics: Metrics{SessionID: s.SessionID}, Paths: s.Paths, Incidents: s.Incidents, Reviewed: s.Reviewed}
	}
	if s.Platform == "" {
		s.Platform = "claude-code"
	}
	if _, err := f.Seek(s.Offset, io.SeekStart); err != nil {
		return false, err
	}
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		if !deadline.IsZero() && time.Now().After(deadline) {
			return false, nil
		}
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		s.Offset += int64(len(line))
		var rec record
		if json.Unmarshal(line, &rec) != nil || rec.IsSidechain {
			continue
		}
		s.fold(rec)
	}
}

func (s *Session) fold(rec record) {
	if rec.Cwd != "" {
		s.Cwd = rec.Cwd
	}
	if !rec.Timestamp.IsZero() {
		if s.Start.IsZero() {
			s.Start = rec.Timestamp
		}
		if !s.LastTS.IsZero() {
			s.addGap(rec.Timestamp.Sub(s.LastTS), rec.Timestamp)
		}
		if rec.Timestamp.After(s.LastTS) {
			s.LastTS = rec.Timestamp
		}
		s.End = s.LastTS
	}
	switch rec.Type {
	case "assistant":
		s.foldAssistant(rec)
	case "user":
		if !rec.IsMeta {
			s.foldUser(rec)
		} else {
			s.foldMeta(rec)
		}
	case "attachment":
		s.foldAttachment(rec)
	}
}

// spanLimit is how long an open span keeps a gap from being idle: a
// background call whose end the transcript never shows must not make a
// night away count as work.
const spanLimit = 2 * time.Hour

// addGap counts the time between two records: as session time when it is
// short or a tool call was running, and as test or review time for each
// kind running through it, so spans that overlap count once.
func (s *Session) addGap(gap time.Duration, now time.Time) {
	if gap <= 0 {
		return
	}
	test, review, busy := false, false, false
	for _, sp := range s.Open {
		if now.Sub(sp.Start) > spanLimit {
			continue
		}
		busy = true
		test = test || sp.Kind == "test"
		review = review || sp.Kind == "review"
	}
	if gap > idleGap && !busy {
		return
	}
	s.ActiveSeconds += gap.Seconds()
	if test {
		s.TestWaitSeconds += gap.Seconds()
	}
	if review {
		s.ReviewSeconds += gap.Seconds()
	}
}

func blocks(msg json.RawMessage) (text string, list []block) {
	var m struct {
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(msg, &m) != nil {
		return "", nil
	}
	if json.Unmarshal(m.Content, &text) == nil {
		return text, nil
	}
	_ = json.Unmarshal(m.Content, &list)
	return "", list
}

func (s *Session) foldAssistant(rec record) {
	_, list := blocks(rec.Message)
	if len(list) > 0 {
		s.Records++
	}
	for _, b := range list {
		if b.Type != "tool_use" {
			continue
		}
		var in toolInput
		_ = json.Unmarshal(b.Input, &in)
		if isEdit(b.Name, in, s.treeRoot()) {
			s.LastEdit = rec.Timestamp
		}
		s.memoryWrite(b.Name, in, rec.Timestamp)
		if b.Name == "Bash" && gitCommit.MatchString(in.Command) {
			// A commit closes a change once its result shows it was made.
			if s.Commits == nil {
				s.Commits = map[string]bool{}
			}
			s.Commits[b.ID] = true
		}
		if b.Name == "Agent" && in.Name != "" && readOnlyAgents[strings.ToLower(in.SubagentType)] {
			if s.ReadOnlyMates == nil {
				s.ReadOnlyMates = map[string]bool{}
			}
			s.ReadOnlyMates[in.Name] = true
		}
		kind := classify(b.Name, in, s.Reviewers, s.Teammates)
		if kind == "" {
			continue
		}
		if kind == "review-msg" {
			if s.CurReviewers == nil {
				s.CurReviewers = map[string]bool{}
			}
			s.CurReviewers[in.To] = true // asked to review the current change
		}
		sp := span{Kind: kind, Start: rec.Timestamp, Gen: s.Gen}
		// A review is a repeat when one of the same change has finished
		// before it started; reviews run side by side are not.
		sp.Repeat = kind == "review" && s.TurnRevs > 0
		if sp.Repeat {
			s.LastVerdict = "" // a new review round: its own verdict
		}
		if s.Open == nil {
			s.Open = map[string]span{}
		}
		s.Open[b.ID] = sp
	}
}

func (s *Session) foldUser(rec record) {
	text, list := blocks(rec.Message)
	if text != "" || len(list) > 0 {
		s.Records++
	}
	if text != "" {
		s.readReports(text, rec.Timestamp)
		if id, ok := notification(text); ok {
			s.closeAs(id, rec.Timestamp, completed(text))
		} else if isPrompt(text) {
			s.newTurn()
		}
		return
	}
	prompt := false
	for _, b := range list {
		switch b.Type {
		case "tool_result":
			s.noteSpanModel(b.ToolUseID, rec.ToolUseResult)
			s.result(b, rec.Timestamp)
		case "text":
			s.readReports(b.Text, rec.Timestamp)
			if id, ok := notification(b.Text); ok {
				s.closeAs(id, rec.Timestamp, completed(b.Text))
			} else if isPrompt(b.Text) {
				prompt = true
			}
		}
	}
	if prompt {
		s.newTurn()
	}
}

// newTurn starts a user turn, which also ends the change under work.
func (s *Session) newTurn() {
	s.endChange()
	s.Turns++
}

// endChange closes the change under work (a user turn or a commit): its
// repeat reviews get their verdict, and its review count resets.
func (s *Session) endChange() {
	for _, p := range s.Pending {
		if !s.LastEdit.After(p.End) {
			s.RepeatReviewsNoFix++
			s.RepeatNoFixSeconds += p.Seconds
		}
	}
	s.Pending = nil
	s.TurnRevs = 0
	s.LastVerdict, s.LastReviewEnd, s.LastReviewModel = "", time.Time{}, ""
	s.Gen++
	s.CurReviewers = nil // a teammate reviewing the ended change does not review the next
}

// treeRoot is the directory an edit must be under to change the work tree:
// the repository root when known, since a cd moves each record's cwd.
func (s *Session) treeRoot() string {
	if s.Root != "" {
		return s.Root
	}
	return s.Cwd
}
