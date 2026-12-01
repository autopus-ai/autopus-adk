package projctx

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func job(steps string) string {
	return workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n" + steps)
}

// C6, C7, LEAD-5: each case was a false fact or a miss against a real
// workflow shape.
func TestDetectors_Regressions(t *testing.T) {
	tagFile := map[string]string{"go.mod": goMod, "db/db_test.go": tagged, "a/a.go": "package a\n"}
	with := func(extra map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range tagFile {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	cases := []struct {
		name     string
		detector func(*Repo) []Fact
		files    map[string]string
		want     []string
		evidence string
	}{
		{"working-directory picks that directory's Makefile", detectGoTestFlags, with(map[string]string{
			"Makefile":         "test:\n\tgo test -race ./...\n",
			"backend/Makefile": "test:\n\tgo test -tags integration ./...\n",
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    defaults:\n      run:\n        working-directory: backend\n" +
				"    steps:\n      - run: make test\n")}),
			[]string{"ci-go-test-tags-integration"}, "backend/Makefile:2"},
		{"make -C dir", detectGoTestFlags, with(map[string]string{
			"backend/Makefile":         "test:\n\tgo test -tags integration ./...\n",
			".github/workflows/ci.yml": job("      - run: make -s -C backend test\n")}),
			[]string{"ci-go-test-tags-integration"}, "backend/Makefile:2"},
		{"make -s vet test keeps both targets", detectGoTestFlags, with(map[string]string{
			"Makefile":                 "vet:\n\tgo vet ./...\ntest:\n\tgo test -race ./...\n",
			".github/workflows/ci.yml": job("      - run: make -s vet test\n")}),
			[]string{"ci-go-test-race"}, "Makefile:4"},
		{"Makefile += appends", detectGoTestFlags, with(map[string]string{
			"Makefile":                 "FLAGS = -count=1\nFLAGS += -race\ntest:\n\tgo test $(FLAGS) ./...\n",
			".github/workflows/ci.yml": job("      - run: make test\n")}),
			[]string{"ci-go-test-race"}, "Makefile:4"},
		{"a shell comment is not a flag", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": job("      - run: go test ./... # -race is slow\n")}),
			nil, ""},
		{"-p 4 is not serial", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": job("      - run: go test -p 4 ./...\n")}),
			nil, ""},
		{"an unfiltered run means no split", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": job("      - run: go test -run TestA ./...\n      - run: go test -skip TestA ./...\n      - run: go test ./...\n")}),
			nil, ""},
		{"go test -list runs nothing", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": job("      - run: go test -list . -tags integration ./...\n")}),
			nil, ""},
		{"matrix tags expand", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    strategy:\n      matrix:\n        tags: [unit, integration]\n" +
				"    steps:\n      - run: go test -tags ${{ matrix.tags }} ./...\n")}),
			[]string{"ci-go-test-tags-integration"}, ".github/workflows/ci.yml:10"},
		{"folded run keeps its line", detectGoTestFlags, with(map[string]string{
			".github/workflows/ci.yml": job("      - run: >\n          echo start\n\n          go test -tags integration ./...\n")}),
			[]string{"ci-go-test-tags-integration"}, ".github/workflows/ci.yml:10"},
		{"npm ci and bun test run no script", detectLinters, map[string]string{
			"package.json":             "{\n  \"scripts\": {\n    \"ci\": \"eslint .\",\n    \"test\": \"eslint .\"\n  }\n}\n",
			".github/workflows/ci.yml": job("      - run: npm ci\n      - run: bun test\n")},
			nil, ""},
		{"local verify runs the linter through a script", detectLinters, map[string]string{
			"package.json": "{\n  \"scripts\": {\n    \"test\": \"eslint . && vitest\"\n  }\n}\n", "src/a.js": "1\n",
			".github/workflows/ci.yml": job("      - run: npx eslint .\n")},
			nil, ""},
		{"a nightly workflow does not gate", detectLinters, map[string]string{
			"go.mod": goMod, "a/a.go": "package a\n",
			".github/workflows/nightly.yml": "on:\n  schedule:\n    - cron: '0 3 * * *'\n  workflow_dispatch:\njobs:\n  l:\n    runs-on: ubuntu-latest\n" +
				"    steps:\n      - uses: golangci/golangci-lint-action@v6\n"},
			nil, ""},
		{"golden re-record names the file's build tags", detectGoldens, map[string]string{
			"go.mod":          goMod,
			"e2e/g_test.go":   "//go:build e2e && !windows\n\npackage e2e\nimport \"flag\"\nvar golden = flag.Bool(\"update\", false, \"rewrite golden files\")\n",
			"e2e/doc_test.go": "//go:build e2e\n\npackage e2e\n"},
			[]string{"golden-e2e"}, ""},
		{"Lore turned on in autopus.yaml", detectCommitMsgHook, map[string]string{
			"autopus.yaml": "mode: full\nlore:\n    enabled: true\n    required_trailers: [Constraint]\nspec:\n    enabled: true\n"},
			[]string{"commit-msg-merge-subject"}, "autopus.yaml:3"},
		{"Lore present but off", detectCommitMsgHook, map[string]string{
			"autopus.yaml": "lore:\n    enabled: false\nspec:\n    enabled: true\n"},
			nil, ""},
		{"core.hooksPath set by the Makefile", detectCommitMsgHook, map[string]string{
			"Makefile":               "hooks:\n\tgit config core.hooksPath tools/hooks\n",
			"tools/hooks/commit-msg": "#!/bin/sh\ngrep -qE '^(feat|fix):' \"$1\"\n"},
			[]string{"commit-msg-merge-subject"}, "tools/hooks/commit-msg:1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			facts := tc.detector(LoadRepo(writeRepo(t, tc.files)))
			if tc.want == nil {
				assert.Empty(t, ids(facts))
				return
			}
			if !assert.Equal(t, tc.want, ids(facts)) {
				return
			}
			var all []string
			for _, f := range facts {
				all = append(all, f.Evidence...)
			}
			assert.Contains(t, strings.Join(all, "\n"), tc.evidence)
		})
	}
}

func TestGoldenCommandNamesTags(t *testing.T) {
	facts := detectGoldens(LoadRepo(writeRepo(t, map[string]string{
		"go.mod":        goMod,
		"e2e/g_test.go": "//go:build e2e && !windows\n\npackage e2e\nimport \"flag\"\nvar golden = flag.Bool(\"update\", false, \"rewrite golden files\")\n",
	})))
	if assert.Len(t, facts, 1) {
		assert.Contains(t, facts[0].Claim, "`go test -tags e2e ./e2e -update`")
	}
}
