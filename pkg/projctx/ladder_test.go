package projctx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AC-6, AC-7: every fact carries the highest rung it can reach and how,
// decided by its kind; a fact file written before labels gets one on read.
func TestLadder_Labels(t *testing.T) {
	for id, want := range map[string]Rung{
		"ci-test-env-db-url": RungEliminate, "probe-all-skip-example-com-m-db": RungEliminate, "probe-env-goflags": RungEliminate,
		"ci-go-test-tags-integration": RungEnforce, "ci-lint-golangci-lint": RungEnforce, "probe-slow-example-com-m-big": RungEnforce,
		"golden-e2e": RungInform, "sql-mock-pins-text": RungInform, "commit-msg-merge-subject": RungInform, "something-else": RungInform,
	} {
		rung, how := Ladder(Fact{ID: id})
		assert.Equal(t, want, rung, id)
		assert.NotEmpty(t, how, id)
	}
	_, how := Ladder(Fact{ID: "ci-go-test-tags-integration"})
	assert.Contains(t, how, "-tags integration")
	_, how = Ladder(Fact{ID: "ci-lint-golangci-lint"})
	assert.Contains(t, how, "golangci-lint")
	rung, _ := Ladder(Fact{Source: SourceMemory, Claim: "Packages in x/ share a cache."})
	assert.Equal(t, RungInform, rung)

	s := gitRepo(t, map[string]string{FactsDir + "/old.md": "---\nid: old\nclaim: An old fact.\nscope: repo\nsource: person\nevidence: [x]\n---\n"})
	approved, err := s.Approved()
	require.NoError(t, err)
	require.Len(t, approved, 1)
	assert.Equal(t, RungInform, approved[0].Rung)
	data, err := approved[0].Marshal()
	require.NoError(t, err)
	assert.Contains(t, string(data), "Ladder: can move up to inform")
}

// AC-8: a fact whose trap is gone (its check now fails) is retired and
// counted with the rung it left by; a fact a person rejects, a fact whose
// check still holds and a new fact are not counted.
func TestRetire_CountsOnlyMovedUp(t *testing.T) {
	ci := ".github/workflows/ci.yml"
	s := gitRepo(t, map[string]string{"go.mod": goMod, "a/a_test.go": "package a\n",
		ci: workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -race ./...\n      - run: go vet ./...\n")})
	_, err := s.Record(Scan(s.Root, day).Proposals, SourceScan, scanOpts())
	require.NoError(t, err)
	for _, id := range []string{"ci-go-test-race", "ci-lint-go-vet"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	_, err = s.Retire(t.Context(), "ci-go-test-race", CheckParams{Now: day})
	require.Error(t, err, "the trap is still there: the check holds")

	// The gap closes: CI no longer runs -race apart from the local verification.
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, ci),
		[]byte(workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go vet ./...\n")), 0o644))
	d, err := s.Retire(t.Context(), "ci-go-test-race", CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, RungEnforce, d.Fact.Rung)
	_, err = s.Reject("ci-lint-go-vet", day)
	require.NoError(t, err)

	st, err := s.Status()
	require.NoError(t, err)
	assert.Equal(t, 1, st.RetiredTotal)
	assert.Equal(t, 1, st.Retired[RungEnforce])
	retired, _ := s.RetiredFacts()
	assert.Equal(t, "ci-go-test-race", retired[0].ID)
	assert.NoFileExists(t, filepath.Join(s.Root, FactsDir, "ci-go-test-race.md"))
	assert.FileExists(t, filepath.Join(s.Root, RetiredFile), "the ledger is committed beside the facts")
}
