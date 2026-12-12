package cli

import (
	"fmt"

	"github.com/insajin/autopus-adk/pkg/procguard"
)

// killGuardReason returns the deny reason when command ends processes by
// name, pattern or group, or "" to allow. Several agent sessions share one
// machine, so such a command can end another session's work.
func killGuardReason(command string) string {
	verdict := procguard.Classify(command)
	if !verdict.Deny {
		return ""
	}
	return terminalSafe(fmt.Sprintf("Kill guard: this `%s` command was not run. It picks processes by name, pattern, "+
		"port or process group, so on this shared machine it can end other sessions' work (and `pgrep -f <text>` "+
		"also matches its own command line). End only a process this session started and recorded: start it with "+
		"`<command> & echo $! > <pidfile>`, then stop it with `kill \"$(cat <pidfile>)\"` (only a pidfile written from $!, "+
		"never one filled from pgrep or ps), or run `kill <pid>` with "+
		"the literal pid you saw it start with. `kill -0 <pid>` checks whether it still runs. If the user wants "+
		"this command run anyway, they can run it themselves with `! <command>`.", verdict.Match))
}
