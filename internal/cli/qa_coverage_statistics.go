package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	qarelease "github.com/insajin/autopus-adk/pkg/qa/release"
	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

// Each sample has its own denominator. Never combine a standalone run, the
// release it may belong to and a saved exec suite. A detected defect here is a
// scenario with a failed deterministic expectation, not an infrastructure gap.
type qaStatistics struct {
	Total                  int      `json:"total"`
	Executed               int      `json:"executed"`
	Unexecuted             int      `json:"unexecuted"`
	Failed                 int      `json:"failed"`
	ExecutionPercent       *float64 `json:"execution_percent"`
	DefectDetectionPercent *float64 `json:"defect_detection_percent"`
	ElapsedSeconds         *float64 `json:"elapsed_seconds"`
}

func (s *qaStatistics) count(status string) {
	s.Total++
	switch status {
	case "failed":
		s.Failed++
		s.Executed++
	case "passed":
		s.Executed++
	default:
		s.Unexecuted++
	}
}

func (s *qaStatistics) finish(start, end string) *qaStatistics {
	if s.Total > 0 {
		rate := 100 * float64(s.Executed) / float64(s.Total)
		s.ExecutionPercent = &rate
	}
	if s.Executed > 0 {
		rate := 100 * float64(s.Failed) / float64(s.Executed)
		s.DefectDetectionPercent = &rate
	}
	a, errA := time.Parse(time.RFC3339Nano, start)
	b, errB := time.Parse(time.RFC3339Nano, end)
	if errA == nil && errB == nil && !a.IsZero() && !b.Before(a) {
		seconds := b.Sub(a).Seconds()
		s.ElapsedSeconds = &seconds
	}
	return s
}

func runStatistics(index qarun.Index) *qaStatistics {
	// An adapter and several checks can describe the same journey. Failure
	// prevails over an incomplete result; one successful check cannot mask either.
	outcomes := map[string]string{}
	record := func(id, status string) {
		if id == "" {
			return
		}
		previous, ok := outcomes[id]
		if !ok || status == "failed" || previous == "passed" {
			outcomes[id] = status
		}
	}
	for _, a := range index.AdapterResults {
		record(a.JourneyID, a.Status)
	}
	for _, c := range index.Checks {
		record(c.JourneyID, c.Status)
	}
	for _, g := range index.SetupGaps {
		record(g.JourneyID, "unverified")
	}
	var stats qaStatistics
	for _, status := range outcomes {
		stats.count(status)
	}
	return stats.finish(index.StartedAt, index.EndedAt)
}

func releaseStatistics(index qarelease.Index) *qaStatistics {
	var stats qaStatistics
	for _, lane := range index.LaneRows {
		for _, j := range lane.Journeys {
			stats.count(j.Status)
		}
	}
	// Legacy indexes have no record of which journeys were planned.
	if stats.Total == 0 && index.Verification == "" {
		return nil
	}
	return stats.finish(index.StartedAt, index.EndedAt)
}

// A progress file may contain only the first few cases of a cancelled run.
// Without a complete inventory its denominator is unknown. Non-exec cases
// were never selected by this command, and are not counted as passes.
func execStatistics(dir string, opts qaExecOptions) *qaStatistics {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	var report qaExecReport
	name, schema := opts.state()
	if readQAState(root, name, schema, &report) != nil || !report.Complete {
		return nil
	}
	var stats qaStatistics
	for _, c := range report.Cases {
		stats.count(c.Status)
	}
	return stats.finish(report.StartedAt.Format(time.RFC3339Nano), report.EndedAt.Format(time.RFC3339Nano))
}

func writeQAStats(w io.Writer, source string, stats *qaStatistics) {
	if stats == nil {
		return
	}
	metric := func(v *float64, unit string) string {
		if v == nil {
			return "n/a"
		}
		return fmt.Sprintf("%.2f%s", *v, unit)
	}
	fmt.Fprintf(w, "%s total=%d executed=%d unexecuted=%d failed=%d execution=%s defect_detection=%s elapsed=%s\n", source, stats.Total, stats.Executed, stats.Unexecuted, stats.Failed, metric(stats.ExecutionPercent, "%"), metric(stats.DefectDetectionPercent, "%"), metric(stats.ElapsedSeconds, "s"))
}

func manualInventory(root string) ([]string, error) {
	cases := []string{}
	docs, err := testscenario.LoadDir(root)
	if err != nil {
		return nil, err
	}
	for _, doc := range docs {
		for _, c := range doc.Cases {
			if c.Automation.Type == testscenario.AutomationManual {
				cases = append(cases, doc.Spec+"/"+c.ID)
			}
		}
	}
	return cases, nil
}
