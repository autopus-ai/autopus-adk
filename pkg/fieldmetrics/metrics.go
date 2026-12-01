// Package fieldmetrics counts what the harness's suggestions and blocks
// came to in real sessions: proposals a person approved or rejected, facts
// retired by moving up, capability-debt blocks and those a declaration
// lifted. Events are appended to one log in the git common directory, shared
// by the repository's worktrees and never committed, so counts add up
// across sessions.
package fieldmetrics

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// LogRel is the event log, relative to the git common directory.
const LogRel = "autopus/metrics/events.jsonl"

// Event kinds.
const (
	ContextApproved  = "context-approved"
	ContextRejected  = "context-rejected"
	ContextRetired   = "context-retired" // Detail: the rung it left by
	DebtApproved     = "debt-suggestion-approved"
	DebtRejected     = "debt-suggestion-rejected"
	DebtBlock        = "debt-block"         // Subject: the blocked item
	DebtBlockLifted  = "debt-block-lifted"  // by a declaration: a false positive
	ContextBlock     = "context-block"      // reserved: auto context blocks nothing today
	ContextBlockLift = "context-block-lift" // reserved
)

// maxLogBytes bounds the log; an older half is dropped past it.
const maxLogBytes = 4 << 20

// Event is one counted happening.
type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Subject string    `json:"subject,omitempty"`
	Detail  string    `json:"detail,omitempty"`
}

// Record appends events to the log in gitDir. A failure is returned for
// the caller to ignore: counting never stops the work it counts.
func Record(gitDir string, events ...Event) error {
	if gitDir == "" || len(events) == 0 {
		return nil
	}
	var b bytes.Buffer
	for _, e := range events {
		if e.At.IsZero() {
			e.At = time.Now()
		}
		e.At = e.At.UTC()
		data, err := json.Marshal(e)
		if err != nil {
			return err
		}
		b.Write(append(data, '\n'))
	}
	if err := trim(gitDir); err != nil {
		return err
	}
	return harnessfb.AppendFile(gitDir, LogRel, b.Bytes())
}

// trim keeps the newer half of a log past maxLogBytes.
func trim(gitDir string) error {
	data, err := harnessfb.ReadFile(gitDir, LogRel)
	if err != nil || len(data) <= maxLogBytes {
		return nil
	}
	keep := data[len(data)/2:]
	if i := bytes.IndexByte(keep, '\n'); i >= 0 {
		keep = keep[i+1:]
	}
	return harnessfb.WriteFile(gitDir, LogRel, keep)
}

// Load reads the log; a missing log has no events, and a line that does
// not parse is skipped.
func Load(gitDir string) []Event {
	data, err := harnessfb.ReadFile(gitDir, LogRel)
	if err != nil {
		return nil
	}
	var out []Event
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var e Event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Kind != "" {
			out = append(out, e)
		}
	}
	return out
}

// Rate is a share of a total, unknown when the total is zero.
type Rate struct {
	Num, Den int
}

// Known reports whether the rate has a denominator.
func (r Rate) Known() bool { return r.Den > 0 }

// String is the rate as a percentage, "n/a" without a denominator.
func (r Rate) String() string {
	if !r.Known() {
		return "n/a"
	}
	return strconvPercent(r.Num, r.Den)
}

// MarshalJSON writes a rate as a number, or null without a denominator.
func (r Rate) MarshalJSON() ([]byte, error) {
	if !r.Known() {
		return []byte("null"), nil
	}
	return json.Marshal(float64(r.Num) / float64(r.Den))
}

func strconvPercent(n, d int) string {
	return fmt.Sprintf("%.1f%%", float64(n)*100/float64(d))
}

// Suggestions are a kind of suggestion's decisions.
type Suggestions struct {
	Approved     int  `json:"approved"`
	Rejected     int  `json:"rejected"`
	Pending      int  `json:"pending"`
	ApprovalRate Rate `json:"approval_rate"`
	RejectRate   Rate `json:"rejection_rate"`
}

// Blocks are a kind of block and its false positives.
type Blocks struct {
	Total          int  `json:"total"`
	FalsePositives int  `json:"false_positives"`
	FalseRate      Rate `json:"false_positive_rate"`
}

// Summary is the field metrics since a time.
type Summary struct {
	Since          time.Time      `json:"since,omitzero"`
	Context        Suggestions    `json:"context"`
	Debt           Suggestions    `json:"capability_debt"`
	ContextBlocks  Blocks         `json:"context_blocks"`
	DebtBlocks     Blocks         `json:"capability_debt_blocks"`
	Retired        int            `json:"retired"`
	RetiredByRung  map[string]int `json:"retired_by_rung"`
	EventsRecorded int            `json:"events"`
}

// Summarize counts events at or after since (zero: all); pending counts
// come from the stores, which hold what is waiting now.
func Summarize(events []Event, since time.Time, contextPending, debtPending int) Summary {
	s := Summary{Since: since, RetiredByRung: map[string]int{}}
	for _, e := range events {
		if !since.IsZero() && e.At.Before(since) {
			continue
		}
		s.EventsRecorded++
		switch e.Kind {
		case ContextApproved:
			s.Context.Approved++
		case ContextRejected:
			s.Context.Rejected++
		case ContextRetired:
			s.Retired++
			s.RetiredByRung[e.Detail]++
		case DebtApproved:
			s.Debt.Approved++
		case DebtRejected:
			s.Debt.Rejected++
		case DebtBlock:
			s.DebtBlocks.Total++
		case DebtBlockLifted:
			s.DebtBlocks.FalsePositives++
		case ContextBlock:
			s.ContextBlocks.Total++
		case ContextBlockLift:
			s.ContextBlocks.FalsePositives++
		}
	}
	s.Context.Pending, s.Debt.Pending = contextPending, debtPending
	for _, g := range []*Suggestions{&s.Context, &s.Debt} {
		decided := g.Approved + g.Rejected
		g.ApprovalRate, g.RejectRate = Rate{g.Approved, decided}, Rate{g.Rejected, decided}
	}
	for _, b := range []*Blocks{&s.ContextBlocks, &s.DebtBlocks} {
		b.FalseRate = Rate{b.FalsePositives, b.Total}
	}
	return s
}

// gitPath joins a path under the log's directory, for sibling state files.
func gitPath(name string) string { return path.Join(path.Dir(LogRel), name) }
