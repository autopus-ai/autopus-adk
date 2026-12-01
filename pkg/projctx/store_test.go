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
	assert.Equal(t, f.Labelled(), back, "a fact read back carries its ladder label")
	_, err = ParseFact([]byte("# just prose\n"))
	assert.ErrorIs(t, err, ErrNotFact)

	local := []string{"/home/someone", "/tmp/u1", "/work/repo", "/opt/bin/auto"}
	for _, tc := range []struct {
		claim, ev string
		want      Scope
	}{
		{"", "ci.yml:3", ScopeRepo},
		{"", EvidenceEnv + "GOFLAGS=-race", ScopeMachine},
		{"", EvidenceTool + "auto 1.0.0 installed", ScopeMachine},
		{"", "output: open /home/someone/cache/x: no such file", ScopeMachine},
		{"", "output: link /tmp/u1/go-build1/x: cross-device", ScopeMachine},
		{"step `/opt/bin/auto qa exec` is slow", "measured", ScopeMachine},
		{"", "output: /work/repo/a.go:3", ScopeMachine},
	} {
		assert.Equal(t, tc.want, Classify(Fact{Claim: tc.claim, Evidence: []string{tc.ev}}, local), tc.ev+tc.claim)
	}
}

// C8: ids that slug the same, or share an 80-character start, stay apart.
func TestIDsDoNotCollide(t *testing.T) {
	long := strings.Repeat("a", 90)
	assert.NotEqual(t, Slug(long, "x"), Slug(long, "y"))
	assert.True(t, ValidID(Slug(long, "x")))
	facts := uniqueIDs([]Fact{{ID: "golden-render-html", Claim: "a", Evidence: []string{"render-html/x_test.go:1"}},
		{ID: "golden-render-html", Claim: "b", Evidence: []string{"render/html/x_test.go:1"}}, {ID: "other", Claim: "c"}})
	assert.NotEqual(t, facts[0].ID, facts[1].ID)
	assert.Equal(t, "other", facts[2].ID)
	assert.True(t, ValidID(facts[0].ID) && ValidID(facts[1].ID))
}

func proposal(id, check string, evidence ...string) Fact {
	return Fact{ID: id, Claim: "Claim of " + id + ".", Evidence: evidence, Check: check, ObservedAt: day}
}

func scanOpts() RecordParams { return RecordParams{Prune: true, Now: day} }

// AC-7, AC-8, AC-10, AC-11, C10: approve writes one file and one index line
// per fact; reject writes nothing and keeps the proposal out of later runs,
// also after the fact was admitted; a machine fact never reaches the
// repository; the rule carries the index, not the facts' bodies.
func TestApproveRejectMachineAndRule(t *testing.T) {
	s := gitRepo(t, map[string]string{".autopus/context/constraints.yaml": "keep: me\n", ".gitignore": "/.claude/\n"})
	rec, err := s.Record([]Fact{
		proposal("fact-a", "", "a.yml:1"), proposal("fact-b", "", "b.yml:2"),
		proposal("fact-c", "", "c.yml:3"), proposal("env-x", "env:X", EvidenceEnv+"X set"),
	}, SourceScan, scanOpts())
	require.NoError(t, err)
	assert.Len(t, rec.Recorded, 4)
	assert.Equal(t, ScopeMachine, rec.Recorded[3].Scope)
	assert.Len(t, tree(t, filepath.Join(s.Root, FactsDir)), 1, "recording proposals writes nothing under the context directory")

	for _, id := range []string{"fact-a", "fact-b", "env-x"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	_, err = s.Reject("fact-c", day)
	require.NoError(t, err)

	after := tree(t, filepath.Join(s.Root, FactsDir))
	assert.Len(t, after, 4, "two fact files and the index beside the existing file")
	index := after[filepath.Join(s.Root, FactsDir, IndexName)]
	assert.Contains(t, index, "- [fact-a](fact-a.md): Claim of fact-a.")
	assert.NotContains(t, index, "fact-c")
	assert.NotContains(t, index, "env-x")

	rule, err := os.ReadFile(RulePath(s.Root))
	require.NoError(t, err)
	assert.Contains(t, string(rule), "(.autopus/context/fact-a.md): Claim of fact-a.")
	assert.Contains(t, string(rule), "env-x: Claim of env-x.", "the rule is ignored here, so machine lines may go in")
	assert.NotContains(t, string(rule), "a.yml:1", "a fact's evidence stays in its file")

	// C10: taking an admitted fact back out keeps it out of later runs.
	_, err = s.Reject("fact-a", day)
	require.NoError(t, err)
	rec, err = s.Record([]Fact{proposal("fact-a", "", "a.yml:1"), proposal("fact-b", "", "b.yml:2"), proposal("fact-c", "", "c.yml:3")},
		SourceScan, scanOpts())
	require.NoError(t, err)
	assert.Equal(t, []string{"fact-b"}, rec.Known)
	assert.Equal(t, []string{"fact-a", "fact-c"}, rec.Rejected)
	assert.Empty(t, rec.Recorded)
}

// C9: where git does not ignore the rule file, machine facts stay out of
// it, so `git add -A` cannot commit them.
func TestRule_MachineLinesOnlyWhenIgnored(t *testing.T) {
	s := gitRepo(t, nil)
	_, err := s.Record([]Fact{proposal("fact-a", "", "a:1"), proposal("env-x", "env:X", EvidenceEnv+"X")}, SourceScan, scanOpts())
	require.NoError(t, err)
	for _, id := range []string{"fact-a", "env-x"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	rule, err := os.ReadFile(RulePath(s.Root))
	require.NoError(t, err)
	assert.Contains(t, string(rule), "fact-a")
	assert.NotContains(t, string(rule), "env-x")
}

// C1: a hand-written project-context rule is never replaced or removed.
func TestRule_LeavesAPersonsFile(t *testing.T) {
	hand := "---\nname: project-context\ndescription: my notes\n---\n\nkeep\n"
	s := gitRepo(t, map[string]string{RuleFile: hand})
	require.NoError(t, s.SyncRule(s.Root))
	_, err := s.Record([]Fact{proposal("fact-a", "", "a:1")}, SourceScan, scanOpts())
	require.NoError(t, err)
	_, err = s.Approve("fact-a", AdmittedByPerson, day)
	require.NoError(t, err)
	_, err = s.Reject("fact-a", day)
	require.NoError(t, err)
	data, err := os.ReadFile(RulePath(s.Root))
	require.NoError(t, err)
	assert.Equal(t, hand, string(data))
}

// C2: approve refuses to replace a file at the fact's path that is not
// that fact, and an index a person wrote; reject never removes one.
func TestApprove_RefusesFilesItDoesNotOwn(t *testing.T) {
	note := "# my note about fact-a\n"
	s := gitRepo(t, map[string]string{FactsDir + "/fact-a.md": note})
	_, err := s.Record([]Fact{proposal("fact-a", "", "a:1"), proposal("fact-b", "", "b:1")}, SourceScan, scanOpts())
	require.NoError(t, err)
	_, err = s.Approve("fact-a", AdmittedByPerson, day)
	require.Error(t, err)
	data, _ := os.ReadFile(filepath.Join(s.Root, FactsDir, "fact-a.md"))
	assert.Equal(t, note, string(data))

	humanIndex := "# Our index\n- see wiki\n"
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, IndexFile), []byte(humanIndex), 0o644))
	_, err = s.Approve("fact-b", AdmittedByPerson, day)
	require.Error(t, err)
	assert.NoFileExists(t, filepath.Join(s.Root, FactsDir, "fact-b.md"), "nothing is written when the index is a person's")
	require.NoError(t, os.Remove(filepath.Join(s.Root, IndexFile)))
	_, err = s.Approve("fact-b", AdmittedByPerson, day)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, IndexFile), []byte(humanIndex), 0o644))
	_, err = s.Reject("fact-b", day)
	require.Error(t, err)
	data, _ = os.ReadFile(filepath.Join(s.Root, IndexFile))
	assert.Equal(t, humanIndex, string(data))
}

// C12: a scan in one work tree drops only that work tree's proposals.
func TestRecord_PrunesOnlyItsWorktree(t *testing.T) {
	s := gitRepo(t, nil)
	other := Store{Root: s.Root + "-other", Git: s.Git}
	require.NoError(t, os.MkdirAll(other.Root, 0o755))
	_, err := other.Record([]Fact{proposal("from-other", "", "x:1")}, SourceScan, scanOpts())
	require.NoError(t, err)
	rec, err := s.Record([]Fact{proposal("mine", "", "y:1")}, SourceScan, scanOpts())
	require.NoError(t, err)
	assert.Empty(t, rec.Dropped)
	rec, err = s.Record(nil, SourceScan, scanOpts())
	require.NoError(t, err)
	assert.Equal(t, []string{"mine"}, rec.Dropped)
}
