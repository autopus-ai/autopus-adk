package projctx

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AC-1, AC-2, AC-6: scan proposes the CI/local differences with file:line
// evidence, ignores prose, and recording its proposals leaves the context
// directory as it was.
func TestScan_ProposesDifferencesNotProse(t *testing.T) {
	s := gitRepo(t, map[string]string{
		"go.mod": goMod, "a/a.go": "package a\n",
		"README.md":                "# Demo\n\nThis project values clean code and always runs golangci-lint.\n",
		".autopus/context/keep.md": "---\nid: keep\nclaim: Kept.\nscope: repo\nsource: person\nevidence: [x]\n---\n",
		".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go vet ./...\n      - run: go test -race ./...\n"),
	})
	before := tree(t, filepath.Join(s.Root, FactsDir))
	res := Scan(s.Root, day)
	assert.True(t, res.HasCI)
	assert.Equal(t, []string{"ci-go-test-race", "ci-lint-go-vet"}, ids(res.Proposals))
	for _, f := range res.Proposals {
		assert.Regexp(t, `^\.github/workflows/ci\.yml:\d+$`, f.Evidence[0])
		assert.Equal(t, ScopeRepo, f.Scope)
		assert.True(t, strings.HasPrefix(f.Check, "scan:"))
		assert.NotContains(t, f.Claim, "clean code")
	}
	_, err := s.Record(res.Proposals, SourceScan, scanOpts())
	require.NoError(t, err)
	assert.Equal(t, before, tree(t, filepath.Join(s.Root, FactsDir)))
}

// AC-3: without CI configuration scan says so, proposes no CI fact, and
// still runs the detectors that need no CI.
func TestScan_NoCI(t *testing.T) {
	root := writeRepo(t, map[string]string{
		".gitlab-ci.yml":            "test:\n  script: go test -race ./...\n",
		"go.mod":                    goMod + "require github.com/DATA-DOG/go-sqlmock v1.5.0\n",
		"store/store_test.go":       "package store\nfunc f(m any) { m.ExpectExec(`INSERT`) }\n",
		".githooks/commit-msg-docs": "not a hook",
	})
	res := Scan(root, day)
	assert.False(t, res.HasCI)
	require.Len(t, res.Notes, 1)
	assert.Contains(t, res.Notes[0], "CI 설정")
	assert.Contains(t, res.Notes[0], ".gitlab-ci.yml")
	assert.Equal(t, []string{"sql-mock-pins-text"}, ids(res.Proposals))
}

// A scan:<detector> check proves the fact again by running its detector.
func TestRunCheck_Scan(t *testing.T) {
	root := writeRepo(t, map[string]string{"go.mod": goMod, "a/a_test.go": "package a\n",
		".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -race ./...\n")})
	f := Fact{ID: "ci-go-test-race", Check: "scan:ci-go-test"}
	ok, _ := RunCheck(t.Context(), root, f, nil)
	assert.True(t, ok)
	f.ID = "ci-go-test-short"
	ok, detail := RunCheck(t.Context(), root, f, nil)
	assert.False(t, ok)
	assert.Contains(t, detail, "CI no longer runs it")
	ok, _ = RunCheck(t.Context(), root, Fact{Check: "env:SOME_VAR"}, []string{"SOME_VAR=1"})
	assert.True(t, ok)
}
