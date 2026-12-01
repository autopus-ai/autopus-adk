package projctx

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const itScript = "#!/usr/bin/env bash\nset -euo pipefail\n# integration oracles\ngo test \\\n  -tags=integration \\\n  -count=1 ./db/...\n"

// CI that runs its tests through a repository shell script: the script is
// read (never run), one level deep, and its go test flags count.
func TestDetectors_ShellScripts(t *testing.T) {
	base := map[string]string{"go.mod": goMod, "db/db_test.go": tagged, "a/a.go": "package a\n"}
	cases := []struct {
		name     string
		files    map[string]string
		want     []string
		evidence string
	}{
		{"bash path.sh", map[string]string{"scripts/integration-oracles.sh": itScript,
			".github/workflows/ci.yml": job("      - run: bash scripts/integration-oracles.sh --strict\n")},
			[]string{"ci-go-test-tags-integration"}, "scripts/integration-oracles.sh:4 (run by .github/workflows/ci.yml:7)"},
		{"sh -e path.sh after another command", map[string]string{"ci/test.sh": itScript,
			".github/workflows/ci.yml": job("      - run: echo start && sh -e ci/test.sh\n")},
			[]string{"ci-go-test-tags-integration"}, "ci/test.sh:4"},
		{"./path.sh", map[string]string{"scripts/it.sh": itScript,
			".github/workflows/ci.yml": job("      - run: ./scripts/it.sh\n")},
			[]string{"ci-go-test-tags-integration"}, "scripts/it.sh:4"},
		{"a path with a shebang and no .sh", map[string]string{"tools/run-it": itScript,
			".github/workflows/ci.yml": job("      - run: tools/run-it\n")},
			[]string{"ci-go-test-tags-integration"}, "tools/run-it:4"},
		{"working-directory", map[string]string{"backend/scripts/it.sh": itScript,
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: bash scripts/it.sh\n        working-directory: backend\n")},
			[]string{"ci-go-test-tags-integration"}, "backend/scripts/it.sh:4"},
		{"a go command built in an array", map[string]string{"scripts/oracles.sh": "#!/usr/bin/env bash\nPACKAGE=$1\nargs=(test -tags=integration \"$PACKAGE\" -count=1 -timeout=55m)\nif [ -n \"$RUN\" ]; then\n  args+=(-run \"$RUN\")\nfi\ngo \"${args[@]}\" 2>&1 | tee out.txt\n",
			".github/workflows/ci.yml": job("      - run: scripts/oracles.sh \"./db\"\n")},
			[]string{"ci-go-test-tags-integration", "ci-go-test-timeout"}, "scripts/oracles.sh:3 (run by .github/workflows/ci.yml:7)"},
		{"a script only mentioned is not run", map[string]string{"scripts/it.sh": itScript,
			".github/workflows/ci.yml": job("      - run: echo scripts/it.sh\n")},
			nil, ""},
		{"a script outside the repository is not read", map[string]string{
			".github/workflows/ci.yml": job("      - run: bash ../elsewhere/it.sh\n")},
			nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			for k, v := range base {
				files[k] = v
			}
			for k, v := range tc.files {
				files[k] = v
			}
			facts := detectGoTestFlags(LoadRepo(writeRepo(t, files)))
			if tc.want == nil {
				assert.Empty(t, ids(facts))
				return
			}
			if assert.Equal(t, tc.want, ids(facts)) {
				assert.Contains(t, strings.Join(facts[0].Evidence, "\n"), tc.evidence)
			}
		})
	}
}

// -tags is read in every spelling go accepts, wherever flags are parsed.
func TestParseGoTestFlags_TagSpellings(t *testing.T) {
	for _, args := range [][]string{{"-tags=integration"}, {"-tags", "integration"}, {"--tags=integration"}, {"-tags=integration,e2e"}, {"-tags", "e2e integration"}} {
		assert.Contains(t, parseGoTestFlags(args)["tags"], "integration", args)
	}
	r := LoadRepo(writeRepo(t, map[string]string{"go.mod": goMod, "db/db_test.go": tagged,
		"e/e_test.go":              "//go:build e2e\n\npackage e\n",
		"Makefile":                 "it:\n\tgo test -tags=integration,e2e ./...\n",
		".github/workflows/ci.yml": job("      - run: make it\n")}))
	assert.Equal(t, []string{"ci-go-test-tags-e2e", "ci-go-test-tags-integration"}, ids(detectGoTestFlags(r)))
}

// The probe runs the packages that build only with the script's tag, with
// that tag, in their module, and reports the ones whose tests all skip.
func TestProbe_RunsTheScriptsTag(t *testing.T) {
	needGo(t)
	s := gitRepo(t, map[string]string{
		"backend/go.mod":            "module example.com/backend\n\ngo 1.22\n",
		"backend/store/s_test.go":   "//go:build integration\n\n" + strings.Replace(skipOnly, "package skippy", "package store", 1),
		"backend/store/doc.go":      "package store\n",
		"backend/scripts/oracle.sh": strings.Replace(itScript, "./db/...", "./store/...", 1),
		".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    defaults:\n      run:\n        working-directory: backend\n" +
			"    steps:\n      - run: bash scripts/oracle.sh\n"),
	})
	var progress bytes.Buffer
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv(), Progress: &progress})
	assert.Contains(t, progress.String(), "-tags integration ./store (in backend)")
	f := byID(res.Proposals)["probe-all-skip-example-com-backend-store-integration"]
	assert.Equal(t, "skip:example.com/backend/store -tags integration in backend", f.Check)
	assert.Contains(t, strings.Join(f.Evidence, "\n"), "PROBE_DEMO_DSN not set")
}
