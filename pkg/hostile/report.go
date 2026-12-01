package hostile

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Result is one command line run in one scenario.
type Result struct {
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Scenario string   `json:"scenario"`
	Exit     int      `json:"exit"`
	TimedOut bool     `json:"timed_out,omitempty"`
	NotRun   bool     `json:"not_run,omitempty"`
	Reason   string   `json:"reason,omitempty"` // why it did not run
	Output   string   `json:"output"`           // normalized
}

// Difference is a scenario whose result is not the normal checkout's.
type Difference struct {
	Command    string   `json:"command"`
	Args       []string `json:"args"`
	Scenario   string   `json:"scenario"`
	NormalExit int      `json:"normal_exit"`
	Exit       int      `json:"exit"`
	// NormalLine and Line are the first output lines that differ.
	NormalLine string `json:"normal_line"`
	Line       string `json:"line"`
}

// Report is the result of one scenario set.
type Report struct {
	// Status is no-commands, same (every pair ran and matched),
	// differences, incomplete (no difference, but not every pair ran) or
	// unavailable.
	Status      string            `json:"status"`
	Commands    []Command         `json:"commands,omitempty"`
	NotRun      []Command         `json:"not_run,omitempty"`
	Runs        []Result          `json:"runs,omitempty"`
	Differences []Difference      `json:"differences,omitempty"`
	Unpaired    int               `json:"unpaired"` // scenario runs with nothing to compare
	Skipped     map[string]string `json:"skipped,omitempty"`
	OfflineMode string            `json:"offline_mode,omitempty"`
	Unavailable string            `json:"unavailable,omitempty"`
	Interrupted bool              `json:"interrupted,omitempty"`
	Elapsed     time.Duration     `json:"elapsed_ns"`
}

func lineKey(command string, args []string) string {
	return command + "\x00" + strings.Join(args, "\x00")
}

func (r Report) finish() Report {
	r.Differences, r.Unpaired = nil, 0
	byLine := map[string]map[string]Result{}
	for _, res := range r.Runs {
		k := lineKey(res.Command, res.Args)
		if byLine[k] == nil {
			byLine[k] = map[string]Result{}
		}
		byLine[k][res.Scenario] = res
	}
	for _, c := range r.Commands {
		for _, args := range c.Runs {
			got := byLine[lineKey(c.Name(), args)]
			n, ok := got[Normal]
			expected := writeScenarios
			if isHelp(args) {
				expected = Scenarios
			}
			for _, name := range expected[1:] {
				res, has := got[name]
				if !ok || n.NotRun || !has || res.NotRun {
					r.Unpaired++ // truncated, not set up or not run: neither same nor different
					continue
				}
				if res.TimedOut && n.TimedOut {
					continue // hung in both: partial output is not comparable, the outcome is the same
				}
				if res.Exit != n.Exit || res.Output != n.Output || res.TimedOut != n.TimedOut {
					nl, l := firstDiff(n.Output, res.Output)
					r.Differences = append(r.Differences, Difference{Command: res.Command, Args: res.Args, Scenario: name,
						NormalExit: n.Exit, Exit: res.Exit, NormalLine: nl, Line: l})
				}
			}
		}
	}
	switch {
	case r.Unavailable != "":
		r.Status = "unavailable"
	case len(r.Commands) == 0:
		r.Status = "no-commands"
	case len(r.Differences) > 0:
		r.Status = "differences"
	case r.Unpaired > 0 || r.Interrupted:
		r.Status = "incomplete"
	default:
		r.Status = "same"
	}
	return r
}

func firstDiff(a, b string) (string, string) {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < max(len(al), len(bl)); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			return x, y
		}
	}
	return "", ""
}

// Text renders the report.
func (r Report) Text() string {
	var b strings.Builder
	switch r.Status {
	case "no-commands":
		return "auto verify hostile: no new or changed command to check; no scenario ran."
	case "unavailable":
		return "auto verify hostile: not checked: " + r.Unavailable
	}
	fmt.Fprintf(&b, "auto verify hostile: %d changed command(s) run in %s (%s)\n", len(r.Commands),
		strings.Join(Scenarios, ", "), r.Elapsed)
	for _, c := range r.Commands {
		for _, args := range c.Runs {
			var ran []string
			for _, res := range r.Runs {
				if res.Command == c.Name() && slices.Equal(res.Args, args) {
					ran = append(ran, res.Scenario+"="+exitText(res))
				}
			}
			fmt.Fprintf(&b, "  %s %s: %s\n", c.Name(), strings.Join(args, " "), strings.Join(ran, " "))
		}
	}
	for _, d := range r.Differences {
		fmt.Fprintf(&b, "Differs: `%s %s` in %s: exit %d (normal) vs %d (%s); first differing line: normal %q, %s %q\n",
			d.Command, strings.Join(d.Args, " "), d.Scenario, d.NormalExit, d.Exit, d.Scenario, d.NormalLine, d.Scenario, d.Line)
	}
	for _, name := range slices.Sorted(maps.Keys(r.Skipped)) {
		fmt.Fprintf(&b, "Not run in %s: could not set it up (%s)\n", name, r.Skipped[name])
	}
	for _, res := range r.Runs {
		if res.NotRun {
			fmt.Fprintf(&b, "Not run: `%s %s` in %s (%s)\n", res.Command, strings.Join(res.Args, " "), res.Scenario, res.Reason)
		}
	}
	if len(r.NotRun) > 0 {
		names := make([]string, len(r.NotRun))
		for i, c := range r.NotRun {
			names[i] = c.Name()
		}
		fmt.Fprintf(&b, "Not run (command limit, farther from the change): %d more: %s\n", len(names), shortList(names, 12))
	}
	if r.OfflineMode != "" {
		b.WriteString("Offline means: " + r.OfflineMode + "\n")
	}
	b.WriteString("Only --help runs in your checkout and HOME; every other run (--dry-run, --no-record, declared arguments) runs in " +
		"throwaway clones carrying your uncommitted changes, each with an isolated HOME, so isolated-home is not repeated there.\n")
	switch r.Status {
	case "differences":
		b.WriteString("Result: results differ from the normal checkout (report only)")
	case "same":
		b.WriteString("Result: every scenario ran and matches the normal checkout")
	default:
		fmt.Fprintf(&b, "Result: incomplete: no difference among the runs that finished, but %d scenario run(s) were not compared; "+
			"this is not a match", r.Unpaired)
	}
	return b.String()
}

func shortList(names []string, n int) string {
	if len(names) <= n {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:n], ", ") + fmt.Sprintf(", ... (%d more)", len(names)-n)
}

func exitText(res Result) string {
	switch {
	case res.NotRun:
		return "not-run"
	case res.TimedOut:
		return "timeout"
	}
	return fmt.Sprint(res.Exit)
}
