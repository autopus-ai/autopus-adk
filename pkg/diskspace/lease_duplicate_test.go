package diskspace

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func identityReq(session, target string, now time.Time) AdmitRequest {
	req := diskReq(GiB, "cargo", nil, now)
	req.Free = freeOf(500 * GiB)
	req.Session, req.Target = session, target
	return req
}

// A second request from the same session for the same target is refused
// while the first runs or waits; a different session or target, a file
// without the fields, and the override are all allowed.
func TestAdmit_DuplicateSessionTargetIsRefused(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	first := admitReq(t, dir, identityReq("sess-a", "/w/target", queueNow))
	require.True(t, first.Admitted())

	_, err := AdmitIn(context.Background(), dir, identityReq("sess-a", "/w/target", queueNow.Add(90*time.Second)))
	var dup *DuplicateLeaseError
	require.True(t, errors.As(err, &dup), "same session and target is refused: %v", err)
	assert.False(t, dup.Waiting)
	assert.Equal(t, os.Getpid(), dup.Existing.PID)
	assert.Contains(t, err.Error(), "running for /w/target")
	assert.Contains(t, err.Error(), `label "cargo", running 1m30s`)

	for name, req := range map[string]AdmitRequest{
		"other session": identityReq("sess-b", "/w/target", queueNow),
		"other target":  identityReq("sess-a", "/w/other", queueNow),
		"no session":    identityReq("", "/w/target", queueNow),
	} {
		a, err := AdmitIn(context.Background(), dir, req)
		require.NoError(t, err, name)
		require.True(t, a.Admitted(), name)
		a.Lease.Release()
	}
	override := identityReq("sess-a", "/w/target", queueNow)
	override.AllowDuplicate = true
	a := admitReq(t, dir, override)
	require.True(t, a.Admitted(), "the override skips the check")
	a.Lease.Release()
	first.Lease.Release()

	// A file written before the fields existed carries neither: allowed.
	old, err := createLease(dir, LeaseInfo{PID: os.Getpid(), Label: "old", NeedBytes: GiB, Started: queueNow})
	require.NoError(t, err)
	a = admitReq(t, dir, identityReq("sess-a", "/w/target", queueNow))
	require.True(t, a.Admitted(), "an old lease without session and target never matches")
	// Positive control in the same dir: the new lease now matches.
	_, err = AdmitIn(context.Background(), dir, identityReq("sess-a", "/w/target", queueNow))
	require.True(t, errors.As(err, &dup))
	a.Lease.Release()
	old.Release()
}

// A queued request of the same session and target is a duplicate too.
func TestAdmit_DuplicateOfAWaiterIsRefused(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(35*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())
	defer holder.Lease.Release()
	req := identityReq("sess-a", "/w/target", queueNow)
	req.Free = freeOf(50 * GiB)
	req.NeedBytes = 10 * GiB
	waiter := admitReq(t, dir, req)
	require.NotNil(t, waiter.Ticket)

	req.Now = queueNow.Add(2 * time.Minute)
	_, err := AdmitIn(context.Background(), dir, req)
	var dup *DuplicateLeaseError
	require.True(t, errors.As(err, &dup), "%v", err)
	assert.True(t, dup.Waiting)
	assert.Contains(t, err.Error(), "waiting 2m0s")
	// The waiter itself, retrying with its ticket, is not its own duplicate.
	req.Ticket = waiter.Ticket
	_, err = AdmitIn(context.Background(), dir, req)
	require.NoError(t, err)
}

// Only disk requests are checked, and only against disk leases and
// waiters: CPU-only leases of one session and target run side by side.
func TestAdmit_DuplicateIgnoresCPUOnlyLeases(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	cpuReq := func() AdmitRequest {
		return AdmitRequest{CPUs: 1, CPUSlots: 8, Label: "lint", PID: os.Getpid(), Now: queueNow,
			Session: "sess-a", Target: "/w/target"}
	}
	first := admitReq(t, dir, cpuReq())
	require.True(t, first.Admitted())
	second := admitReq(t, dir, cpuReq())
	require.True(t, second.Admitted(), "a CPU-only request is never a duplicate")
	disk := admitReq(t, dir, identityReq("sess-a", "/w/target", queueNow))
	require.True(t, disk.Admitted(), "a CPU-only lease does not count against a disk request")

	// Positive control: with a disk lease of the same session and target
	// live, the next disk request is refused, a CPU-only one still is not.
	_, err := AdmitIn(context.Background(), dir, identityReq("sess-a", "/w/target", queueNow))
	var dup *DuplicateLeaseError
	require.True(t, errors.As(err, &dup), "%v", err)
	third := admitReq(t, dir, cpuReq())
	require.True(t, third.Admitted())
	for _, a := range []Admission{first, second, disk, third} {
		a.Lease.Release()
	}
}
