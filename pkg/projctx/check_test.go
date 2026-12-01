package projctx

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func results(rep CheckReport) map[string]string {
	out := map[string]string{}
	for _, o := range rep.Outcomes {
		out[o.ID] = o.Result
	}
	return out
}

// AC-9 as the lead decided: a check that repeats how a fact was found
// admits nothing; a probe proposal enters when a second, separate probe run
// observes it again; a passing cmd: check (with --allow-cmd) admits.
func TestAdmission_IndependentOfHowItWasFound(t *testing.T) {
	s := gitRepo(t, map[string]string{"go.mod": goMod, "a/a_test.go": "package a\n",
		".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -race ./...\n")})
	res := Scan(s.Root, day)
	_, err := s.Record(res.Proposals, SourceScan, scanOpts())
	require.NoError(t, err)
	rep, err := s.Check(t.Context(), CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"ci-go-test-race": ResultAwaits}, results(rep))
	approved, _ := s.Approved()
	assert.Empty(t, approved, "scan's own check admits nothing")

	skip := proposal("probe-all-skip-x", "skip:example.com/m/x", "observed")
	rec, err := s.Record([]Fact{skip}, SourceProbe, RecordParams{RunID: "run-1", Now: day})
	require.NoError(t, err)
	assert.Len(t, rec.Recorded, 1)
	rec, err = s.Record([]Fact{skip}, SourceProbe, RecordParams{RunID: "run-1", Now: day})
	require.NoError(t, err)
	assert.Empty(t, rec.Admitted, "the same run twice is one observation")
	rec, err = s.Record([]Fact{skip}, SourceProbe, RecordParams{RunID: "run-2", Now: day})
	require.NoError(t, err)
	require.Len(t, rec.Admitted, 1)
	assert.Equal(t, AdmittedByProbe, rec.Admitted[0].Fact.Admitted)
	assert.Equal(t, []string{"run-1", "run-2"}, rec.Admitted[0].Fact.Runs)
	approved, _ = s.Approved()
	assert.Equal(t, []string{"probe-all-skip-x"}, ids(approved))

	// The approved scan fact is checked for staleness by its detector.
	_, err = s.Approve("ci-go-test-race", AdmittedByPerson, day)
	require.NoError(t, err)
	rep, err = s.Check(t.Context(), CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, ResultOK, results(rep)["ci-go-test-race"])
	require.NoError(t, os.Remove(filepath.Join(s.Root, ".github/workflows/ci.yml")))
	rep, err = s.Check(t.Context(), CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, ResultUnknown, results(rep)["ci-go-test-race"], "CI dropping the flag proves nothing about the local side")
	assert.NotContains(t, rep.Stale(), "ci-go-test-race")
}

// C3: a cmd: check from a committed fact file runs only with AllowCmd, and
// is printed before it runs; a passing one admits a proposal, a failing one
// keeps it out.
func TestCheck_CmdNeedsAllow(t *testing.T) {
	s := gitRepo(t, nil)
	marker := filepath.Join(s.Root, "ran")
	planted := Fact{ID: "planted", Claim: "Planted.", Scope: ScopeRepo, Source: SourcePerson, Evidence: []string{"x"},
		Check: "cmd:touch " + marker, ObservedAt: day}
	data, err := planted.Marshal()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(s.Root, FactsDir), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, FactsDir, "planted.md"), data, 0o644))
	_, err = s.Record([]Fact{proposal("passes", "cmd:exit 0", "x:1"), proposal("fails", "cmd:exit 3", "y:1")}, SourceScan, scanOpts())
	require.NoError(t, err)

	rep, err := s.Check(t.Context(), CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"planted": ResultNotRun, "passes": ResultNotRun, "fails": ResultNotRun}, results(rep))
	assert.NoFileExists(t, marker, "nothing ran without --allow-cmd")

	var progress bytes.Buffer
	rep, err = s.Check(t.Context(), CheckParams{Now: day, AllowCmd: true, Progress: &progress})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"planted": ResultOK, "passes": ResultAdmitted, "fails": ResultCheckFailed}, results(rep))
	assert.Contains(t, progress.String(), "touch "+marker)
	approved, _ := s.Approved()
	byID := map[string]Fact{}
	for _, f := range approved {
		byID[f.ID] = f
	}
	assert.Equal(t, AdmittedByCmd, byID["passes"].Admitted)
	pending, _ := s.Pending()
	require.Len(t, pending, 1)
	assert.True(t, strings.Contains(pending[0].CheckFailed, "exited 3"))
}
