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

var queueNow = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

// diskReq is a disk-only request against 50 GiB free and a 10 GiB floor,
// so 40 GiB can be reserved.
func diskReq(need int64, label string, ticket *Ticket, now time.Time) AdmitRequest {
	return AdmitRequest{Free: freeOf(50 * GiB), FloorBytes: 10 * GiB, NeedBytes: need, Label: label,
		PID: os.Getpid(), Now: now, Ticket: ticket}
}

func admitReq(t *testing.T, dir LeaseDir, req AdmitRequest) Admission {
	t.Helper()
	a, err := AdmitIn(context.Background(), dir, req)
	require.NoError(t, err)
	return a
}

// Two disk-only waiters are admitted in arrival order: once space frees,
// the later one is held back while the earlier still waits, even though
// the space would fit it, and starts after the earlier one is admitted.
func TestAdmitDisk_WaitersAreServedInArrivalOrder(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())

	early := admitReq(t, dir, diskReq(15*GiB, "early", nil, queueNow.Add(time.Second)))
	require.False(t, early.Admitted())
	require.NotNil(t, early.Ticket, "a refused disk-only request is queued")
	assert.True(t, early.DiskShort)
	late := admitReq(t, dir, diskReq(15*GiB, "late", nil, queueNow.Add(2*time.Second)))
	require.NotNil(t, late.Ticket)
	assert.Equal(t, 1, late.DiskWaiting)

	holder.Lease.Release()
	// The later waiter polls first after space frees: it fits by space but
	// is held back by the earlier waiter.
	jump := admitReq(t, dir, diskReq(15*GiB, "late", late.Ticket, queueNow.Add(3*time.Second)))
	assert.False(t, jump.Admitted(), "the later waiter does not pass the earlier one")
	assert.False(t, jump.DiskShort, "space alone would have admitted it")
	assert.Equal(t, 1, jump.DiskWaiting)

	first := admitReq(t, dir, diskReq(15*GiB, "early", early.Ticket, queueNow.Add(4*time.Second)))
	require.True(t, first.Admitted())
	defer first.Lease.Release()
	second := admitReq(t, dir, diskReq(15*GiB, "late", late.Ticket, queueNow.Add(5*time.Second)))
	require.True(t, second.Admitted(), "with the earlier waiter admitted, the later one starts")
	second.Lease.Release()
	assert.Empty(t, dirEntries(t, dir.Path, "wait"))
}

// A CPU-only request does not wait behind a disk-only waiter: the queues
// are separate unless a request asks for both.
func TestAdmitDisk_CPUOnlyRequestIgnoresDiskQueue(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())
	defer holder.Lease.Release()
	waiter := admitReq(t, dir, diskReq(15*GiB, "disk", nil, queueNow))
	require.NotNil(t, waiter.Ticket)
	// The ticket must stay reachable: a collected *os.File closes its
	// descriptor and with it the flock, which reads as a dead waiter.
	defer waiter.Ticket.Release()

	cpu := admitReq(t, dir, AdmitRequest{CPUs: 2, CPUSlots: 4, PID: os.Getpid(), Now: queueNow})
	require.True(t, cpu.Admitted(), "a disk waiter does not hold the CPU queue")
	assert.Zero(t, cpu.Waiting)
	cpu.Lease.Release()
	// Positive control: a request that also needs disk waits behind it.
	both := admitReq(t, dir, AdmitRequest{Free: freeOf(500 * GiB), FloorBytes: 10 * GiB, NeedBytes: GiB, CPUs: 2,
		CPUSlots: 4, PID: os.Getpid(), Now: queueNow})
	assert.False(t, both.Admitted())
	assert.Equal(t, 1, both.DiskWaiting)
}

// A waiter whose need can never fit the file system holds no one back.
func TestAdmitDisk_NeverFittingWaiterDoesNotBlock(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	req := diskReq(100*GiB, "huge", nil, queueNow)
	req.CapacityBytes = 80 * GiB
	huge := admitReq(t, dir, req)
	require.NotNil(t, huge.Ticket)
	defer huge.Ticket.Release()

	small := diskReq(5*GiB, "small", nil, queueNow.Add(time.Second))
	unknown := admitReq(t, dir, small)
	assert.False(t, unknown.Admitted(), "with the capacity unknown, the huge waiter holds the queue")
	unknown.Ticket.Release()
	small.CapacityBytes = 80 * GiB
	known := admitReq(t, dir, small)
	require.True(t, known.Admitted(), "a need beyond capacity minus floor does not count")
	known.Lease.Release()

	assert.Contains(t, NeverFits(100*GiB, 10*GiB, 80*GiB), "exceeds the file system")
	assert.Empty(t, NeverFits(70*GiB, 10*GiB, 80*GiB))
	assert.Empty(t, NeverFits(100*GiB, 10*GiB, 0), "unknown capacity never refuses")
}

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

// mixedReq asks for 15 GiB (which does not fit next to the 30 GiB holder)
// and one CPU slot of four.
func mixedReq(now time.Time) AdmitRequest {
	req := diskReq(15*GiB, "mixed", nil, now)
	req.CPUs, req.CPUSlots = 1, 4
	return req
}

// A waiter with both needs that the disk queue holds does not hold the CPU
// queue: a CPU-only request behind it starts.
func TestAdmitMixed_HeldByDiskDoesNotHoldCPUQueue(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())
	defer holder.Lease.Release()
	cpuOnly := AdmitRequest{CPUs: 1, CPUSlots: 4, Label: "cpu", PID: os.Getpid(), Now: queueNow.Add(time.Minute)}

	// Positive control: with only the mixed waiter queued, it is held by
	// nothing but space, so it stands in the CPU queue too.
	mixed := admitReq(t, dir, mixedReq(queueNow))
	require.NotNil(t, mixed.Ticket)
	blocked := admitReq(t, dir, cpuOnly)
	require.False(t, blocked.Admitted())
	assert.Equal(t, 1, blocked.Waiting)
	blocked.Ticket.Release()
	mixed.Ticket.Release()

	disk := admitReq(t, dir, diskReq(15*GiB, "disk", nil, queueNow))
	require.NotNil(t, disk.Ticket)
	defer disk.Ticket.Release()
	mixed = admitReq(t, dir, mixedReq(queueNow.Add(time.Second)))
	require.NotNil(t, mixed.Ticket)
	defer mixed.Ticket.Release()
	assert.Equal(t, 1, mixed.DiskWaiting)
	free := admitReq(t, dir, cpuOnly)
	require.True(t, free.Admitted(), "the disk queue holds the mixed waiter, so the CPU queue is free: %+v", free)
	free.Lease.Release()
}

// A waiter with both needs that the CPU slots hold does not hold the disk
// queue: a disk-only request that fits starts.
func TestAdmitMixed_HeldByCPUDoesNotHoldDiskQueue(t *testing.T) {
	t.Parallel()
	for _, held := range []bool{false, true} {
		dir := testState(t).Leases()
		holder := diskReq(30*GiB, "holder", nil, queueNow)
		if held {
			holder.CPUs, holder.CPUSlots = 4, 4
		}
		h := admitReq(t, dir, holder)
		require.True(t, h.Admitted())
		mixed := admitReq(t, dir, mixedReq(queueNow))
		require.NotNil(t, mixed.Ticket)
		small := diskReq(5*GiB, "small", nil, queueNow.Add(time.Second))
		small.CPUSlots = 4
		a := admitReq(t, dir, small)
		if held {
			require.True(t, a.Admitted(), "CPU slots hold the mixed waiter, so the disk queue is free: %+v", a)
			a.Lease.Release()
		} else {
			// Positive control: with free slots it waits only for disk and
			// keeps its place in the disk queue.
			assert.False(t, a.Admitted())
			assert.Equal(t, 1, a.DiskWaiting)
			a.Ticket.Release()
		}
		mixed.Ticket.Release()
		h.Lease.Release()
	}
}

// Each waiter ages by the interval it was queued with, so two projects
// with different intervals agree on the order instead of each seeing the
// other first.
func TestAdmitDisk_AgingIsTheWaitersOwn(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())
	defer holder.Lease.Release()
	bg := mixedReq(queueNow)
	bg.Priority, bg.CPUSlots = PriorityBackground, 0 // slots unknown: not held by CPU
	x := admitReq(t, dir, bg)
	require.NotNil(t, x.Ticket)
	defer x.Ticket.Release()
	aged := diskReq(15*GiB, "aged", nil, queueNow.Add(time.Second))
	aged.AgingInterval = 10 * time.Minute
	d := admitReq(t, dir, aged)
	require.NotNil(t, d.Ticket)
	defer d.Ticket.Release()

	later := queueNow.Add(30 * time.Minute)
	bg.Ticket, bg.Now = x.Ticket, later
	aged.Ticket, aged.Now = d.Ticket, later
	fromX, fromD := admitReq(t, dir, bg), admitReq(t, dir, aged)
	assert.Equal(t, 1, fromX.DiskWaiting, "the aged waiter goes first, seen from the background one")
	assert.Equal(t, 0, fromD.DiskWaiting, "and seen from the aged one")
}

// A disk-only ticket uses its own suffix, which versions before the disk
// queue never read as a CPU waiter; a ticket with CPUs keeps ".wait".
func TestEnqueue_DiskOnlyTicketSuffix(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())
	defer holder.Lease.Release()
	disk := admitReq(t, dir, diskReq(15*GiB, "disk", nil, queueNow))
	require.NotNil(t, disk.Ticket)
	defer disk.Ticket.Release()
	assert.Len(t, dirEntries(t, dir.Path, diskWaitSuffix), 1)
	old, err := liveIn(dir, waitSuffix, false) // what an older version lists
	require.NoError(t, err)
	assert.Empty(t, old, "an older version does not see the disk waiter")
	mixed := admitReq(t, dir, mixedReq(queueNow))
	require.NotNil(t, mixed.Ticket)
	defer mixed.Ticket.Release()
	old, err = liveIn(dir, waitSuffix, false)
	require.NoError(t, err)
	assert.Len(t, old, 1, "positive control: a CPU ticket is still visible to it")
	all, err := LiveWaiters(dir)
	require.NoError(t, err)
	assert.Len(t, all, 2, "this version reads both")
}
