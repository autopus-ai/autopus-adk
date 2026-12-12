package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiskGate_KillGuardDeniesWhateverTheDiskSays(t *testing.T) {
	withDiskFree(t, gib(500), "/fixture")
	on := writeDiskProject(t, "")
	// With the disk check off the hook stays registered for the CPU gate.
	off := writeDiskProject(t, "hooks:\n  disk_gate: false\n  cpu_gate: true\n")

	reason := gateReason(t, runDiskGate(t, gatePayload(t, on, "Bash", "kill $(pgrep -f go)", nil)))
	assert.Contains(t, reason, "Kill guard")
	assert.Contains(t, reason, "pgrep")
	assert.Contains(t, reason, `kill "$(cat <pidfile>)"`)

	assert.Contains(t, gateReason(t, runDiskGate(t, gatePayload(t, off, "Bash", "pkill -f node", nil))), "`pkill`",
		"turning the disk check off leaves the kill guard on")
	t.Setenv("AUTOPUS_DISK_GATE", "off")
	assert.Contains(t, gateReason(t, runDiskGate(t, gatePayload(t, on, "Bash", "pgrep x | xargs kill", nil))), "xargs kill",
		"AUTOPUS_DISK_GATE=off leaves the kill guard on")

	// The same projects allow a recorded pid, and another tool's payload.
	for _, allowed := range []string{
		gatePayload(t, on, "Bash", "kill 4242", nil),
		gatePayload(t, off, "Bash", `kill "$(cat /tmp/job.pid)"`, nil),
		gatePayload(t, on, "Read", "pkill x", nil),
	} {
		assert.Empty(t, runDiskGate(t, allowed), allowed)
	}
}
