// Package fieldmetrics counts what the harness's suggestions and blocks
// came to in real sessions: proposals a person approved or rejected, and
// capability-debt blocks and those a declaration lifted. Events are appended
// to one log in the git common directory, shared by the repository's
// worktrees and never committed, so counts add up across sessions. Retired
// facts are counted from auto context's own ledger, which already keeps them.
package fieldmetrics

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// LogRel is the event log, relative to the git common directory.
const LogRel = "autopus/metrics/events.jsonl"

// Event kinds.
const (
	ContextApproved = "context-approved"
	ContextRejected = "context-rejected"
	DebtApproved    = "debt-suggestion-approved"
	DebtRejected    = "debt-suggestion-rejected"
	DebtBlock       = "debt-block"        // Subject: the blocked item
	DebtBlockLifted = "debt-block-lifted" // by a declaration: a false positive
	ReviewFindings  = "review-findings"   // Subject: the verdict; Count and Classes: its findings
	TestGateBlock   = "test-gate-block"   // a test run refused as a repeat; Subject: the tool
	TestGateReason  = "test-gate-reason"  // one let through; Detail: the reason given
	TestFlake       = "test-flake"        // Subject: the test; Commit: where it failed and passed
)

// maxLogBytes bounds the log; an older half is dropped past it.
var maxLogBytes int64 = 4 << 20

// lockWait bounds the wait for another writer of the log.
const lockWait = 5 * time.Second

// Event is one counted happening.
type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Subject string    `json:"subject,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	// Key names one observation: an event recorded again under the same
	// key (the same review report read twice, the same CI attempt scanned
	// twice) is counted once.
	Key     string         `json:"key,omitempty"`
	Count   int            `json:"count,omitempty"`
	Classes map[string]int `json:"classes,omitempty"`
	Labels  []string       `json:"labels,omitempty"`
	Commit  string         `json:"commit,omitempty"`
	Seconds float64        `json:"seconds,omitempty"`
	Source  string         `json:"source,omitempty"`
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
	// The lock serializes trim and append across processes; the log itself
	// is written through the safe helpers, which refuse links.
	lock, err := filelock.Acquire(context.Background(), filepath.Join(gitDir, filepath.FromSlash(gitPath("events.lock"))), lockWait)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Unlock() }()
	if err := trim(gitDir); err != nil {
		return err
	}
	return harnessfb.AppendFile(gitDir, LogRel, b.Bytes())
}

// trim keeps the newer half of a log past maxLogBytes; the caller holds
// the lock, so no append lands between the read and the rewrite.
func trim(gitDir string) error {
	if info, err := os.Lstat(filepath.Join(gitDir, filepath.FromSlash(LogRel))); err != nil || info.Size() <= maxLogBytes {
		return nil
	}
	data, err := harnessfb.ReadFile(gitDir, LogRel)
	if err != nil {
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

// Summary is the field metrics since a time. Retired and RetiredByRung are
// filled by the caller from auto context's ledger.
type Summary struct {
	Since          time.Time      `json:"since,omitzero"`
	Context        Suggestions    `json:"context"`
	Debt           Suggestions    `json:"capability_debt"`
	DebtBlocks     Blocks         `json:"capability_debt_blocks"`
	Retired        int            `json:"retired"`
	RetiredByRung  map[string]int `json:"retired_by_rung"`
	EventsRecorded int            `json:"events"`
	Reviews        ReviewSummary  `json:"reviews"`
	Flakes         []Flake        `json:"flakes"`
	UX             UXSummary      `json:"ux"`
	TestGate       TestGateCounts `json:"test_gate"`
}

// TestGateCounts is how often the test gate refused a run, and how often a
// reason let one through.
type TestGateCounts struct {
	Refused    int `json:"refused"`
	WithReason int `json:"with_reason"`
}

// Summarize counts events at or after since (zero: all); pending counts
// come from the stores, which hold what is waiting now.
func Summarize(events []Event, since time.Time, contextPending, debtPending int) Summary {
	s := Summary{Since: since, RetiredByRung: map[string]int{}}
	// A role is decided once: the same decision seen again from another
	// work tree or after a merge is not another one; the last one counts.
	decided := map[string]string{}
	for _, e := range events {
		if (e.Kind == DebtApproved || e.Kind == DebtRejected) && (since.IsZero() || !e.At.Before(since)) {
			decided[e.Subject] = e.Kind
		}
	}
	for _, kind := range decided {
		if kind == DebtApproved {
			s.Debt.Approved++
		} else {
			s.Debt.Rejected++
		}
	}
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
		case DebtBlock:
			s.DebtBlocks.Total++
		case DebtBlockLifted:
			s.DebtBlocks.FalsePositives++
		case TestGateBlock:
			s.TestGate.Refused++
		case TestGateReason:
			s.TestGate.WithReason++
		}
	}
	s.Context.Pending, s.Debt.Pending = contextPending, debtPending
	for _, g := range []*Suggestions{&s.Context, &s.Debt} {
		decided := g.Approved + g.Rejected
		g.ApprovalRate, g.RejectRate = Rate{g.Approved, decided}, Rate{g.Rejected, decided}
	}
	s.DebtBlocks.FalseRate = Rate{s.DebtBlocks.FalsePositives, s.DebtBlocks.Total}
	s.Reviews = SummarizeReviews(events, since)
	s.Flakes = Flakes(events, since, MinFlakes)
	s.UX = SummarizeUX(events, since)
	return s
}

// gitPath joins a path under the log's directory, for sibling state files.
func gitPath(name string) string { return path.Join(path.Dir(LogRel), name) }
