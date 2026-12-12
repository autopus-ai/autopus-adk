package procguard

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The denied and allowed lines were run in bash and zsh with kill, pkill
// and killall renamed to logging stand-ins and pgrep, pidof, ps, lsof and
// fuser printing an impossible pid: each denied line ran a killer on a
// looked-up pid, a group, or input, and each allowed one did not.
var deniedLines = map[string]string{
	"pkill -f go":              "pkill",
	"killall node":             "killall",
	"kill $(pgrep -f x)":       "pgrep",
	"kill -9 `pgrep x`":        "pgrep",
	`kill "$(pgrep x)"`:        "pgrep",
	"kill -TERM $(pidof node)": "pidof",
	"kill $(ps aux | grep foo | awk '{print $2}')":        "ps",
	"kill $(lsof -ti :8080)":                              "lsof",
	"kill -9 $(fuser 8080/tcp)":                           "fuser",
	"kill 0":                                              "kill 0",
	"kill -- -4242":                                       "-4242",
	"kill -9 -4242":                                       "-4242",
	"kill -s TERM -- -4242":                               "-4242",
	"pgrep x | xargs kill":                                "xargs kill",
	"pgrep x | xargs -r kill -9":                          "xargs kill",
	"pgrep x | xargs kill 4242":                           "xargs kill",
	"pgrep x | xargs -I{} kill {}":                        "xargs kill",
	"pgrep x | xargs -I{} sh -c 'kill {}'":                "xargs kill",
	`pgrep x | xargs sh -c 'kill "$0"'`:                   "xargs kill",
	"parallel kill ::: 4242 4243":                         "parallel kill",
	`find /tmp/p -name '*.pid' -exec kill {} \;`:          "find -exec kill",
	"find . -name '*.pid' -exec sh -c 'kill $1' _ {} ';'": "find -exec kill",
	"sh -c 'pkill go'":                                    "pkill",
	`bash -c "kill \$(pgrep x)"`:                          "pgrep",
	"zsh -c 'killall node'":                               "killall",
	"bash -lc 'sh -c \"pkill x\"'":                        "pkill",
	"env FOO=1 pkill x":                                   "pkill",
	"sudo pkill x":                                        "pkill",
	"nohup killall node":                                  "killall",
	"time pkill x":                                        "pkill",
	"command pkill x":                                     "pkill",
	"timeout 5 pkill x":                                   "pkill",
	"(pkill x)":                                           "pkill",
	"echo $(pkill x)":                                     "pkill",
	"cd /tmp && pkill x":                                  "pkill",
	"if true; then pkill x; fi":                           "pkill",
	"/usr/bin/pkill x":                                    "pkill",
	`\pkill x`:                                            "pkill",
	"builtin kill $(pgrep x)":                             "pgrep",
	"bash <<'EOF'\npkill x\nEOF":                          "pkill",
	"p=$(pgrep x); kill $p":                               "$p",
	`p="$(pgrep x)"; kill "$p"`:                           "$p",
	`pids=($(pgrep x)); kill "${pids[@]}"`:                "$pids",
	"for p in $(pgrep x); do kill $p; done":               "$p",
	"pgrep x | while read p; do kill $p; done":            "$p",
	`while read p; do kill "$p"; done < <(pgrep x)`:       "$p",
	`p=$(pgrep x); bash -c "kill $p"`:                     "$p",
	`eval "kill $(pgrep x)"`:                              "pgrep",
}

var allowedLines = []string{
	"kill 4242",
	"kill -9 4242",
	"kill -TERM 4242 4243",
	`kill "$pid"`,
	"kill $!",
	"kill -0 4242",
	"kill -0 $(pgrep x)",
	"kill -s 0 $(pgrep x)",
	"kill -l",
	`kill "$(cat /tmp/pidfile)"`,
	"kill $(cat /tmp/pidfile)",
	"kill %1",
	"kill -9",
	"p=4242; kill $p",
	"pgrep -f x",
	"ps aux | grep x",
	"echo pkill x",
	"grep -n pkill README.md",
	"man killall",
	"ssh host pkill x",
	"command -v pkill",
	"pgrep x | xargs echo",
	"find . -name '*.go' -exec gofmt -l {} +",
	"sleep 60 & echo $! > /tmp/pidfile",
	"# pkill x",
	"cat <<'EOF'\npkill x\nEOF",
}

func TestClassify_DeniesKillsThatReachOtherSessions(t *testing.T) {
	t.Parallel()
	for line, match := range deniedLines {
		v := Classify(line)
		assert.True(t, v.Deny, line)
		assert.Contains(t, v.Match, match, line)
	}
}

func TestClassify_AllowsKillsOfRecordedPids(t *testing.T) {
	t.Parallel()
	// Each allowed form has a denied sibling in deniedLines (kill 4242 and
	// kill -- -4242, kill $(cat f) and kill $(pgrep x), echo pkill and
	// pkill), so an always-allow classifier fails the test above.
	for _, line := range allowedLines {
		v := Classify(line)
		assert.False(t, v.Deny, "%s: %s", line, v.Match)
	}
}
