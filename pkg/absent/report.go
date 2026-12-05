package absent

import (
	"fmt"
	"io"
	"strings"
)

// WriteText writes rep for a person: the rule and shell first, a line per
// run, then the verdict. Nothing about the target is printed when a control
// failed, because the target was not run.
func WriteText(w io.Writer, rep Report) {
	pipefail := "pipefail on"
	if !rep.Pipefail {
		pipefail = "no pipefail in this shell: a failing pipeline stage before the last is not seen"
	}
	fmt.Fprintf(w, "auto verify absent: hit rule %s (%s); %s -c, %s; timeout %s per run\n",
		rep.Rule, rep.Rule.Describe(), rep.Shell, pipefail, rep.Timeout)
	for _, run := range rep.Runs {
		fmt.Fprintf(w, "  %-7s %-6s %s (exit %d, stdout %q)\n", run.Role, runLabel(run), run.Input, run.ExitCode, clip(strings.TrimSpace(run.Stdout), 60))
		if run.Error != "" {
			fmt.Fprintf(w, "          %s\n", run.Error)
		}
	}
	controls := 0
	for _, run := range rep.Runs {
		if run.Role == "control" && run.Hit && run.Error == "" {
			controls++
		}
	}
	switch rep.Verdict {
	case VerdictAbsent:
		fmt.Fprintf(w, "verdict: absent (proven: the detector hit %d control(s) and missed every target)\n", controls)
	case VerdictPresent:
		fmt.Fprintf(w, "verdict: present (%s)\n", rep.Reason)
	case VerdictControlFailed:
		fmt.Fprintf(w, "verdict: control-failed: %s\n", rep.Reason)
	default:
		fmt.Fprintf(w, "verdict: detector-error, absence not proven: %s\n", rep.Reason)
	}
}

func runLabel(run DetectorRun) string {
	switch {
	case run.Error != "":
		return "ERROR"
	case run.Hit && run.Role == "control":
		return "HIT"
	case run.Hit:
		return "FOUND"
	case run.Role == "control":
		return "MISS"
	}
	return "ABSENT"
}
