package projctx

import (
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RecordResult says what Record did with each proposal.
type RecordResult struct {
	Recorded []Fact `json:"recorded"`
	// Known are proposals already approved with the same claim.
	Known []string `json:"known,omitempty"`
	// Rejected are proposals a person rejected before; they stay out.
	Rejected []string `json:"rejected,omitempty"`
	// Dropped are earlier proposals of the same source that the new run
	// no longer finds.
	Dropped []string `json:"dropped,omitempty"`
}

// Record keeps proposals for a later decision; nothing under FactsDir
// changes. Each fact's scope is decided here by Classify, not by the
// detector. With prune, earlier pending proposals of the same source that
// this run did not find again are dropped: they are no longer true.
func (s Store) Record(facts []Fact, source Source, prune bool, home string) (RecordResult, error) {
	var res RecordResult
	approved, err := s.Approved()
	if err != nil {
		return res, err
	}
	machine, _ := s.Machine()
	kept := map[string]string{}
	for _, f := range append(approved, machine...) {
		kept[f.ID] = f.Claim
	}
	seen := map[string]bool{}
	for _, f := range facts {
		f.Scope = Classify(f, home)
		f.Source = source
		seen[f.ID] = true
		switch {
		case kept[f.ID] == f.Claim:
			res.Known = append(res.Known, f.ID)
		case s.rejected(f.ID):
			res.Rejected = append(res.Rejected, f.ID)
		default:
			if err := s.savePending(f); err != nil {
				return res, err
			}
			res.Recorded = append(res.Recorded, f)
		}
	}
	if prune {
		pending, err := s.Pending()
		if err != nil {
			return res, err
		}
		for _, p := range pending {
			if p.Source == source && !seen[p.ID] {
				if err := s.dropPending(p.ID); err != nil {
					return res, err
				}
				res.Dropped = append(res.Dropped, p.ID)
			}
		}
	}
	return res, nil
}

// DecideResult is what Approve or Reject did.
type DecideResult struct {
	Fact  Fact   `json:"fact"`
	Where string `json:"where"` // the file written or removed
	// Machine marks a fact kept on this machine only.
	Machine bool `json:"machine,omitempty"`
}

// Approve admits a pending proposal. A repository fact becomes one file
// under FactsDir and a line in the index; a machine fact goes to the
// machine-local store and never into FactsDir. by is AdmittedByPerson or
// AdmittedByCheck.
func (s Store) Approve(id, by string, now time.Time) (DecideResult, error) {
	f, where, err := s.Find(id)
	if err != nil {
		return DecideResult{}, err
	}
	if where != "pending" {
		return DecideResult{Fact: f}, fmt.Errorf("%s는 이미 들어가 있습니다 (%s)", id, where)
	}
	f.Admitted, f.CheckFailed = by, ""
	if f.ObservedAt.IsZero() {
		f.ObservedAt = now
	}
	data, err := f.Marshal()
	if err != nil {
		return DecideResult{}, err
	}
	d := DecideResult{Fact: f, Machine: f.Scope == ScopeMachine}
	if d.Machine {
		d.Where = path.Join(s.Git, machineDir, id+".md")
		err = harnessfb.WriteFile(s.Git, path.Join(machineDir, id+".md"), data)
	} else {
		d.Where = path.Join(FactsDir, id+".md")
		if err = harnessfb.WriteFile(s.Root, d.Where, data); err == nil {
			err = s.WriteIndex()
		}
	}
	if err != nil {
		return d, err
	}
	if err := s.dropPending(id); err != nil {
		return d, err
	}
	return d, s.SyncRules()
}

// Reject closes a pending proposal so later runs do not propose it again,
// or takes an admitted fact back out (its file and index line go).
func (s Store) Reject(id string, now time.Time) (DecideResult, error) {
	f, where, err := s.Find(id)
	if err != nil {
		return DecideResult{}, err
	}
	d := DecideResult{Fact: f, Machine: where == "machine"}
	switch where {
	case "pending":
		if err := harnessfb.WriteFile(s.Git, path.Join(rejectedDir, id), []byte(now.UTC().Format(time.RFC3339)+"\n")); err != nil {
			return d, err
		}
		return d, s.dropPending(id)
	case "machine":
		d.Where = path.Join(s.Git, machineDir, id+".md")
		err = harnessfb.RemoveFile(s.Git, path.Join(machineDir, id+".md"))
	default:
		d.Where = path.Join(FactsDir, id+".md")
		if err = harnessfb.RemoveFile(s.Root, d.Where); err == nil {
			err = s.WriteIndex()
		}
	}
	if err != nil {
		return d, err
	}
	return d, s.SyncRules()
}

const indexHeader = `# Project context

Facts about this repository that change what an agent does, written by ` + "`auto context`" + `.
Each line points at the fact's file, which holds its evidence and its check; read it when your
change touches what the line names. Change facts with ` + "`auto context approve|reject`" + `, not here.

`

// WriteIndex rewrites the index from the fact files, one line per fact;
// with no facts the index is removed.
func (s Store) WriteIndex() error {
	facts, err := s.Approved()
	if err != nil {
		return err
	}
	if len(facts) == 0 {
		return harnessfb.RemoveFile(s.Root, IndexFile)
	}
	return harnessfb.WriteFile(s.Root, IndexFile, []byte(indexHeader+indexLines(facts, "")))
}

// indexLines renders one line per fact; prefix is prepended to the link.
func indexLines(facts []Fact, prefix string) string {
	var b strings.Builder
	for _, f := range facts {
		fmt.Fprintf(&b, "- [%s](%s%s.md): %s\n", f.ID, prefix, f.ID, oneLine(f.Claim))
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Home is the home directory Classify compares evidence with, or "".
func Home() string {
	h, _ := os.UserHomeDir()
	return h
}
