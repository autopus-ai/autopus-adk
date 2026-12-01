package projctx

import (
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// HarvestParams configure a harvest of session incidents.
type HarvestParams struct {
	// Session names the session the incidents came from; a stop-block
	// cause counts once per session.
	Session string
	Local   []string
	Now     time.Time
	// DryRun returns the proposals without recording them.
	DryRun bool
}

// HarvestResult says what a harvest proposed and what it left out, and why.
type HarvestResult struct {
	Proposed RecordResult `json:"proposed"`
	// Skipped counts incidents that are not repository facts, by reason.
	Skipped map[string]int `json:"skipped,omitempty"`
}

func (h *HarvestResult) skip(reason string) {
	if h.Skipped == nil {
		h.Skipped = map[string]int{}
	}
	h.Skipped[reason]++
}

// HarvestIncidents turns a session's memory writes and Stop blocks into
// proposals. Nothing is admitted: a person approves a harvested fact, as
// with any other. No model is asked; the rules are in code.
func (s Store) HarvestIncidents(incidents []harnessfb.Incident, p HarvestParams) (HarvestResult, error) {
	var res HarvestResult
	bySource := map[Source][]Fact{}
	var id *repoIdentity
	for _, in := range incidents {
		var f Fact
		var reason string
		switch in.Kind {
		case harnessfb.IncidentMemory:
			if id == nil {
				id = s.identity()
			}
			f, reason = memoryFact(id, in, p.Local)
		case harnessfb.IncidentStopBlock:
			f, reason = s.blockFact(in, p.Session)
		default:
			reason = "unknown incident"
		}
		if reason != "" {
			res.skip(reason)
			continue
		}
		src := SourceMemory
		if in.Kind == harnessfb.IncidentStopBlock {
			src = SourceStopBlock
		}
		f.Source, f.ObservedAt = src, in.At.UTC()
		if Classify(f, p.Local) == ScopeMachine {
			res.skip("machine-specific")
			continue
		}
		bySource[src] = latestByID(bySource[src], f)
	}
	res.Proposed = RecordResult{Recorded: []Fact{}}
	for _, src := range []Source{SourceMemory, SourceStopBlock} {
		if len(bySource[src]) == 0 {
			continue
		}
		if p.DryRun {
			for _, f := range bySource[src] {
				res.Proposed.Recorded = append(res.Proposed.Recorded, f.Labelled())
			}
			continue
		}
		rec, err := s.Record(bySource[src], src, RecordParams{RunID: p.Session, Local: p.Local, Now: p.Now})
		if err != nil {
			return res, err
		}
		res.Proposed.Recorded = append(res.Proposed.Recorded, rec.Recorded...)
		res.Proposed.Known = append(res.Proposed.Known, rec.Known...)
		res.Proposed.Rejected = append(res.Proposed.Rejected, rec.Rejected...)
	}
	return res, nil
}

// latestByID adds f, replacing an earlier fact with its id: a memory file
// written twice, or one cause blocking twice, is one proposal, as last seen.
func latestByID(facts []Fact, f Fact) []Fact {
	for i := range facts {
		if facts[i].ID == f.ID {
			facts[i] = f
			return facts
		}
	}
	return append(facts, f)
}
