package projctx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func memoryIncident(name, typ, body string) harnessfb.Incident {
	content := "---\nname: " + name + "\ndescription: " + strings.SplitN(body, "\n", 2)[0] + "\nmetadata:\n  type: " + typ + "\n---\n\n" + body + "\n"
	return harnessfb.Incident{Kind: harnessfb.IncidentMemory, At: day, Path: "/cfg/projects/-w/memory/" + name + ".md", Content: content}
}

func block(cmd, reason, kind string, at time.Time) harnessfb.Incident {
	return harnessfb.Incident{Kind: harnessfb.IncidentStopBlock, At: at, Command: cmd, BlockKind: kind,
		Reason: reason}
}

// AC-1, AC-2, AC-5, F3: a project memory that names this repository
// specifically becomes a pending proposal with its origin; personal and
// workflow memories, memories naming a path outside the repository (an
// absolute path, ~ or $HOME), memories naming only what every project has,
// and memories about another repository beside it do not; nothing is
// admitted without a person.
func TestHarvest_Memory(t *testing.T) {
	ws := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(ws, "billing-svc", ".git"), 0o755))
	root := filepath.Join(ws, "mine")
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	for rel, text := range map[string]string{"go.mod": goMod, "e2e/e2e_test.go": "package e2e\n", "Makefile": "build:\n\tgo build\n",
		"README.md": "# x\n", "scripts/test.sh": "go test ./...\n"} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644))
	}
	s, err := Open(t.Context(), root)
	require.NoError(t, err)
	local := []string{"/home/someone"}
	res, err := s.HarvestIncidents([]harnessfb.Incident{
		memoryIncident("e2e-needs-binary", "project", "The e2e tests in e2e/ must run after `make build`; they exec the built binary."),
		memoryIncident("short-answers", "user", "The user prefers short answers about e2e/ files."),
		memoryIncident("review-once", "feedback", "Review once per change; see e2e/e2e_test.go."),
		memoryIncident("tool-path", "project", "The linter for e2e/ lives at /opt/homebrew/bin/golangci-lint on this machine."),
		memoryIncident("gotestsum", "reference", "gotestsum is installed in ~/go/bin on this Mac; scripts/test.sh needs ~/go/bin on PATH."),
		memoryIncident("app-bundle", "project", "e2e/ drives ~/Applications/Synth.app and reads ~/Library/Application Support/Synth."),
		memoryIncident("home-cache", "reference", "e2e/ caches in $HOME/.cache/e2e."),
		memoryIncident("generic", "project", "The README.md and Makefile describe the build."),
		memoryIncident("other-repo", "project", "billing-svc keeps its migrations apart; see its README.md."),
		memoryIncident("elsewhere", "project", "The billing service retries three times."),
	}, HarvestParams{Session: "s1", Local: local, Now: day})
	require.NoError(t, err)
	require.Equal(t, []string{"memory-e2e-needs-binary"}, ids(res.Proposed.Recorded))
	f := res.Proposed.Recorded[0]
	assert.Equal(t, SourceMemory, f.Source)
	assert.Equal(t, "memory: e2e-needs-binary.md written 2026-12-01T09:00:00Z", f.Evidence[0])
	assert.Contains(t, f.Evidence, "e2e")
	assert.Equal(t, RungEnforce, f.Rung, "a stated prerequisite can be enforced")
	assert.Equal(t, map[string]int{"personal or workflow memory": 2, "machine-specific": 4,
		"names nothing distinctive in this repository": 2, "about another repository": 1}, res.Skipped)

	approved, _ := s.Approved()
	assert.Empty(t, approved, "a harvested fact waits for a person")
	_, err = s.Approve("memory-e2e-needs-binary", AdmittedByPerson, day)
	require.NoError(t, err)
	approved, _ = s.Approved()
	assert.Equal(t, []string{"memory-e2e-needs-binary"}, ids(approved))
}

// An edit of a memory file is read from the file on disk; a link is refused.
func TestHarvest_MemoryEditReadsTheFile(t *testing.T) {
	s := gitRepo(t, map[string]string{"go.mod": goMod, "db/db.go": "package db\n"})
	dir := filepath.Join(t.TempDir(), "projects", "-w", "memory")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	in := memoryIncident("db", "project", "Tests in db/ need a database.")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "db.md"), []byte(in.Content), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(dir, "db.md"), filepath.Join(dir, "link.md")))
	res, err := s.HarvestIncidents([]harnessfb.Incident{
		{Kind: harnessfb.IncidentMemory, At: day, Path: filepath.Join(dir, "db.md")},
		{Kind: harnessfb.IncidentMemory, At: day, Path: filepath.Join(dir, "link.md")},
	}, HarvestParams{Session: "s1", Now: day})
	require.NoError(t, err)
	assert.Equal(t, []string{"memory-db"}, ids(res.Proposed.Recorded))
	assert.Equal(t, 1, res.Skipped["memory file unreadable"])
}

// AC-3, F5: a Stop block that ran out of the budget becomes a proposal
// at once; workflow blocks never; a failure only once the same failing
// tests with the same message blocked a second session. A test failing on
// a missing file is a failure, not an environment problem, and different
// failures of one command stay apart.
func TestHarvest_StopBlocks(t *testing.T) {
	s := gitRepo(t, nil)
	slow := "Verification failed: `go test -json ./internal/big` (did not finish within the 7m it had of the 8m budget).\nok"
	fileFail := "Verification failed: `go test -json ./pkg/a` (exit status 1).\n--- FAIL: TestLoad (0.00s)\n    a_test.go:9: open x.yaml: file does not exist"
	otherFail := "Verification failed: `go test -json ./pkg/a` (exit status 1).\n--- FAIL: TestSum (0.00s)\n    a_test.go:20: want 2, got 3"
	p := HarvestParams{Session: "s1", Now: day}
	res, err := s.HarvestIncidents([]harnessfb.Incident{
		block("auto verify stop", slow, "verify-other", day),
		block("auto verify language", "Write in Korean.", "language", day),
		block("auto verify stop", "Verification round owed.", "followup", day),
		block("auto verify stop", fileFail, "verify", day),
	}, p)
	require.NoError(t, err)
	assert.Equal(t, []string{"stop-block-slow-go-test-json-internal-big"}, ids(res.Proposed.Recorded))
	assert.Equal(t, SourceStopBlock, res.Proposed.Recorded[0].Source)
	assert.Equal(t, RungEnforce, res.Proposed.Recorded[0].Rung)
	assert.Equal(t, 2, res.Skipped["workflow block"])
	assert.Equal(t, 1, res.Skipped["failure seen in one session"], "a missing file in a test is not an environment fact")

	p.Session = "s2"
	res, err = s.HarvestIncidents([]harnessfb.Incident{block("auto verify stop", otherFail, "verify", day)}, p)
	require.NoError(t, err)
	assert.Empty(t, res.Proposed.Recorded, "another failure of the same command is not the same cause")
	res, err = s.HarvestIncidents([]harnessfb.Incident{block("auto verify stop", fileFail, "verify", day)}, p)
	require.NoError(t, err)
	require.Len(t, res.Proposed.Recorded, 1)
	f := res.Proposed.Recorded[0]
	assert.Contains(t, f.Claim, "TestLoad in `go test -json ./pkg/a` blocked the Stop hook with the same failure in more than one session")
	assert.NotContains(t, f.Claim, "base branch")
}

// A memory written twice is one proposal, as last written; a dry run
// records nothing.
func TestHarvest_SameMemoryTwiceIsOne(t *testing.T) {
	s := gitRepo(t, map[string]string{"go.mod": goMod, "db/db.go": "package db\n"})
	first := memoryIncident("db", "project", "Tests in db/ need a database.")
	second := memoryIncident("db", "project", "Tests in db/ need a database and a migration.")
	second.At = day.Add(time.Minute)
	res, err := s.HarvestIncidents([]harnessfb.Incident{first, second}, HarvestParams{Session: "s1", Now: day, DryRun: true})
	require.NoError(t, err)
	require.Equal(t, []string{"memory-db"}, ids(res.Proposed.Recorded))
	assert.Contains(t, res.Proposed.Recorded[0].Claim, "migration")
	pending, _ := s.Pending()
	assert.Empty(t, pending, "a dry run records nothing")
}
