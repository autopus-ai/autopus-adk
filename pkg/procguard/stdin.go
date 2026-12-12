package procguard

import (
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// classifyStdinScript reads the script a shell takes on stdin from a
// here-string (`bash <<< 'pkill x'`) or from echo or printf piped into it,
// and denies a shell whose stdin carries a finder's output
// (`pgrep x | sed 's/^/kill /' | sh`): that script is built from pids.
func classifyStdinScript(cmds []command, k int, s scope) Verdict {
	rest, _ := strip(cmds[k].words)
	var words []string
	var script []string
	for j := 0; j < len(rest); j++ {
		t := rest[j].text
		switch {
		case rest[j].sub:
			words = append(words, t)
		case t == "<<<" && j+1 < len(rest):
			script = append(script, rest[j+1].text)
			j++
		case strings.HasPrefix(t, "<<<"):
			script = append(script, strings.TrimPrefix(t, "<<<"))
		default:
			words = append(words, t)
		}
	}
	if !diskgate.StdinShell(words) {
		return Verdict{}
	}
	if len(script) == 0 && cmds[k].afterPipe {
		prev, _ := strip(cmds[k-1].words)
		if f := pipedOrigin(cmds, k, s.tainted, s.depth); f != "" {
			return deny(f + " | " + name(rest[0]))
		}
		if len(prev) > 0 && slices.Contains([]string{"echo", "printf"}, name(prev[0])) {
			script = texts(prev[1:])
		}
	}
	if len(script) == 0 || s.depth >= maxDepth {
		return Verdict{}
	}
	return classifyScript(strings.Join(script, " "), scope{tainted: s.tainted, feeder: s.feeder, depth: s.depth + 1})
}

// trapAction returns the command string `trap` runs on a signal: its first
// operand, unless it only lists or prints traps.
func trapAction(args []word) (string, bool) {
	for k, a := range args {
		switch {
		case a.text == "--":
			continue
		case a.text == "-p" || a.text == "-l":
			return "", false
		case k+1 < len(args):
			return a.text, true
		}
		return "", false
	}
	return "", false
}
