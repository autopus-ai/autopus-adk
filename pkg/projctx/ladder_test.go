package projctx

import (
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
