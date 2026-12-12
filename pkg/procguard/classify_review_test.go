package procguard

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Bypasses the review reproduced in bash and zsh with logging stand-ins,
// each family next to the closest form that must still pass.
func TestClassify_ReviewBypasses(t *testing.T) {
	t.Parallel()
	denied := map[string]string{
		// A substitution in double quotes, or backquotes in them, runs.
		`echo "$(pkill -f vite)"`:                                            "pkill",
		`out="$(killall node 2>&1)"; echo "$out"`:                            "killall",
		`msg="$(lsof -ti :3000 | xargs kill -9 2>&1)"`:                       "xargs kill",
		"git commit --allow-empty -m \"Replace `pkill -f vite` with a pid\"": "pkill",
		"cat <<EOF\n$(pkill -f vite)\nEOF":                                   "pkill",
		// A variable set from a recorded variable carries its finder.
		"pids=$(pgrep -f vite); for pid in $pids; do kill $pid; done":          "pgrep",
		`PIDS=$(lsof -ti :3000); for p in $PIDS; do kill -9 "$p"; done`:        "lsof",
		`pids=$(pgrep -f vite); echo "$pids" | while read p; do kill $p; done`: "pgrep",
		"pid=$(pgrep -f vite); target=$pid; kill $target":                      "pgrep",
		`pids=$(pgrep x); while read p; do kill $p; done <<< "$pids"`:          "pgrep",
		// A script a shell reads from stdin.
		`ps aux | grep vite | awk '{print "kill " $2}' | sh`: "ps | sh",
		"pgrep -f vite | sed 's/^/kill /' | sh":              "pgrep | sh",
		"echo 'pkill -f vite' | bash":                        "pkill",
		"bash <<< 'pkill -f vite'":                           "pkill",
		// trap, case and function bodies, and wrapper options with a value.
		"trap 'kill 0' EXIT":                               "kill 0",
		"trap 'pkill -f vite' EXIT":                        "pkill",
		"case $(uname) in Darwin) pkill -f vite;; esac":    "pkill",
		"function stop_vite { pkill -f vite; }; stop_vite": "pkill",
		"env -u FOO pkill -f vite":                         "pkill",
		"sudo -u nobody killall node":                      "killall",
	}
	for line, match := range denied {
		v := Classify(line)
		assert.True(t, v.Deny, line)
		assert.Contains(t, v.Match, match, line)
	}
	for _, line := range []string{
		"echo 'say $(pkill x)'",
		"cat <<'EOF'\n$(pkill -f vite)\nEOF",
		`echo "\$(pkill x)"`,
		"git commit -m \"$(cat <<'EOF'\nstop with kill 4242 (not pkill)\nEOF\n)\"",
		"pids=4242; for p in $pids; do kill $p; done",
		"echo 'kill 4242' | bash",
		"trap 'kill 4242' EXIT",
		"trap -p",
		"case $x in a) kill 4242;; esac",
		"cat job.pid | sh -c 'read p; kill \"$p\"'",
	} {
		v := Classify(line)
		assert.False(t, v.Deny, "%s: %s", line, v.Match)
	}
}
