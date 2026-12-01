package projctx

import (
	"sort"
	"strings"
	"time"
)

// Detector finds one kind of fact in a repository. A new language or CI
// system is supported by adding a detector to Detectors.
type Detector struct {
	ID string
	// NeedsCI marks a detector that compares CI with the local
	// verification; it does not run when no CI configuration is read.
	NeedsCI bool
	Detect  func(*Repo) []Fact
}

// Detectors are scan's detectors, in the order they run.
var Detectors = []Detector{
	{ID: "ci-go-test", NeedsCI: true, Detect: detectGoTestFlags},
	{ID: "ci-test-env", NeedsCI: true, Detect: detectTestEnv},
	{ID: "ci-lint", NeedsCI: true, Detect: detectLinters},
	{ID: "ci-artifact", NeedsCI: true, Detect: detectCrossRunArtifacts},
	{ID: "ci-secret-scan", NeedsCI: true, Detect: detectGitleaksFingerprints},
	{ID: "sql-mock", Detect: detectSQLMocks},
	{ID: "golden", Detect: detectGoldens},
	{ID: "commit-msg", Detect: detectCommitMsgHook},
}

// ScanResult is what a static read found.
type ScanResult struct {
	Root  string `json:"root"`
	HasCI bool   `json:"has_ci"`
	// Notes say what could not be compared and why.
	Notes     []string `json:"notes,omitempty"`
	Proposals []Fact   `json:"proposals"`
}

// Scan runs every detector over root. It reads files only: no network, no
// model, no command.
func Scan(root string, now time.Time) ScanResult {
	r := LoadRepo(root)
	res := ScanResult{Root: root, HasCI: r.HasCI}
	if !r.HasCI {
		note := "CI 설정(" + WorkflowsDir + ")을 찾지 못해 CI와 로컬 검증의 차이는 비교하지 않았습니다"
		if len(r.OtherCI) > 0 {
			note += "; " + strings.Join(r.OtherCI, ", ") + "은 아직 읽지 않는 CI 형식입니다"
		}
		res.Notes = append(res.Notes, note)
	}
	local := MachinePaths(root)
	for _, d := range Detectors {
		if d.NeedsCI && !r.HasCI {
			continue
		}
		res.Proposals = append(res.Proposals, stamp(uniqueIDs(d.Detect(r)), "scan:"+d.ID, now, local)...)
	}
	sort.SliceStable(res.Proposals, func(i, j int) bool { return res.Proposals[i].ID < res.Proposals[j].ID })
	return res
}

// runDetector runs one detector by id over a loaded repository, for a
// scan:<detector> check.
func runDetector(r *Repo, id string) ([]Fact, bool) {
	for _, d := range Detectors {
		if d.ID == id {
			if d.NeedsCI && !r.HasCI {
				return nil, true
			}
			return uniqueIDs(d.Detect(r)), true
		}
	}
	return nil, false
}

// stamp fills what every scan proposal shares: its source, its check (the
// detector finding it again) and when it was seen. Facts without evidence
// are dropped: a claim nobody can trace is a description.
func stamp(facts []Fact, check string, now time.Time, local []string) []Fact {
	out := facts[:0]
	for _, f := range facts {
		if len(f.Evidence) == 0 || !ValidID(f.ID) {
			continue
		}
		f.Source, f.ObservedAt = SourceScan, now.UTC()
		f.Scope = Classify(f, local)
		f = f.Labelled()
		if f.Check == "" {
			f.Check = check
		}
		out = append(out, f)
	}
	return out
}
