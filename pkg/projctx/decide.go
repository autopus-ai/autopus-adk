package projctx

import (
	"fmt"
	"path"
	"slices"
	"time"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RecordParams say how a run's proposals are kept.
type RecordParams struct {
	// Prune drops this work tree's earlier proposals of the same source
	// that the run no longer finds (scan: they are no longer true).
	Prune bool
	// RunID names a probe run. A pending probe proposal that a second,
	// separate run observes again is admitted without a person.
	RunID string
	// Local are the machine's own paths Classify looks for (MachinePaths).
	Local []string
	Now   time.Time
}

// RecordResult says what Record did with each proposal.
type RecordResult struct {
	Recorded []Fact `json:"recorded"`
	// Admitted are proposals a separate probe run observed again.
	Admitted []DecideResult `json:"admitted,omitempty"`
	// Known are facts already admitted under the same id.
	Known []string `json:"known,omitempty"`
	// Rejected are proposals a person rejected before; they stay out.
	Rejected []string `json:"rejected,omitempty"`
	// Dropped are this work tree's earlier proposals of the same source
	// that the run no longer finds.
	Dropped []string `json:"dropped,omitempty"`
	// Warnings are problems after the state changed (a rule file that
	// could not be refreshed); the change itself stands.
	Warnings []string `json:"warnings,omitempty"`
}

// Record keeps proposals for a later decision; nothing under FactsDir
// changes unless a probe proposal is re-observed by a separate run. Each
// fact's scope is decided here by Classify, not by the detector.
func (s Store) Record(facts []Fact, source Source, opt RecordParams) (RecordResult, error) {
	res := RecordResult{Recorded: []Fact{}}
	approved, err := s.Approved()
	if err != nil {
		return res, err
	}
	machine, _ := s.Machine()
	pending, err := s.Pending()
	if err != nil {
		return res, err
	}
	kept := map[string]bool{}
	for _, f := range append(approved, machine...) {
		kept[f.ID] = true
	}
	earlier := map[string]Fact{}
	for _, p := range pending {
		earlier[p.ID] = p
	}
	seen := map[string]bool{}
	for _, f := range facts {
		f.Scope, f.Source, f.Worktree = Classify(f, opt.Local), source, s.Root
		f = f.Labelled()
		seen[f.ID] = true
		switch {
		case kept[f.ID]:
			res.Known = append(res.Known, f.ID)
			continue
		case s.rejected(f.ID):
			res.Rejected = append(res.Rejected, f.ID)
			continue
		}
		if opt.RunID != "" {
			f.Runs = append(slices.Clone(earlier[f.ID].Runs), opt.RunID)
			f.Runs = slices.Compact(slices.Sorted(slices.Values(f.Runs)))
		}
		if err := s.savePending(f); err != nil {
			return res, err
		}
		if source == SourceProbe && len(f.Runs) >= 2 {
			d, err := s.Approve(f.ID, AdmittedByProbe, opt.Now)
			if err != nil {
				return res, err
			}
			res.Admitted = append(res.Admitted, d)
			res.Warnings = append(res.Warnings, d.Warnings...)
			continue
		}
		res.Recorded = append(res.Recorded, f)
	}
	if opt.Prune {
		for _, p := range pending {
			if p.Source == source && p.Worktree == s.Root && !seen[p.ID] {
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
	// Warnings are problems after the decision took effect.
	Warnings []string `json:"warnings,omitempty"`
}

// Approve admits a pending proposal. A repository fact becomes one file
// under FactsDir and a line in the index; a machine fact goes to the
// machine-local store and never into FactsDir. by says why (AdmittedBy*).
// A file already at the fact's path that is not this fact, or an index a
// person wrote, is refused rather than replaced.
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
		if err = s.writable(d.Where, id); err == nil {
			err = s.indexWritable()
		}
		if err == nil {
			err = harnessfb.WriteFile(s.Root, d.Where, data)
		}
		if err == nil {
			err = s.WriteIndex()
		}
	}
	if err != nil {
		return d, err
	}
	if err := s.dropPending(id); err != nil {
		return d, err
	}
	_ = fieldmetrics.Record(s.Git, fieldmetrics.Event{At: now, Kind: fieldmetrics.ContextApproved, Subject: id, Detail: by})
	return d.warn(s.SyncRules()), nil
}

// Reject closes a pending proposal, or takes an admitted fact back out
// (its file and index line go). Either way a rejection is recorded, so no
// later scan, probe or check brings the fact back without a person.
func (s Store) Reject(id string, now time.Time) (DecideResult, error) {
	f, where, err := s.Find(id)
	if err != nil {
		return DecideResult{}, err
	}
	d := DecideResult{Fact: f, Machine: where == "machine"}
	if where == "repo" {
		if err := s.indexWritable(); err != nil {
			return d, err
		}
	}
	if err := harnessfb.WriteFile(s.Git, path.Join(rejectedDir, id), []byte(now.UTC().Format(time.RFC3339)+"\n")); err != nil {
		return d, err
	}
	switch where {
	case "pending":
		_ = fieldmetrics.Record(s.Git, fieldmetrics.Event{At: now, Kind: fieldmetrics.ContextRejected, Subject: id})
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
	return d.warn(s.SyncRules()), nil
}

func (d DecideResult) warn(err error) DecideResult {
	if err != nil {
		d.Warnings = append(d.Warnings, "규칙 파일을 갱신하지 못했습니다: "+err.Error())
	}
	return d
}

// writable refuses a fact path that holds something other than the fact
// id: a note a person keeps there, or a draft.
func (s Store) writable(rel, id string) error {
	data, err := harnessfb.ReadFile(s.Root, rel)
	if err != nil {
		return nil // absent (or unreadable: the write reports it)
	}
	if f, err := ParseFact(data); err == nil && f.ID == id {
		return nil
	}
	return fmt.Errorf("%s에 사실 %s가 아닌 파일이 있어 덮어쓰지 않습니다; 옮긴 뒤 다시 승인하세요", rel, id)
}
