package testgate_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/testgate"
)

// Text handed to another command is not run, whatever quotes it holds.
func TestDecide_MessageTextIsNotACommand(t *testing.T) {
	t.Parallel()
	root := goProject(t, "go test ./...")
	const body = "\"$(cat <<'EOF'\nfix: handle \"quoted\" words, (1) and 2)\n\nIt's checked: `go test ./...` passed.\nEOF\n)\""
	for _, command := range []string{
		"git commit -m " + body, "gh pr create --title \"a (b)\" --body " + body,
		"echo \"a $(printf '%s' \"go test ./... )\") b\"",
	} {
		assert.Empty(t, testgate.Parse(command, root).Runs, command)
		assert.True(t, denied(command+"\ngo test ./...", root), "what follows is still read: %s", command)
		out, err := exec.Command("bash", "-n", "-c", command).CombinedOutput()
		require.NoError(t, err, "the fixture is valid shell: %s", out)
	}
	assert.True(t, denied("echo \"$(cd . && go test ./... 2>&1 | tail -\"3\")\"", root), "a quoted substitution does run")
}

// The expected runs are what `make -n` prints for the same arguments.
func TestDecide_MakeArguments(t *testing.T) {
	t.Parallel()
	const rule = "PKG ?= ./...\nTAGS = \n\ntest:\n\tgo test $(FLAGS) $(TAGS) $(PKG)\n"
	root := goProject(t, "go test ./...")
	write(t, root, "Makefile", rule)
	write(t, root, "other.mk", strings.Replace(rule, "./...", "./edge", 1))
	write(t, root, "tools/Makefile", "test:\n\tcd .. && go test -run TestX ./...\n")
	for command, want := range map[string]string{
		"make test":                       "go test ./...",
		"make test PKG=./edge":            "go test ./edge",
		"PKG=./edge make test":            "go test ./edge",
		"TAGS=-short make test":           "go test ./...",
		"make test FLAGS='-run TestX'":    "go test -run TestX ./...",
		"make -Ctools test":               "go test -run TestX ./...",
		"make --directory=tools test":     "go test -run TestX ./...",
		"make -C tools test":              "go test -run TestX ./...",
		"make --file=other.mk test":       "go test ./edge",
		"make -f other.mk test PKG=./big": "go test ./big",
	} {
		runs := testgate.Parse(command, root).Runs
		require.Len(t, runs, 1, command)
		assert.Equal(t, want, strings.Join(strings.Fields(runs[0].Match), " "), command)
		dry := exec.Command("sh", "-c", strings.Replace(command, "make", "make -n", 1))
		dry.Dir = root
		out, err := dry.CombinedOutput()
		require.NoError(t, err, string(out))
		assert.Contains(t, strings.Join(strings.Fields(string(out)), " "), want, "make agrees: %s", command)
	}
}

func TestDecide_RunsThatAreNotRepeats(t *testing.T) {
	t.Setenv("TESTGATE_PKGS", "./edge")
	root := goProject(t, "go test ./...")
	write(t, root, "package.json", `{"scripts":{"test":"go test ./..."}}`)
	write(t, root, "mainonly/a_test.go", goTests(19)+"func TestMain(m *testing.M) {}\n")
	write(t, root, "tagged/a_test.go", goTests(15))
	write(t, root, "tagged/b_test.go", "//go:build integration\n\n"+strings.ReplaceAll(goTests(15), "func Test", "func TestI"))
	for _, command := range []string{
		"go test ./mainonly", "go test ./tagged",
		"export GOFLAGS=-tags=integration; go test ./...", "GOFLAGS=-tags=integration go test ./...",
		"export GOOS=linux; go test ./...", "go test ${TESTGATE_PKGS:-./...}", "bun test",
		"go test -skip . ./...", "go test -test.run=TestX ./...", "for i in 1 2 3; do go test ./... || break; done",
	} {
		assert.False(t, denied(command, root), command)
	}
	for _, command := range []string{
		"GOFLAGS=-count=1 go test ./...", "npm test", "gotestsum -- ./...", "go test ${UNSET_FOR_TESTGATE:-./...}",
		"cd big && cd \"$(git rev-parse --show-toplevel)\" && go test ./...",
	} {
		assert.True(t, denied(command, root), command)
	}
}

func TestDecide_LoopsThatChangeNoSource(t *testing.T) {
	t.Parallel()
	root := goProject(t, "")
	for _, command := range []string{
		"for p in ./pkg/qa/mutate ./a; do go test -count=1 $p; done",
		"for q in query mutation; do go test -run \"TestResolver/$q\" ./big; done",
		"for v in base head; do go test -overlay $v.json -run TestProbe ./a; done",
		"for v in one two; do cp probe_test.go $v/a_test.go; go test -run TestX ./a; done",
		"cp fix.go a/a.go; for i in 1 2 3; do go test -run TestX ./a; done",
	} {
		assert.Nil(t, testgate.Decide(command, root, nil), command)
	}
	d := testgate.Decide("for m in 1 2; do git checkout a; python3 mutate.py $m; go test -run TestX ./a; done", root, nil)
	require.NotNil(t, d)
	assert.True(t, d.Mutation)
}

func TestCI_LeavesOutWhatAPullRequestMayNotRun(t *testing.T) {
	t.Parallel()
	job := func(extra, run string) string {
		return "on: pull_request\njobs:\n  unit:\n" + extra + "    steps:\n      - run: |\n          " +
			strings.ReplaceAll(run, "\n", "\n          ") + "\n"
	}
	const all = "go test ./..."
	for name, tc := range map[string]struct {
		text string
		want bool
	}{
		"main only":           {job("    if: github.ref == 'refs/heads/main'\n", all), false},
		"tags only":           {job("    if: startsWith(github.ref, 'refs/tags/')\n", all), false},
		"labelled":            {job("    if: contains(github.event.pull_request.labels.*.name, 'full')\n", all), false},
		"after a failure":     {job("    if: failure()\n", all), false},
		"changed and running": {job("    if: ${{ !cancelled() && needs.changes.outputs.go == 'true' }}\n", all), true},
		"PR or main":          {job("    if: github.event_name == 'pull_request' || github.ref == 'refs/heads/main'\n", all), true},
		"branch of a script":  {job("", "if [ \"$GITHUB_EVENT_NAME\" = push ]; then\n  go test ./...\nelse\n  go test -short ./...\nfi"), false},
		"case":                {job("", "case \"$1\" in\n  unit) go test ./... ;;\nesac"), false},
		"function":            {job("", "unit() {\n  go test ./...\n}\necho skipped"), false},
		"after a branch":      {job("", "if [ -n \"$X\" ]; then\n  echo x\nfi\ngo test ./..."), true},
		"ignored failure":     {job("", "go test ./... | tee log || true"), false},
		"checked failure":     {job("", "go test ./... || exit 1"), true},
		"short by env":        {job("    env:\n      GOFLAGS: -short\n", all), false},
		"tags by env":         {job("    env:\n      GOFLAGS: -race\n", all), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := goProject(t, "")
			write(t, root, ".github/workflows/ci.yml", tc.text)
			assert.Equal(t, tc.want, denied(all, root))
		})
	}
}

func TestDecide_OddScriptsAreCheapAndAllowed(t *testing.T) {
	t.Parallel()
	root, scripts := goProject(t, "go test ./..."), t.TempDir()
	fifo := filepath.Join(scripts, "pipe.sh")
	require.NoError(t, exec.Command("mkfifo", fifo).Run())
	self := filepath.Join(scripts, "self.sh")
	other := filepath.Join(scripts, "other.sh")
	write(t, scripts, "self.sh", "#!/bin/sh\n"+strings.Repeat("sh "+other+"\n", 40))
	write(t, scripts, "other.sh", "#!/bin/sh\n"+strings.Repeat("sh "+self+"\n", 40))
	write(t, root, "package.json", `{"scripts":{"a":"npm run b; npm run b; npm run b","b":"npm run a; npm run a; npm run a"}}`)
	write(t, root, "loop.mk", "a: b\n\t$(MAKE) a\nb: a\n\tmake b\n")
	for _, command := range []string{"bash " + fifo, fifo + " --help", "sh " + self, "npm run a", "make -f loop.mk a"} {
		start := time.Now()
		assert.False(t, denied(command, root), command)
		assert.Less(t, time.Since(start), 3*time.Second, command)
	}
}
