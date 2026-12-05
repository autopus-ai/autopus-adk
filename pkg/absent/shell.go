package absent

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Every detector runs in one fixed shell, whatever the user's login shell
// is, so word splitting and `$?` behave the same for every caller. bash is
// preferred because it has pipefail: a failing stage of a pipeline is then
// not hidden behind the exit status of `wc -l`. dash (Debian's and
// Ubuntu's /bin/sh) has no pipefail, and a plain `set -o pipefail` is a
// fatal error there, so the prelude goes through `command`, which turns the
// failure into a status the `|| :` absorbs. The report says whether
// pipefail is on.
var shellCandidates = []string{"/bin/bash", "/bin/sh"}

const shellPrelude = "command set -o pipefail 2>/dev/null || :\n"

var (
	shellOnce     sync.Once
	shellPath     string
	shellPipefail bool
)

// Shell returns the shell detectors run in and whether pipefail is set.
func Shell() (string, bool) {
	shellOnce.Do(func() {
		for _, candidate := range shellCandidates {
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
				shellPath = candidate
				break
			}
		}
		if shellPath == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, shellPath, "-c", shellPrelude+"set -o | grep -q 'pipefail[[:space:]]*on' && echo on").Output()
		shellPipefail = err == nil && strings.TrimSpace(string(out)) == "on"
	})
	return shellPath, shellPipefail
}

// shellEnv is the caller's environment without the variables that make a
// non-interactive bash or sh read a startup file.
func shellEnv() []string {
	env := os.Environ()
	out := env[:0:0]
	for _, kv := range env {
		if strings.HasPrefix(kv, "BASH_ENV=") || strings.HasPrefix(kv, "ENV=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}
