package projctx

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const tagged = "//go:build integration\n\npackage db\n"

// TestDetectors runs each detector over synthetic repositories: what it
// must find, with which evidence, and what it must leave alone.
func TestDetectors(t *testing.T) {
	cases := []struct {
		name     string
		detector func(*Repo) []Fact
		files    map[string]string
		want     []string // fact ids
		evidence []string // substrings some evidence line must contain
		claim    string   // substring of the first claim
	}{
		{"tags via make", detectGoTestFlags, map[string]string{
			"go.mod": goMod, "db/db_test.go": tagged, "a/a.go": "package a\n",
			"Makefile":                 "GOTEST = go test\n\ntest: unit\n\t$(GOTEST) -tags integration -timeout 40m ./...\n\nunit:\n\tgo test -p 1 ./a\n",
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make test\n")},
			[]string{"ci-go-test-p-1", "ci-go-test-tags-integration", "ci-go-test-timeout"},
			[]string{"Makefile:4 (run by .github/workflows/ci.yml:7)", "db/db_test.go:1"}, ""},
		{"race and gotestsum", detectGoTestFlags, map[string]string{
			"go.mod": goMod, "a/a_test.go": "package a\n",
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          echo hi\n          gotestsum --format dots -- -race ./...\n")},
			[]string{"ci-go-test-race"}, []string{".github/workflows/ci.yml:9"}, "-race"},
		{"a tag no file uses is not a fact", detectGoTestFlags, map[string]string{
			"go.mod": goMod, "a/a_test.go": "package a\n",
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -tags nothing ./...\n")},
			nil, nil, ""},
		{"env CI sets and tests read", detectTestEnv, map[string]string{
			"go.mod":                   goMod,
			"db/db_test.go":            "package db\nimport (\"os\";\"testing\")\nfunc TestX(t *testing.T) {\n\tif os.Getenv(\"DB_URL\") == \"\" {\n\t\tt.Skip(\"no db\")\n\t}\n}\n",
			"b/b_test.go":              "package b\nimport \"os\"\nvar _ = os.Getenv(\"UNSET_IN_CI\")\n",
			".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    services:\n      pg:\n        image: postgres:16\n    env:\n      DB_URL: postgres://x\n    steps:\n      - run: go test ./...\n")},
			[]string{"ci-test-env-db-url"}, []string{"db/db_test.go:4", ".github/workflows/ci.yml:10"}, "skip"},
		{"gating linter, make lint differs", detectLinters, map[string]string{
			"go.mod": goMod, "a/a.go": "package a\n", "Makefile": "lint:\n\tgo vet ./...\n",
			".github/workflows/ci.yml": workflow("  l:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: golangci/golangci-lint-action@v6\n      - run: shellcheck x.sh\n        continue-on-error: true\n")},
			[]string{"ci-lint-golangci-lint"}, []string{".github/workflows/ci.yml:7", "Makefile:2"}, "`make lint` runs `go vet ./...`"},
		{"eslint through a package script", detectLinters, map[string]string{
			"package.json":             "{\n  \"scripts\": {\n    \"lint\": \"eslint src\"\n  }\n}\n",
			".github/workflows/ci.yml": workflow("  l:\n    runs-on: ubuntu-latest\n    steps:\n      - run: npm run lint\n")},
			[]string{"ci-lint-eslint"}, []string{"package.json:3 (run by .github/workflows/ci.yml:7)"}, ""},
		{"sql mock in a nested module", detectSQLMocks, map[string]string{
			"backend/go.mod":            goMod + "require github.com/pashagolub/pgxmock/v4 v4.0.0\n",
			"backend/repo/repo_test.go": "package repo\nfunc f(m any) { m.ExpectQuery(`SELECT 1`) }\n"},
			[]string{"sql-mock-pins-text"}, []string{"backend/repo/repo_test.go:2"}, "./backend/repo"},
		{"no mock module, no fact", detectSQLMocks, map[string]string{
			"go.mod": goMod, "repo/repo_test.go": "package repo\nfunc f(m any) { m.ExpectQuery(`SELECT 1`) }\n"},
			nil, nil, ""},
		{"golden with env switch over templates", detectGoldens, map[string]string{
			"go.mod":                goMod,
			"render/render_test.go": "package render\nimport \"os\"\nvar update = os.Getenv(\"WRITE_GOLDENS\") != \"\"\nvar golden = \"testdata/out.golden\"\nvar src = \"templates/a.tmpl\"\n",
			"plain/plain_test.go":   "package plain\nvar golden = \"testdata/x.golden\"\n"},
			[]string{"golden-render"}, []string{"render/render_test.go:3"}, "WRITE_GOLDENS=1 go test ./render"},
		{"golden through a shared helper's switch", detectGoldens, map[string]string{
			"go.mod":                goMod,
			"golden/golden.go":      "package golden\nimport \"os\"\n// Env makes golden tests record.\nconst Env = \"UPDATE_GOLDEN\"\nvar on = os.Getenv(Env)\n",
			"render/render_test.go": "package render\nimport (\n\t\"os\"\n\t\"example.com/m/golden\"\n)\nvar legacy = os.Getenv(\"WRITE_GOLDENS\") != \"\"\nvar g = \"testdata/out.golden\"\n"},
			[]string{"golden-render"}, []string{"render/render_test.go:4"}, "UPDATE_GOLDEN=1 go test ./render"},
		{"a constant the helper never reads is no switch", detectGoldens, map[string]string{
			"go.mod":                goMod,
			"golden/golden.go":      "package golden\nconst Env = \"UPDATE_GOLDEN\" // golden\n",
			"render/render_test.go": "package render\nimport (\n\t\"os\"\n\t\"example.com/m/golden\"\n)\nvar legacy = os.Getenv(\"WRITE_GOLDENS\") != \"\"\nvar g = \"testdata/out.golden\"\n"},
			[]string{"golden-render"}, []string{"render/render_test.go:6"}, "WRITE_GOLDENS=1 go test ./render"},
		{"a helper in a nested module", detectGoldens, map[string]string{
			"go.mod":                     goMod,
			"svc/go.mod":                 "module example.com/svc\n\ngo 1.22\n",
			"svc/internal/gf/gf.go":      "package gf\nimport \"os\"\nconst Env = \"REGEN_GOLDEN\"\nfunc On() bool { return os.Getenv(Env) == \"1\" }\n",
			"svc/api/api_test.go":        "package api\nimport \"example.com/svc/internal/gf\"\nvar g = \"testdata/a.golden\"\nvar _ = gf.On\n",
			"svc/internal/gf/gf_test.go": "package gf\nvar g = \"golden\"\n"},
			[]string{"golden-svc-api"}, []string{"svc/api/api_test.go:2"}, "REGEN_GOLDEN=1 go test ./svc/api"},
		{"a helper's switch constant and its read in two files", detectGoldens, map[string]string{
			"go.mod":                goMod,
			"golden/env.go":         "package golden\n// Env names the golden record switch.\nconst Env = \"UPDATE_GOLDEN\"\n",
			"golden/golden.go":      "package golden\nimport \"os\"\nfunc On() bool { return os.Getenv(Env) == \"1\" }\n",
			"render/render_test.go": "package render\nimport (\n\t\"os\"\n\t\"example.com/m/golden\"\n)\nvar legacy = os.Getenv(\"WRITE_GOLDENS\") != \"\"\nvar g = \"testdata/out.golden\"\n"},
			[]string{"golden-render"}, []string{"render/render_test.go:4"}, "UPDATE_GOLDEN=1 go test ./render"},
		{"a package that only mentions goldens in a comment is no helper", detectGoldens, map[string]string{
			"go.mod":         goMod,
			"trace/trace.go": "package trace\nimport \"os\"\n// The golden path for tracing.\nconst envRecord = \"APP_RECORD_TRACES\"\nfunc On() bool { return os.Getenv(envRecord) == \"1\" }\n",
			"r/r_test.go":    "package r\nimport (\n\t\"os\"\n\t\"example.com/m/trace\"\n)\nvar u = os.Getenv(\"UPDATE_SNAPSHOTS\") != \"\"\nvar g = \"testdata/x.golden\"\nvar _ = trace.On\n"},
			[]string{"golden-r"}, []string{"r/r_test.go:6"}, "UPDATE_SNAPSHOTS=1 go test ./r"},
		{"a trailing comment about goldens does not make a helper own them", detectGoldens, map[string]string{
			"go.mod":         goMod,
			"trace/trace.go": "package trace\nimport \"os\"\nconst envRecord = \"APP_RECORD_TRACES\" // unrelated to golden files\nfunc On() bool { return os.Getenv(envRecord) == \"1\" }\n",
			"r/r_test.go":    "package r\nimport (\n\t\"os\"\n\t\"example.com/m/trace\"\n)\nvar u = os.Getenv(\"UPDATE_SNAPSHOTS\") != \"\"\nvar g = \"testdata/x.golden\"\nvar _ = trace.On\n"},
			[]string{"golden-r"}, []string{"r/r_test.go:6"}, "UPDATE_SNAPSHOTS=1 go test ./r"},
		{"a helper that names goldens only in a comment is still the fallback", detectGoldens, map[string]string{
			"go.mod":          goMod,
			"testutil/rec.go": "package testutil\nimport \"os\"\n// Update rewrites golden files.\nvar Update = os.Getenv(\"UPDATE\") == \"1\"\n",
			"api/api_test.go": "package api\nimport \"example.com/m/testutil\"\nvar g = \"testdata/a.golden\"\nvar _ = testutil.Update\n"},
			[]string{"golden-api"}, []string{"api/api_test.go:2"}, "UPDATE=1 go test ./api"},
		{"a sibling file's RECORD switch is not the helper's", detectGoldens, map[string]string{
			"go.mod":               goMod,
			"testutil/cassette.go": "package testutil\nimport \"os\"\nvar X = os.Getenv(\"RECORD_CASSETTES\") == \"1\"\n",
			"testutil/golden.go":   "package testutil\nimport \"os\"\nvar U = os.Getenv(\"UPDATE_GOLDEN\") == \"1\"\n",
			"api/api_test.go":      "package api\nimport \"example.com/m/testutil\"\nvar g = \"testdata/a.golden\"\nvar _ = testutil.X\n"},
			[]string{"golden-api"}, []string{"api/api_test.go:2"}, "UPDATE_GOLDEN=1 go test ./api"},
		{"golden with update flag", detectGoldens, map[string]string{
			"go.mod": goMod, "e/e_test.go": "package e\nimport \"flag\"\nvar u = flag.Bool(\"update\", false, \"rewrite golden files\")\n"},
			[]string{"golden-e"}, []string{"e/e_test.go:3"}, "go test ./e -update"},
		{"cross-run artifact", detectCrossRunArtifacts, map[string]string{
			".github/workflows/ci.yml": workflow("  a:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/upload-artifact@v4\n        with:\n          retention-days: 3\n      - uses: actions/download-artifact@v4\n        with:\n          run-id: 12345\n")},
			[]string{"ci-cross-run-artifact"}, []string{".github/workflows/ci.yml:10"}, "3 day(s)"},
		{"gitleaks over a range with pinned fingerprints", detectGitleaksFingerprints, map[string]string{
			".gitleaksignore":          "# audited\n" + strings.Repeat("a", 40) + ":docs/x.md:generic-api-key:3\n",
			".github/workflows/ci.yml": workflow("  s:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          \"$(go env GOPATH)/bin/gitleaks\" git \\\n            --log-opts=\"$a..$b\" .\n")},
			[]string{"ci-secret-scan-merge-method"}, []string{".gitleaksignore:2"}, "merge commit"},
		{"gitleaks without fingerprints", detectGitleaksFingerprints, map[string]string{
			".github/workflows/ci.yml": workflow("  s:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: gitleaks/gitleaks-action@v2\n")},
			nil, nil, ""},
		{"commit-msg hook without a merge exemption", detectCommitMsgHook, map[string]string{
			".githooks/commit-msg": "#!/bin/sh\ngrep -qE '^(feat|fix)\\(' \"$1\" || exit 1\n"},
			[]string{"commit-msg-merge-subject"}, []string{".githooks/commit-msg:1"}, "gh pr merge --subject"},
		{"commit-msg hook that lets merges through", detectCommitMsgHook, map[string]string{
			".githooks/commit-msg": "#!/bin/sh\ngrep -q '^Merge ' \"$1\" && exit 0\nexit 1\n"},
			nil, nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			facts := tc.detector(LoadRepo(writeRepo(t, tc.files)))
			if tc.want == nil {
				assert.Empty(t, facts)
				return
			}
			if !assert.Equal(t, tc.want, ids(facts)) {
				return
			}
			var all []string
			for _, f := range facts {
				all = append(all, f.Evidence...)
			}
			for _, e := range tc.evidence {
				assert.Contains(t, strings.Join(all, "\n"), e)
			}
			if tc.claim != "" {
				assert.Contains(t, facts[0].Claim, tc.claim)
			}
		})
	}
}

func TestShellWordsAndMakefile(t *testing.T) {
	assert.Equal(t, []string{"go", "test", "-run", "A B", "&", "echo", "x"}, shellWords(`go test -run "A B" && echo x`))
	m := parseMakefile("Makefile", "X := 1\nall: a\n\t$(MAKE) b X=2\na:\n\techo a\nb:\n\techo $(X)\n")
	var got []string
	for _, l := range m.targetLines("all", map[string]bool{}) {
		got = append(got, l.text)
	}
	assert.Equal(t, []string{"echo a", "$(MAKE) b X=2", "echo 1"}, got)
}
