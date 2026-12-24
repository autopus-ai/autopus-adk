package testgate_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/testgate"
)

// project writes files under a new repository root; a workflow is
// .github/workflows/ci.yml running script on pull requests.
func project(t *testing.T, script string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, ".git/HEAD", "ref: refs/heads/main\n")
	if script != "" {
		write(t, root, ".github/workflows/ci.yml", workflow("pull_request:", script))
	}
	for name, text := range files {
		write(t, root, name, text)
	}
	return root
}

func workflow(on, script string) string {
	return "on:\n  " + on + "\njobs:\n  unit:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          " +
		strings.ReplaceAll(script, "\n", "\n          ") + "\n"
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}

func goTests(n int) string {
	var b strings.Builder
	b.WriteString("package p\n\nimport \"testing\"\n")
	for i := range n {
		fmt.Fprintf(&b, "func Test%d(t *testing.T) {}\n", i)
	}
	return b.String()
}

// goProject has a big package, two of 15 tests, and one of 19.
func goProject(t *testing.T, script string) string {
	return project(t, script, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.24\n", "big/big_test.go": goTests(20), "a/a_test.go": goTests(15),
		"b/b_test.go": goTests(15), "edge/edge_test.go": goTests(19),
		"Makefile": "GO ?= go\nARGS = -count=1\n\ntest: vet\n\t@$(GO) test $(ARGS) ./...\nvet:\n\t$(GO) vet ./...\n",
	})
}

func denied(command, dir string) bool { return testgate.Decide(command, dir, nil) != nil }

func TestDecide_GoRunsAgainstCI(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, ci, command string
		want              bool
	}{
		{"whole module", "go test ./...", "go test ./...", true},
		{"no pull request tests", "go vet ./...", "go test ./...", false},
		{"package of 20", "go test ./...", "go test ./big", true},
		{"package of 19", "go test ./...", "go test ./edge", false},
		{"two small packages", "go test ./...", "go test ./a ./b", false},
		{"import path", "go test ./...", "go test example.com/app/big", true},
		{"other module's import path", "go test ./...", "go test example.com/other/...", false},
		{"run filter", "go test ./...", "go test -run TestX ./...", false},
		{"filter that matches all", "go test ./...", "go test -run . ./...", true},
		{"count 1", "go test ./...", "go test -count=1 ./...", true},
		{"count 2", "go test ./...", "go test -count 2 ./...", false},
		{"tag CI lacks", "go test ./...", "go test -tags integration ./...", false},
		{"tag CI has", "go test -tags 'integration e2e' ./...", "go test -tags=integration ./...", true},
		{"race CI lacks", "go test ./...", "go test -race ./...", false},
		{"race CI has", "go test -race ./...", "go test -race ./...", true},
		{"without race CI has", "go test -race ./...", "go test ./...", true},
		{"short CI", "go test -short ./...", "go test ./...", false},
		{"coverage profile", "go test ./...", "go test -coverprofile=c.out ./...", false},
		{"CI measures coverage", "go test -coverprofile=c.out ./...", "go test ./...", true},
		{"compile only", "go test ./...", "go test -c ./big", false},
		{"other platform", "go test ./...", "GOOS=windows go test ./...", false},
		{"CI filters", "go test -run TestX ./...", "go test ./...", false},
		{"CI runs one package", "go test ./big", "go test ./...", false},
		{"partly covered", "go test ./big", "go test ./big ./edge ./...", false},
		{"CI subtree", "go test ./big/...", "go test ./big", true},
		{"CI computes the packages", "go test \"${pkgs[@]}\"", "go test ./...", true},
		{"unknown package here", "go test ./...", "go test $UNSET_PKG_FOR_TEST", false},
		{"unknown cd", "go test ./...", "cd \"$UNSET_DIR_FOR_TEST\" && go test ./...", false},
		{"not a command", "go test ./...", "echo 'go test ./...'; grep -r 'go test ./...' .", false},
		{"here-document data", "go test ./...", "cat > notes <<'E'\ngo test ./...\nE", false},
		{"unterminated quote", "go test ./...", "echo 'go test ./...", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, denied(tc.command, goProject(t, tc.ci)), tc.command)
		})
	}
}

func TestDecide_FollowsIndirectCommands(t *testing.T) {
	t.Parallel()
	root := goProject(t, "go test ./...")
	write(t, root, "deep/doc.go", "package deep\n")
	scripts := t.TempDir()
	write(t, scripts, "run.sh", "#!/bin/bash\nset -e\ncd \"$1\"\ngo test ./...\n")
	write(t, scripts, "lock.sh", "#!/bin/bash\nshift\nexec \"$@\"\n")
	for command, want := range map[string]bool{
		"cd " + root + "/deep && cd .. && go test ./...":                           true,
		"W=" + root + "; (cd /tmp && ls); cd $W && time go test ./... 2>&1 | tail": true,
		"go -C " + root + " test ./...":                                            true,
		"cd " + root + " && sh -c 'go test ./...'":                                 true,
		"cd " + root + " && bash -lc \"go test ./... | tail -5\"":                  true,
		"cd " + root + " && auto disk lease --cpu 4 -- go test ./...":              true,
		"cd " + root + " && " + scripts + "/lock.sh unit nice -n 5 go test ./...":  true,
		"bash " + scripts + "/run.sh " + root:                                      true,
		"bash -n " + scripts + "/run.sh " + root:                                   false,
		"cd " + root + " && make test":                                             true,
		"cd " + root + " && make vet":                                              false,
		"cd " + root + " && P=(./big ./a); go test \"${P[@]}\"":                    true,
		"cd " + root + " && P=(./a ./b); go test \"${P[@]}\"":                      false,
		"(cd " + root + "); go test ./...":                                         false,
	} {
		assert.Equal(t, want, denied(command, scripts), command)
	}
	// A project's own script decides for itself.
	write(t, root, "check.sh", "#!/bin/sh\ngo test ./...\n")
	assert.False(t, denied("./check.sh", root))
}

func TestDecide_ReasonIsKeptAndMustNotBeEmpty(t *testing.T) {
	t.Parallel()
	root := goProject(t, "go test ./...")
	d := testgate.Decide("AUTOPUS_TEST_REASON='flaky failure' go test ./...", root, nil)
	require.NotNil(t, d)
	assert.Equal(t, "flaky failure", d.Reason)
	d = testgate.Decide("AUTOPUS_TEST_REASON=' ' go test ./...", root, nil)
	require.NotNil(t, d)
	assert.Empty(t, d.Reason)
	assert.Contains(t, d.Source, "ci.yml, job unit")
}

func TestDecide_OtherTools(t *testing.T) {
	t.Parallel()
	pkg := `{"scripts":{"test":"npm run prep && NODE_ENV=test vitest run","prep":"node prep.js","test:one":"vitest run src/a.test.ts","e2e":"playwright test"}}`
	for _, tc := range []struct {
		ci, command string
		want        bool
	}{
		{"npm test", "npm test", true},
		{"npm test", "npx vitest run", true},
		{"npm test", "npx vitest run --reporter dot", true},
		{"npm test", "npm test -- src/a.test.ts", false},
		{"npm test", "npm test -- -t login", false},
		{"npm test", "npm run test:one", false},
		{"npm test", "npx vitest run --config other.ts", false},
		{"npm test", "npm run e2e", false},
		{"pnpm e2e", "npx playwright test", true},
		{"pnpm e2e", "npx playwright install", false},
		{"pnpm e2e", "npx playwright test --grep login", false},
		{"pnpm test", "corepack pnpm run test", true},
		{"npx jest --ci", "yarn jest", true},
		{"npx jest --ci", "yarn jest src/a.test.ts", false},
		{"cargo test", "cargo test --quiet", true},
		{"cargo test", "cargo test --lib -- --test-threads=1", true},
		{"cargo test --lib", "cargo test", false},
		{"cargo test", "cargo test parser::", false},
		{"cargo test", "cargo test -p core", false},
		{"cargo test", "cargo test --features slow", false},
		{"cargo test", "cargo test --no-run", false},
		{"cargo test", "cargo build", false},
		{"cargo nextest run", "cargo nextest run", true},
		{"cargo test --manifest-path sub/Cargo.toml", "cd sub && cargo test", true},
		{"cargo test --manifest-path sub/Cargo.toml", "cargo test", false},
		{"pytest -q", "python3 -m pytest tests", true},
		{"uv run pytest", "pytest", true},
		{"pytest", "pytest tests/test_a.py", false},
		{"pytest", "pytest -k login", false},
		{"pytest", "python3 -m mypy .", false},
	} {
		root := project(t, tc.ci, map[string]string{"package.json": pkg, "sub/Cargo.toml": ""})
		assert.Equal(t, tc.want, denied(tc.command, root), "CI %q, command %q", tc.ci, tc.command)
	}
}

func TestDecide_OtherCoverIsAskedOnlyWithoutCI(t *testing.T) {
	t.Parallel()
	asked := 0
	hook := func(root string) []testgate.Cover {
		asked++
		return testgate.Planned([]string{"go", "test", "-json", "./big"}, root, "the Stop hook")
	}
	root := goProject(t, "")
	d := testgate.Decide("go test ./big", root, hook)
	require.NotNil(t, d)
	assert.Equal(t, "the Stop hook", d.Source)
	assert.Nil(t, testgate.Decide("go test ./...", root, hook), "the hook runs the changed package only")
	asked = 0
	require.NotNil(t, testgate.Decide("go test ./big", goProject(t, "go test ./..."), hook))
	assert.Zero(t, asked)
}

func TestDecide_MutationLoops(t *testing.T) {
	t.Parallel()
	root, scripts := goProject(t, ""), t.TempDir()
	write(t, scripts, "m.sh", "mut() { cp $1 a.go; go test -run TestX ./a; }\nmut m1\nmut m2\nmut m3\n")
	for command, want := range map[string]bool{
		"for m in 1 2; do cp mutant$m.go a.go; go test -run TestX ./a; done": true,
		"bash " + scripts + "/m.sh":                                                             true,
		"# one mutant by hand\ngo test -run TestX ./a":                                          false,
		"for op in - x; do sed \"s/+/$op/\" o.go > a/a.go; go test -run TestX ./a; done":        true,
		"for p in a b; do go test -run TestX ./$p; done":                                        false,
		"for i in 1 2; do psql -c 'select 1 from mutation_cards'; go test -run TestX ./a; done": false,
		"for m in mutant1; do cargo test $m; done":                                              false,
	} {
		d := testgate.Decide(command, root, nil)
		assert.Equal(t, want, d != nil && d.Mutation, command)
	}
}

func TestCI_ReadsOnlyWhatAPullRequestRuns(t *testing.T) {
	t.Parallel()
	const step = "    steps:\n      - run: go test ./...\n"
	job := func(extra string) string { return "on: pull_request\njobs:\n  unit:\n" + extra + step }
	for name, tc := range map[string]struct {
		text string
		want bool
	}{
		"pull request":        {job(""), true},
		"event list":          {"on: [push, pull_request]\njobs:\n  unit:\n" + step, true},
		"merge queue":         {"on: merge_group\njobs:\n  unit:\n" + step, true},
		"push only":           {"on:\n  push:\n    branches: [main]\njobs:\n  unit:\n" + step, false},
		"schedule only":       {"on:\n  schedule:\n    - cron: '0 0 * * *'\njobs:\n  unit:\n" + step, false},
		"closed only":         {"on:\n  pull_request:\n    types: [closed]\njobs:\n  unit:\n" + step, false},
		"job for push":        {job("    if: github.event_name == 'push'\n"), false},
		"job for either":      {job("    if: github.event_name == 'push' || github.event_name == 'pull_request'\n"), true},
		"job not for PR":      {job("    if: ${{ github.event_name != 'pull_request' }}\n"), false},
		"disabled job":        {job("    if: false\n"), false},
		"may fail":            {job("    continue-on-error: true\n"), false},
		"paths with the code": {"on:\n  pull_request:\n    paths: ['big/**', '**/*.go']\njobs:\n  unit:\n" + step, true},
		"paths elsewhere":     {"on:\n  pull_request:\n    paths: ['docs/**']\njobs:\n  unit:\n" + step, false},
		"paths-ignore docs":   {"on:\n  pull_request:\n    paths-ignore: ['docs/**']\njobs:\n  unit:\n" + step, true},
		"other directory":     {job("    defaults:\n      run:\n        working-directory: docs\n"), false},
		"malformed":           {"on: pull_request\njobs:\n  unit: [\n", false},
		"declared": {"on: pull_request\njobs:\n  unit:\n    steps:\n      - run: |\n          # autopus:covers go test ./...\n" +
			"          ./build-the-command\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := goProject(t, "")
			write(t, root, "docs/go.mod", "module example.com/docs\n")
			write(t, root, ".github/workflows/ci.yml", tc.text)
			assert.Equal(t, tc.want, denied("go test ./...", root))
		})
	}
}

func TestCI_FollowsReusableWorkflowsAndScripts(t *testing.T) {
	t.Parallel()
	root := goProject(t, "")
	write(t, root, ".github/workflows/ci.yml", "on: pull_request\njobs:\n  call:\n    uses: ./.github/workflows/unit.yml\n")
	write(t, root, ".github/workflows/unit.yml", workflow("workflow_call:", "bash scripts/unit.sh ./big"))
	write(t, root, "scripts/unit.sh", `#!/bin/bash
cd "$(dirname "$0")/.."
args=(test "$1" -count=1)
if [ -n "${2:-}" ]; then
  args+=(-run "$2")
fi
args+=(-run "${2:-}")
go "${args[@]}"
`)
	assert.True(t, denied("go test ./big", root))
	assert.False(t, denied("go test ./...", root), "the script is called for one package")
	write(t, root, ".github/workflows/unit.yml", workflow("workflow_call:", "bash scripts/unit.sh ./big TestOne"))
	assert.False(t, denied("go test ./big", root), "the script is called with a filter")
}
