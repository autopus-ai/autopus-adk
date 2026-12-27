package release

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/qa/evidence"
	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

const (
	Verified   = "passed"
	Failed     = "failed"
	Unverified = "unverified"
)

// JourneyResult names one target within its lane. Only an executed oracle can
// yield a failure. Missing, skipped and blocked results are unverified.
type JourneyResult struct {
	ID       string `json:"journey_id"`
	Required bool   `json:"required"`
	Status   string `json:"status"`
}

// Preserve required references even if somebody removes the corresponding pack.
// Requiring a deferred journey cannot grant permission to execute that lane.
func requiredJourneys(policy ProfilePolicy, packs []JourneyPackRow, pins []string) ([]string, error) {
	var required []string
	seen := map[string]bool{}
	for _, pack := range packs {
		ref := pack.Lane + "/" + pack.JourneyID
		if seen[ref] {
			return nil, fmt.Errorf("duplicate release journey in %s", pack.Lane)
		}
		seen[ref] = true
		if lanePolicy(policy, pack.Lane) == LanePolicyMust {
			required = append(required, ref)
		}
	}
	for _, ref := range pins {
		lane, id, ok := strings.Cut(ref, "/")
		if !ok || !slices.Contains(ReleaseLanes(), lane) || id == "" || id == "." || id == ".." || qarun.SourceRefSegment(id) != id {
			return nil, fmt.Errorf("--require-journey needs a release lane and journey ID (for example fast/login)")
		}
		if !slices.Contains(required, ref) {
			required = append(required, ref)
		}
	}
	return required, nil
}

// ObservedJourneys checks the manifests and deterministic results of this
// invocation. A lane warning may hide one skipped adapter among passing ones.
func ObservedJourneys(root string, result qarun.Result) []JourneyResult {
	var observed []JourneyResult
	for _, a := range result.AdapterResults {
		j := JourneyResult{ID: a.JourneyID, Status: Unverified}
		passed, other := false, false
		for _, check := range result.Checks {
			if check.JourneyID != a.JourneyID {
				continue
			}
			switch check.Status {
			case "passed":
				passed = true
			case "failed":
				j.Status = Failed
			default:
				other = true
			}
		}
		if j.Status != Failed && passed && !other && a.Status == "passed" && a.SetupGap == nil && hasPassingManifest(root, result, a) {
			j.Status = Verified
		}
		observed = append(observed, j)
	}
	return observed
}

func hasPassingManifest(root string, result qarun.Result, a qarun.AdapterResult) bool {
	path := a.QAMESHManifestPath
	if result.DryRun || result.RunID == "" || filepath.Base(filepath.Dir(result.RunIndexPath)) != result.RunID || !slices.Contains(result.ManifestPaths, path) || filepath.Dir(filepath.Dir(path)) != filepath.Dir(result.RunIndexPath) {
		return false
	}
	file, err := adapter.SafeWorkspacePath(root, path)
	if err != nil {
		return false
	}
	m, err := evidence.LoadManifest(file)
	if err != nil || m.Status != Verified || m.Lane != result.Lane || m.Runner.Name != a.Adapter || m.Validate() != nil {
		return false
	}
	// Desktop manifests deliberately replace project IDs with harness provenance.
	if a.Adapter == evidence.DesktopObservationScenarioRef() {
		return m.ScenarioRef == evidence.DesktopObservationScenarioRef()
	}
	return m.ScenarioRef == a.JourneyID
}

func checkJourneys(plan Plan, row *LaneRow, observed []JourneyResult) {
	var ids []string
	for _, pack := range plan.JourneyPacks {
		if pack.Lane == row.Lane && row.LanePolicy != LanePolicyDeferred {
			ids = append(ids, pack.JourneyID)
		}
	}
	for _, ref := range plan.RequiredJourneys {
		if id, ok := strings.CutPrefix(ref, row.Lane+"/"); ok && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		j := JourneyResult{ID: id, Required: slices.Contains(plan.RequiredJourneys, row.Lane+"/"+id), Status: Unverified}
		for _, o := range observed {
			if o.ID == id && (o.Status == Verified || o.Status == Failed) {
				j.Status = o.Status
			}
		}
		if row.Status == LaneStatusFailed && row.FailedJourneyID == id {
			j.Status = Failed
		}
		row.Journeys = append(row.Journeys, j)
		if !j.Required || j.Status == Verified || row.Status == LaneStatusSkipped {
			continue
		}
		switch {
		case row.LanePolicy != LanePolicyMust:
			// An explicit pin makes this journey blocking without authorizing
			// execution of any deferred lane.
			row.Status = LaneStatusBlocked
			row.Severity = SeverityCritical
		case j.Status == Failed:
			row.Status = LaneStatusFailed
		case row.Status != LaneStatusFailed && row.Status != LaneStatusSetupGap:
			row.Status = LaneStatusBlocked
		}
		if len(row.Blockers) == 0 && row.FailedJourneyID == "" {
			row.Blockers = append(row.Blockers, Blocker{Lane: row.Lane, Reason: "journey_" + j.Status + ":" + id})
		}
	}
}

func verifyRelease(index *Index, checkExec func() (string, error)) {
	index.Status = AggregateGateStatus(index.LaneRows)
	if checkExec != nil {
		status, err := checkExec()
		index.ExecVerification = status
		if err != nil && status != Failed {
			index.ExecVerification = Unverified
		}
		switch index.ExecVerification {
		case Verified, "not_applicable":
		default:
			if index.ExecVerification != Failed {
				index.ExecVerification = Unverified
			}
			index.Status = GateStatusBlocked
			reason := "qa_exec_" + index.ExecVerification
			if err != nil && status == Failed {
				reason += ": " + err.Error()
			}
			index.Blockers = append(index.Blockers, Blocker{Reason: reason + ": run auto qa exec --all"})
		}
	}
	index.Verification = Verified
	if index.Status != GateStatusBlocked {
		return
	}
	index.Verification = Unverified
	if index.ExecVerification == Failed {
		index.Verification = Failed
	}
	for _, row := range index.LaneRows {
		if row.LaneVerdict != LaneVerdictBlock {
			continue
		}
		if row.Status == LaneStatusFailed {
			index.Verification = Failed
		}
		for _, j := range row.Journeys {
			if j.Status == Failed {
				index.Verification = Failed
			}
		}
	}
}
