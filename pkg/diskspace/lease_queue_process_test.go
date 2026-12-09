//go:build darwin || linux

package diskspace

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A disk waiter whose process was SIGKILLed leaves the queue: the kernel
// drops its flock, and the next admission discards the ticket instead of
// waiting behind it.
func TestAdmitDisk_DeadEarlierWaiterDoesNotBlock(t *testing.T) {
	t.Parallel()
	dir := testState(t).Leases()
	holder := admitReq(t, dir, diskReq(30*GiB, "holder", nil, queueNow))
	require.True(t, holder.Admitted())

	cmd := exec.Command(os.Args[0], "-test.run=^TestDiskWaiterProcess$")
	cmd.Env = append(os.Environ(), "DISK_WAITER_DIR="+dir.Path, "DISK_WAITER_LOCK="+dir.lockPath)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	line, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "queued\n", line)

	late := admitReq(t, dir, diskReq(15*GiB, "late", nil, queueNow.Add(time.Second)))
	require.NotNil(t, late.Ticket)
	holder.Lease.Release()
	// Positive control: while the earlier waiter lives, it blocks.
	blocked := admitReq(t, dir, diskReq(15*GiB, "late", late.Ticket, queueNow.Add(2*time.Second)))
	require.False(t, blocked.Admitted())
	require.Equal(t, 1, blocked.DiskWaiting)

	require.NoError(t, cmd.Process.Kill())
	_ = cmd.Wait()
	admitted := admitReq(t, dir, diskReq(15*GiB, "late", late.Ticket, queueNow.Add(3*time.Second)))
	require.True(t, admitted.Admitted(), "the dead waiter no longer holds the queue")
	admitted.Lease.Release()
	assert.Empty(t, dirEntries(t, dir.Path, "wait"), "the dead ticket was discarded")
}

// TestDiskWaiterProcess is the helper of the test above: it queues a
// disk-only request that cannot fit, says "queued", and waits to be killed.
func TestDiskWaiterProcess(t *testing.T) {
	path := os.Getenv("DISK_WAITER_DIR")
	if path == "" {
		t.Skip("helper process only")
	}
	dir := LeaseDir{Path: path, lockPath: os.Getenv("DISK_WAITER_LOCK")}
	a, err := AdmitIn(context.Background(), dir, diskReq(15*GiB, "dead", nil, queueNow))
	require.NoError(t, err)
	require.NotNil(t, a.Ticket)
	_, _ = os.Stdout.WriteString("queued\n")
	time.Sleep(time.Minute)
}
