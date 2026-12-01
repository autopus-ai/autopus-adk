package projctx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var day = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func TestFactRoundTripAndClassify(t *testing.T) {
	f := Fact{ID: "ci-go-test-race", Claim: "CI runs -race.", Scope: ScopeRepo, Source: SourceScan,
		Evidence: []string{"ci.yml:3"}, Check: "scan:ci-go-test", ObservedAt: day}
	data, err := f.Marshal()
	require.NoError(t, err)
	back, err := ParseFact(data)
	require.NoError(t, err)
	assert.Equal(t, f, back)
	_, err = ParseFact([]byte("# just prose\n"))
	assert.ErrorIs(t, err, ErrNotFact)

	home := "/home/someone"
	for _, tc := range []struct {
		ev   string
		want Scope
	}{
		{"ci.yml:3", ScopeRepo},
		{EvidenceEnv + "GOFLAGS=-race", ScopeMachine},
		{EvidenceTool + "auto 1.0.0 installed", ScopeMachine},
		{"output: open /home/someone/cache/x: no such file", ScopeMachine},
		{"output: /home/someoneelse/x", ScopeRepo},
	} {
		assert.Equal(t, tc.want, Classify(Fact{Evidence: []string{tc.ev}}, home), tc.ev)
	}
	assert.Equal(t, "ci-go-test-p-1", Slug("ci-go-test", "p:1"))
}

func proposal(id, check string, evidence ...string) Fact {
	return Fact{ID: id, Claim: "Claim of " + id + ".", Evidence: evidence, Check: check, ObservedAt: day}
}

// AC-7, AC-8, AC-10, AC-11: approve writes one file and one index line per
// fact; reject writes nothing and keeps the proposal out of later runs; a
// machine fact never reaches the repository; the rule carries the index,
// not the facts' bodies.
func TestApproveRejectMachineAndRule(t *testing.T) {
	s := gitRepo(t, map[string]string{".autopus/context/constraints.yaml": "keep: me\n"})
	rec, err := s.Record([]Fact{
		proposal("fact-a", "", "a.yml:1"), proposal("fact-b", "", "b.yml:2"),
		proposal("fact-c", "", "c.yml:3"), proposal("env-x", "env:X", EvidenceEnv+"X set"),
	}, SourceScan, true, "/home/nobody")
	require.NoError(t, err)
	assert.Len(t, rec.Recorded, 4)
	assert.Equal(t, ScopeMachine, rec.Recorded[3].Scope)
	before := tree(t, filepath.Join(s.Root, FactsDir))
	assert.Len(t, before, 1, "recording proposals writes nothing under the context directory")

	for _, id := range []string{"fact-a", "fact-b"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	_, err = s.Reject("fact-c", day)
	require.NoError(t, err)
	d, err := s.Approve("env-x", AdmittedByPerson, day)
	require.NoError(t, err)
	assert.True(t, d.Machine)

	after := tree(t, filepath.Join(s.Root, FactsDir))
	assert.Len(t, after, 4, "two fact files and the index beside the existing file")
	index := after[filepath.Join(s.Root, FactsDir, IndexName)]
	assert.Contains(t, index, "- [fact-a](fact-a.md): Claim of fact-a.")
	assert.Contains(t, index, "- [fact-b](fact-b.md): Claim of fact-b.")
	assert.NotContains(t, index, "fact-c")
	assert.NotContains(t, index, "env-x")
	f, err := ParseFact([]byte(after[filepath.Join(s.Root, FactsDir, "fact-a.md")]))
	require.NoError(t, err)
	assert.Equal(t, []string{"a.yml:1"}, f.Evidence)
	assert.Equal(t, AdmittedByPerson, f.Admitted)

	rule, err := os.ReadFile(RulePath(s.Root))
	require.NoError(t, err)
	assert.Contains(t, string(rule), "(.autopus/context/fact-a.md): Claim of fact-a.")
	assert.Contains(t, string(rule), "This machine only")
	assert.Contains(t, string(rule), "env-x: Claim of env-x.")
	assert.NotContains(t, string(rule), "a.yml:1", "a fact's evidence stays in its file")

	rec, err = s.Record([]Fact{proposal("fact-a", "", "a.yml:1"), proposal("fact-c", "", "c.yml:3")}, SourceScan, true, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"fact-a"}, rec.Known)
	assert.Equal(t, []string{"fact-c"}, rec.Rejected)
	assert.Empty(t, rec.Recorded)

	_, err = s.Reject("fact-b", day)
	require.NoError(t, err)
	index, _ = readIndex(s)
	assert.NotContains(t, index, "fact-b")
}

func readIndex(s Store) (string, error) {
	data, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(IndexFile)))
	return string(data), err
}

// AC-9: a proposal whose check passes enters without a person; one whose
// check fails stays out and says so; a kept fact whose check fails is stale.
func TestCheckAdmitsAndReportsStale(t *testing.T) {
	s := gitRepo(t, nil)
	_, err := s.Record([]Fact{proposal("passes", "cmd:exit 0", "x:1"), proposal("fails", "cmd:exit 3", "y:1"),
		proposal("dated", "", "measured 9m")}, SourceProbe, false, "")
	require.NoError(t, err)
	rep, err := s.Check(t.Context(), os.Environ(), day)
	require.NoError(t, err)
	results := map[string]string{}
	for _, o := range rep.Outcomes {
		results[o.ID] = o.Result
	}
	assert.Equal(t, map[string]string{"passes": "admitted", "fails": "check_failed"}, results)
	assert.Equal(t, []string{"dated"}, rep.Unchecked)
	approved, err := s.Approved()
	require.NoError(t, err)
	require.Equal(t, []string{"passes"}, ids(approved))
	assert.Equal(t, AdmittedByCheck, approved[0].Admitted)
	pending, err := s.Pending()
	require.NoError(t, err)
	assert.Contains(t, strings.Join(ids(pending), ","), "fails")
	for _, p := range pending {
		if p.ID == "fails" {
			assert.Contains(t, p.CheckFailed, "exited 3")
		}
	}

	// The kept fact stops holding: its check now fails.
	path := filepath.Join(s.Root, FactsDir, "passes.md")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(data), "cmd:exit 0", "cmd:exit 1", 1)), 0o644))
	rep, err = s.Check(t.Context(), os.Environ(), day)
	require.NoError(t, err)
	assert.Equal(t, []string{"passes"}, rep.Stale())
}
