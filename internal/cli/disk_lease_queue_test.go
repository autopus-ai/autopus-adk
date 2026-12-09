package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/diskspace"
)

// holdIdentityLease holds a 1 GiB lease recorded for session and target.
func holdIdentityLease(t *testing.T, session, target string) {
	t.Helper()
	state, err := openDiskState()
	require.NoError(t, err)
	a, err := diskspace.Admit(context.Background(), state, diskspace.AdmitRequest{
		Free: func() (int64, error) { return gib(50), nil }, FloorBytes: gib(10), NeedBytes: gib(1),
		Label: "cargo-test", PID: os.Getpid(), Now: diskNow().Add(-3 * time.Minute), Session: session, Target: target})
	require.NoError(t, err)
	require.True(t, a.Admitted())
	t.Cleanup(a.Lease.Release)
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(path, 0o700))
	real, err := filepath.EvalSymlinks(path)
	require.NoError(t, err)
	return real
}

// A second disk lease from the same session for the same target is refused
// at once with exit 4, names the first, and says to wait for it; another
// session, another target, and the override all run.
func TestDiskLease_DuplicateSessionTargetRefused(t *testing.T) {
	dir := leaseProject(t, "")
	target := resolved(t, filepath.Join(dir, "target"))
	holdIdentityLease(t, "session-one-1234", target)
	marker := filepath.Join(dir, "ran")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one-1234")
	t.Setenv(envCargoTargetDir, target)

	dup := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "1", "--wait", "1h", "--", "touch", marker)
	assert.Equal(t, 4, dup.code, dup.stderr)
	assert.Contains(t, dup.stderr, "disk lease: this session already has a lease running for "+target+": pid "+
		strconv.Itoa(os.Getpid())+`, label "cargo-test", running 3m0s; the command did not run: wait for that `+
		`lease to finish, or set AUTOPUS_LEASE_ALLOW_DUPLICATE=1 to queue another`)

	// A CPU-only lease of the same session and target is never a duplicate.
	cpu := runDiskCLI(t, "disk", "lease", "--dir", dir, "--cpu", "1", "--", "touch", marker)
	assert.Equal(t, 0, cpu.code, cpu.stderr)
	assert.FileExists(t, marker)
	require.NoError(t, os.Remove(marker))
	assert.NoFileExists(t, marker)

	t.Setenv(envCargoTargetDir, "other-target")
	other := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "1", "--", "touch", marker)
	assert.Equal(t, 0, other.code, "another target runs: %s", other.stderr)
	assert.FileExists(t, marker)

	t.Setenv(envCargoTargetDir, target)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-two")
	assert.Equal(t, 0, runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "1", "--", "true").code)

	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one-1234")
	t.Setenv(envLeaseAllowDuplicate, "1")
	allowed := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "1", "--", "true")
	assert.Equal(t, 0, allowed.code, allowed.stderr)
}

// The session is CLAUDE_CODE_SESSION_ID, else CODEX_THREAD_ID, else none;
// the target is CARGO_TARGET_DIR (relative to the working directory, as
// cargo reads it), else the project directory; a request inside a leased
// command is never a duplicate.
func TestLeaseIdentity_Sources(t *testing.T) {
	base := resolved(t, t.TempDir())
	project := resolved(t, filepath.Join(base, "p"))
	cwd := resolved(t, filepath.Join(base, "elsewhere"))
	prev := leaseGetwd
	leaseGetwd = func() (string, error) { return cwd, nil }
	t.Cleanup(func() { leaseGetwd = prev })
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }

	var req leaseRequest
	require.NoError(t, leaseIdentity(getenv, project, &req))
	assert.Equal(t, leaseRequest{target: project}, req, "no session variable, no session")

	env["CODEX_THREAD_ID"] = "codex-thread"
	env[envCargoTargetDir] = "build"
	env[envLeaseAllowDuplicate] = "true"
	req = leaseRequest{}
	require.NoError(t, leaseIdentity(getenv, project, &req))
	assert.Equal(t, leaseRequest{session: "codex-thread", target: filepath.Join(cwd, "build"), allowDuplicate: true}, req)

	env["CLAUDE_CODE_SESSION_ID"] = "claude-session"
	delete(env, envLeaseAllowDuplicate)
	req = leaseRequest{}
	require.NoError(t, leaseIdentity(getenv, project, &req))
	assert.Equal(t, "claude-session", req.session, "Claude Code's variable wins")
	assert.False(t, req.allowDuplicate, "positive control: a top-level request is checked")
	env[envLeaseParentPID] = "42"
	require.NoError(t, leaseIdentity(getenv, project, &req))
	assert.True(t, req.allowDuplicate, "a request inside a leased command is nested")
}

// A target that does not exist yet resolves to the same path it will have
// once the first build creates it, through symlinked parents too.
func TestResolveExisting_MissingTarget(t *testing.T) {
	real := resolved(t, t.TempDir())
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(real, link))
	missing := filepath.Join(link, "target", "debug")
	before := resolveExisting(missing)
	assert.Equal(t, filepath.Join(real, "target", "debug"), before)
	require.NoError(t, os.MkdirAll(missing, 0o700))
	assert.Equal(t, before, resolveExisting(missing))
}

// The leased command learns the wrapper's pid, so a lease requested inside
// it is known to be nested and not refused as a duplicate.
func TestDiskLease_ExportsParentPID(t *testing.T) {
	dir := leaseProject(t, "")
	out := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "1", "--", "sh", "-c", "echo $"+envLeaseParentPID)
	assert.Equal(t, 0, out.code, out.stderr)
	assert.Equal(t, strconv.Itoa(os.Getpid())+"\n", out.stdout)
}

// A disk waiter says where it stands in the disk queue, and the timeout
// line counts the waiters ahead.
func TestDiskLease_WaitReportsDiskQueuePosition(t *testing.T) {
	dir := leaseProject(t, "  lease: {reclaim_on_shortage: false}\n")
	holdLease(t, gib(30))
	state, err := openDiskState()
	require.NoError(t, err)
	ahead, err := diskspace.Admit(context.Background(), state, diskspace.AdmitRequest{
		Free: func() (int64, error) { return gib(50), nil }, FloorBytes: gib(10), NeedBytes: gib(15),
		Label: "ahead", PID: os.Getpid(), Now: diskNow()})
	require.NoError(t, err)
	require.NotNil(t, ahead.Ticket)
	t.Cleanup(ahead.Ticket.Release)
	clock := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	prevNow, prevSleep := diskNow, diskLeaseSleep
	diskNow = func() time.Time { return clock }
	diskLeaseSleep = func(_ context.Context, d time.Duration) { clock = clock.Add(d) }
	t.Cleanup(func() { diskNow, diskLeaseSleep = prevNow, prevSleep })

	out := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "5", "--wait", "12s", "--label", "mine", "--", "true")
	assert.Equal(t, 3, out.code, out.stderr)
	assert.Equal(t, "disk lease: mine waiting at position 2 in the disk queue (1 ahead)\n"+
		"disk lease: 5.0 GiB needed above the floor, 10.0 GiB available after 30.0 GiB reserved by 1 leases, "+
		"1 disk waiters ahead; waited 12s\n", out.stderr, "printed once, not on every poll")
}

// A need beyond the file system minus the floor is refused at once.
func TestDiskLease_NeedThatNeverFitsIsRefused(t *testing.T) {
	dir := leaseProject(t, "")
	withDiskFreeFunc(t, func(string) (diskspace.Space, error) {
		return diskspace.Space{AvailBytes: gib(50), BlockUnit: 4096, Mount: "/fixture", TotalBytes: gib(100)}, nil
	})
	never := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "95", "--wait", "1h", "--", "true")
	assert.Equal(t, 1, never.code)
	assert.Contains(t, never.stderr, "exceeds the file system's 100.0 GiB, so it could never start")
	fits := runDiskCLI(t, "disk", "lease", "--dir", dir, "--need", "30", "--", "true")
	assert.Equal(t, 0, fits.code, fits.stderr)
}

// Status shows the session (short) and target of leases and waiters, and
// a disk waiter's place in the disk queue; a lease without them shows none.
func TestDiskLease_StatusTextShowsSessionAndTarget(t *testing.T) {
	var buf bytes.Buffer
	now := diskNow()
	writeLeaseStatusText(&buf, []diskspace.LeaseInfo{
		{PID: 11, Label: "cargo", NeedBytes: gib(8), Started: now, Session: "abcdef0123456789", Target: "/w/target"},
		{PID: 12, Label: "old", NeedBytes: gib(2), Started: now},
	}, []diskspace.LeaseInfo{
		{PID: 13, Label: "make", CPUs: 2, Seq: 1, Started: now},
		{PID: 14, Label: "cargo2", NeedBytes: gib(8), Seq: 2, Started: now, Session: "fedcba9876543210", Target: "/w/t2"},
	}, 8)
	text := buf.String()
	assert.Contains(t, text, "disk lease: 8.0 GiB for cargo (pid 11, 0s); session abcdef01, target /w/target\n")
	assert.Contains(t, text, "disk lease: 2.0 GiB for old (pid 12, 0s)\n", "no session, no tail")
	assert.Contains(t, text, "lease waiter 2: 8.0 GiB disk for cargo2 (pid 14, disk queue 1, waiting 0s); session fedcba98, target /w/t2\n")
	assert.Contains(t, text, "cpu slots: 0 of 8 reserved, 1 waiting\n", "a disk waiter is not a CPU waiter")
}

// Status names a waiter's disk need and disk-queue place when it asks for
// CPU and disk both.
func TestDiskLease_StatusTextMixedWaiter(t *testing.T) {
	var buf bytes.Buffer
	now := diskNow()
	writeLeaseStatusText(&buf, nil, []diskspace.LeaseInfo{
		{PID: 13, Label: "both", CPUs: 1, NeedBytes: gib(4), Priority: "ci", Seq: 1, Started: now},
		{PID: 14, Label: "disk", NeedBytes: gib(2), Seq: 2, Started: now},
	}, 8)
	text := buf.String()
	assert.Contains(t, text, "lease waiter 1: 1 CPUs, 4.0 GiB disk for both (pid 13, ci, disk queue 1, waiting 0s)\n")
	assert.Contains(t, text, "lease waiter 2: 2.0 GiB disk for disk (pid 14, disk queue 2, waiting 0s)\n")
}
