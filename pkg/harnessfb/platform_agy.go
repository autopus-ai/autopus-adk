package harnessfb

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"time"
)

// FeedbackPlatform shares a metrics key across native and ADK provider aliases.
func FeedbackPlatform(name string) string {
	switch name {
	case "gemini", "antigravity-cli":
		return "agy"
	default:
		return name
	}
}

// The terminal result includes all steps. Keep conversation identifiers only
// in this process, and ignore the response body, tool data and step deltas.
type agyFinal struct {
	Conversation string  `json:"conversation_id"`
	Status       string  `json:"status"`
	Seconds      float64 `json:"duration_seconds"`
	Turns        int     `json:"num_turns"`
	Usage        struct {
		Total *int64 `json:"total_tokens"`
	} `json:"usage"`
}

func (s *Session) agyExport(ctx context.Context, src io.Reader, end time.Time) error {
	decoder := json.NewDecoder(src)
	type terminalKey struct {
		id       string
		turns    int
		duration float64
		tokens   int64
		status   string
	}
	seen := map[terminalKey]bool{}
	complete := true
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var frame struct {
			Event  string    `json:"event"`
			Result *agyFinal `json:"result"`
			agyFinal
		}
		err := decoder.Decode(&frame)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errors.New("invalid agy JSON transcript")
		}
		final := &frame.agyFinal
		switch frame.Event {
		case "result":
			final = frame.Result
		case "":
		default:
			continue
		}
		if final == nil || final.Status == "" || final.Turns < 0 || final.Turns > math.MaxInt-s.Turns ||
			final.Seconds < 0 || s.ActiveSeconds+final.Seconds >= float64(math.MaxInt64)/float64(time.Second) {
			return errors.New("invalid agy terminal result")
		}
		// A resumed turn retains the conversation ID. Compare only the
		// terminal measurements so a repeated result adds no second charge.
		key := terminalKey{final.Conversation, final.Turns, final.Seconds, -1, final.Status}
		if total := final.Usage.Total; total != nil {
			if *total < 0 {
				return errors.New("negative agy usage")
			}
			key.tokens = *total
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		s.Records++
		s.ActiveSeconds += final.Seconds
		s.Turns += final.Turns
		if total := final.Usage.Total; total != nil {
			if s.Tokens != nil && *total > math.MaxInt64-*s.Tokens {
				return errors.New("invalid agy usage")
			}
			s.addTokens(*total)
		} else {
			complete = false
		}
	}
	if !complete {
		s.Tokens = nil
	}
	// agy print exports have durations but no absolute timestamps. Anchor the
	// observation at the file's mtime so importing it twice never shifts the window.
	s.End = end.UTC()
	s.Start = s.End.Add(-time.Duration(s.ActiveSeconds * float64(time.Second)))
	return nil
}
