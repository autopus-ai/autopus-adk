package projctx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const raceCI = ".github/workflows/ci.yml"

// raceRepo has CI running go test -race and go vet, both approved as facts.
func raceRepo(t *testing.T, extra map[string]string) Store {
	files := map[string]string{"go.mod": goMod, "a/a_test.go": "package a\n",
		raceCI: workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -race ./...\n      - run: go vet ./...\n")}
	for k, v := range extra {
		files[k] = v
	}
	s := gitRepo(t, files)
	_, err := s.Record(Scan(s.Root, day).Proposals, SourceScan, scanOpts())
	require.NoError(t, err)
	for _, id := range []string{"ci-go-test-race", "ci-lint-go-vet"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	return s
}

func write(t *testing.T, s Store, rel, text string) {
	t.Helper()
	p := filepath.Join(s.Root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(text), 0o755))
}

// AC-8, F1(g): following the label's own how — the pre-push hook runs the
// Makefile test target with -race — closes the gap, and the fact retires
// as moved up; the count is per rung.
func TestRetire_FollowingTheHowCounts(t *testing.T) {
	s := raceRepo(t, nil)
	_, err := s.Retire(t.Context(), "ci-go-test-race", CheckParams{Now: day})
	require.Error(t, err, "the gap is still there")
	write(t, s, "Makefile", "test:\n\tgo test -race ./...\n")
	write(t, s, ".githooks/pre-push", "#!/bin/sh\nmake test\n")
	d, err := s.Retire(t.Context(), "ci-go-test-race", CheckParams{Now: day})
	require.NoError(t, err)
	assert.Equal(t, RungEnforce, d.Fact.Rung)
	st, err := s.Status()
	require.NoError(t, err)
	assert.Equal(t, 1, st.RetiredTotal)
	assert.Equal(t, 1, st.Retired[RungEnforce])
	assert.NoFileExists(t, filepath.Join(s.Root, FactsDir, "ci-go-test-race.md"))
	assert.NoFileExists(t, filepath.Join(s.Root, FactsDir, "retired.json"), "the ledger is not in the repository")
}

// F1(a-f): only a definitive negative is proof. Weakening CI, a workflow
// that does not parse, an unknown detector, a command that cannot run, a
// go that is not there, and an inform-rung fact retire nothing.
func TestRetire_RefusesWhatIsNotProof(t *testing.T) {
	cases := map[string]func(t *testing.T, s Store) string{
		"CI dropped -race": func(t *testing.T, s Store) string {
			write(t, s, raceCI, workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go vet ./...\n"))
			return "ci-go-test-race"
		},
		"a workflow does not parse": func(t *testing.T, s Store) string {
			write(t, s, ".github/workflows/other.yml", "on: [push\njobs: {\n")
			write(t, s, raceCI, workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go vet ./...\n"))
			return "ci-go-test-race"
		},
		"unknown detector": func(t *testing.T, s Store) string {
			return plant(t, s, "planted", "scan:no-such-detector", RungEnforce)
		},
		"cmd cannot run": func(t *testing.T, s Store) string {
			return plant(t, s, "planted", "cmd:no-such-tool-xyz --check", RungEnforce)
		},
		"go not on PATH": func(t *testing.T, s Store) string {
			t.Setenv("PATH", t.TempDir())
			return plant(t, s, "probe-all-skip-example-com-m-a", "skip:example.com/m/a", RungEliminate)
		},
		"inform rung": func(t *testing.T, s Store) string { return plant(t, s, "planted", "cmd:exit 1", RungInform) },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			s := raceRepo(t, nil)
			id := setup(t, s)
			_, err := s.Retire(t.Context(), id, CheckParams{Now: day, AllowCmd: true})
			require.Error(t, err)
			rep, err := s.Check(t.Context(), CheckParams{Now: day, AllowCmd: true, RetireStale: true})
			require.NoError(t, err)
			st, _ := s.Status()
			assert.Zero(t, st.RetiredTotal, "check --retire retired nothing: %+v", rep.Outcomes)
			assert.FileExists(t, filepath.Join(s.Root, FactsDir, id+".md"), "the fact is still there")
		})
	}
}

// plant writes an approved fact file with the given check and rung.
func plant(t *testing.T, s Store, id, check string, rung Rung) string {
	t.Helper()
	f := Fact{ID: id, Claim: "Planted.", Scope: ScopeRepo, Source: SourcePerson, Evidence: []string{"x"}, Check: check,
		ObservedAt: day, Rung: rung, How: "how"}
	data, err := f.Marshal()
	require.NoError(t, err)
	write(t, s, FactsDir+"/"+id+".md", string(data))
	require.NoError(t, s.WriteIndex())
	return id
}
