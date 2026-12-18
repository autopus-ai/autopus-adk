package harnessfb

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/filelock"
)

// ObservePlatform folds native rollouts into the same bounded metrics used by
// Detect. Only counters and pending tool IDs are retained, never tool bodies.
func ObservePlatform(ctx context.Context, root, id, transcript, platform string) (Session, error) {
	if platform == "claude-code" {
		return Observe(ctx, root, id, transcript)
	}
	platform = FeedbackPlatform(platform)
	if platform != "codex" && platform != "omp" && platform != "opencode" && platform != "agy" {
		return Session{}, errors.New("unsupported feedback platform")
	}
	if id == "" || len(id) > 160 || unsafeID.MatchString(id) {
		return Session{}, errors.New("invalid session ID")
	}
	key := platform + "-" + id
	rel := sessionRel(key)
	if err := prepareDir(root, SessionsDir); err != nil {
		return Session{}, err
	}
	lock, err := filelock.Acquire(ctx, filepath.Join(root, rel)+".lock", 0)
	if errors.Is(err, filelock.ErrTimeout) {
		return Session{}, ErrBusy
	}
	if err != nil {
		return Session{}, err
	}
	defer func() { _ = lock.Unlock() }()
	info, err := os.Lstat(transcript)
	if err != nil || !info.Mode().IsRegular() {
		return Session{}, errors.New("expected regular session transcript")
	}
	f, err := os.Open(transcript)
	if err != nil {
		return Session{}, err
	}
	defer f.Close()
	s := Session{Metrics: Metrics{SessionID: key, Platform: platform}}
	if data, err := readFile(root, rel); err == nil {
		var prior Session
		if json.Unmarshal(data, &prior) != nil || prior.SessionID != key || prior.Platform != platform {
			return Session{}, errors.New("session record ownership mismatch")
		}
		if platform != "opencode" && platform != "agy" && prior.Offset <= info.Size() {
			s = prior
		}
	} else if !os.IsNotExist(err) && !errors.Is(err, os.ErrNotExist) {
		return Session{}, err
	}
	switch platform {
	case "agy":
		err = s.agyExport(ctx, f, info.ModTime())
	case "opencode":
		err = s.openCodeExport(f)
	default:
		err = s.rollout(ctx, f)
	}
	if err != nil {
		return Session{}, err
	}
	if s.Records == 0 || s.End.IsZero() {
		return Session{}, errors.New("no supported timestamped session records")
	}
	data, err := json.Marshal(s)
	if err != nil {
		return Session{}, err
	}
	return s, WritePrivateFile(root, rel, data)
}

type toolArgs struct {
	Cmd          string
	Command      string
	AgentType    string `json:"agent_type"`
	SubagentType string `json:"subagent_type"`
}

func (s *Session) beginTool(id, name string, args toolArgs, at time.Time) {
	if id == "" || len(id) > 180 || len(s.Open) > 2048 {
		return
	}
	if s.Open == nil {
		s.Open = map[string]span{}
	}
	var kind string
	switch name {
	case "exec_command", "functions.exec_command", "bash", "shell", "shell_command":
		kind = "bash"
		if testCommand.MatchString(args.Cmd + " " + args.Command) {
			kind = "test"
		}
	case "spawn_agent", "collaboration.spawn_agent", "task":
		if reviewAgent.MatchString(args.AgentType) || reviewAgent.MatchString(args.SubagentType) {
			kind = "review"
		}
	}
	if kind != "" {
		s.Open[id] = span{Start: at, Kind: kind, Gen: s.Gen}
	}
}

type rolloutEvent struct {
	Type      string
	Timestamp time.Time
	Payload   struct {
		Type, Role, Name, Arguments string
		ID                          string `json:"call_id"`
		Author                      string
		Content                     json.RawMessage
		Output                      json.RawMessage
		Info                        struct {
			Total struct {
				Tokens *int64 `json:"total_tokens"`
			} `json:"total_token_usage"`
		}
	}
	Message struct {
		Role, ToolCallID string
		IsError          bool
		Content          json.RawMessage
		Usage            struct{ TotalTokens *int64 }
	}
}

func (s *Session) rollout(ctx context.Context, f *os.File) error {
	if _, err := f.Seek(s.Offset, io.SeekStart); err != nil {
		return err
	}
	reader := bufio.NewReaderSize(f, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		line, err := reader.ReadBytes('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		s.Offset += int64(len(line))
		var r rolloutEvent
		if json.Unmarshal(line, &r) != nil || r.Timestamp.IsZero() {
			continue
		}
		if s.Platform == "codex" {
			if r.Type == "event_msg" && r.Payload.Type == "token_count" && r.Payload.Info.Total.Tokens != nil {
				s.Tokens = r.Payload.Info.Total.Tokens
			}
			if r.Type != "response_item" {
				continue
			}
			s.codexItem(r)
		} else if r.Type == "message" {
			s.ompMessage(r)
		}
	}
}

func (s *Session) codexItem(r rolloutEvent) {
	p := r.Payload
	s.fold(record{Timestamp: r.Timestamp})
	switch p.Type {
	case "message":
		if p.Role == "user" {
			s.newTurn()
		}
	case "function_call", "custom_tool_call":
		var args toolArgs
		_ = json.Unmarshal([]byte(p.Arguments), &args)
		s.beginTool(p.ID, p.Name, args, r.Timestamp)
	case "function_call_output", "custom_tool_call_output":
		if !s.codexDispatch(p.ID, p.Output) {
			s.result(block{ToolUseID: p.ID, Content: p.Output}, r.Timestamp)
		}
	case "agent_message":
		s.codexReport(p.Author, p.Content, r.Timestamp)
	default:
		return
	}
	s.Records++
}

func (s *Session) ompMessage(r rolloutEvent) {
	m := r.Message
	s.fold(record{Timestamp: r.Timestamp})
	switch m.Role {
	case "user":
		s.newTurn()
	case "assistant":
		var parts []struct {
			Type, Name, ID string
			Arguments      toolArgs
		}
		_ = json.Unmarshal(m.Content, &parts)
		for _, part := range parts {
			if part.Type == "toolCall" {
				s.beginTool(part.ID, part.Name, part.Arguments, r.Timestamp)
			}
		}
		if m.Usage.TotalTokens != nil {
			s.addTokens(*m.Usage.TotalTokens)
		}
	case "toolResult":
		s.result(block{ToolUseID: m.ToolCallID, Content: m.Content, IsError: m.IsError}, r.Timestamp)
	default:
		return
	}
	s.Records++
}

func (s *Session) addTokens(n int64) {
	if n < 0 {
		return
	}
	if s.Tokens == nil {
		s.Tokens = new(int64)
	}
	*s.Tokens += n
}

type exportedMessage struct {
	Info struct {
		Role   string
		Time   struct{ Created, Completed int64 }
		Tokens struct{ Total *int64 }
		Cost   *float64
	}
	Parts []struct {
		Type, Tool string
		State      struct {
			Status string
			Input  toolArgs
			Output json.RawMessage
			Time   struct{ Start, End int64 }
		}
	}
}

func (s *Session) openCodeExport(f *os.File) error {
	var doc struct{ Messages []exportedMessage }
	if err := json.NewDecoder(f).Decode(&doc); err != nil {
		return err
	}
	for _, m := range doc.Messages {
		if m.Info.Time.Created <= 0 {
			continue
		}
		s.fold(record{Timestamp: time.UnixMilli(m.Info.Time.Created)})
		s.Records++
		if m.Info.Role == "user" {
			s.newTurn()
		}
		if m.Info.Tokens.Total != nil {
			s.addTokens(*m.Info.Tokens.Total)
		}
		if m.Info.Cost != nil && *m.Info.Cost >= 0 {
			if s.ReportedCostUSD == nil {
				s.ReportedCostUSD = new(float64)
			}
			*s.ReportedCostUSD += *m.Info.Cost
		}
		for _, part := range m.Parts {
			state := part.State
			if part.Type != "tool" || state.Time.Start <= 0 || state.Time.End < state.Time.Start {
				continue
			}
			start, end := time.UnixMilli(state.Time.Start), time.UnixMilli(state.Time.End)
			s.fold(record{Timestamp: start})
			s.beginTool("current", strings.ToLower(part.Tool), state.Input, start)
			s.fold(record{Timestamp: end})
			if s.Open["current"].Kind == "review" {
				s.result(block{ToolUseID: "current", Content: state.Output, IsError: state.Status != "completed"}, end)
			} else {
				s.closeAs("current", end, state.Status == "completed")
			}
		}
		if m.Info.Time.Completed > 0 {
			s.fold(record{Timestamp: time.UnixMilli(m.Info.Time.Completed)})
		}
	}
	return nil
}
