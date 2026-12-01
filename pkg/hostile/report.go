package hostile

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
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
	Output   string   `json:"output"` // normalized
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
	Status      string            `json:"status"` // no-commands, same, differences, unavailable
	Commands    []Command         `json:"commands,omitempty"`
	NotRun      []Command         `json:"not_run,omitempty"`
	Runs        []Result          `json:"runs,omitempty"`
	Differences []Difference      `json:"differences,omitempty"`
	Skipped     map[string]string `json:"skipped,omitempty"`
	Unavailable string            `json:"unavailable,omitempty"`
	Elapsed     time.Duration     `json:"elapsed_ns"`
}

func (r Report) finish() Report {
	normal := map[string]Result{}
	for _, res := range r.Runs {
		if res.Scenario == Normal {
			normal[res.Command+"\x00"+strings.Join(res.Args, "\x00")] = res
		}
	}
	for _, res := range r.Runs {
		n, ok := normal[res.Command+"\x00"+strings.Join(res.Args, "\x00")]
		if res.Scenario == Normal || res.NotRun || !ok || n.NotRun {
			continue
		}
		if res.Exit != n.Exit || res.Output != n.Output {
			nl, l := firstDiff(n.Output, res.Output)
			r.Differences = append(r.Differences, Difference{Command: res.Command, Args: res.Args, Scenario: res.Scenario,
				NormalExit: n.Exit, Exit: res.Exit, NormalLine: nl, Line: l})
		}
	}
	switch {
	case r.Unavailable != "":
		r.Status = "unavailable"
	case len(r.Commands) == 0:
		r.Status = "no-commands"
	case len(r.Differences) > 0:
		r.Status = "differences"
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
	if r.Status == "no-commands" {
		return "auto verify hostile: no new or changed command to check; no scenario ran."
	}
	fmt.Fprintf(&b, "auto verify hostile: %d changed command(s) run in %s (%s)\n", len(r.Commands),
		strings.Join(Scenarios, ", "), r.Elapsed)
	for _, c := range r.Commands {
		for _, args := range c.Runs {
			fmt.Fprintf(&b, "  %s %s:", c.Name(), strings.Join(args, " "))
			var ran []string
			for _, res := range r.Runs {
				if res.Command == c.Name() && slices.Equal(res.Args, args) {
					ran = append(ran, fmt.Sprintf("%s=%s", res.Scenario, exitText(res)))
				}
			}
			fmt.Fprintf(&b, " %s\n", strings.Join(ran, " "))
		}
	}
	for _, d := range r.Differences {
		fmt.Fprintf(&b, "Differs: `%s %s` in %s: exit %d (normal) vs %d (%s); first differing line: normal %q, %s %q\n",
			d.Command, strings.Join(d.Args, " "), d.Scenario, d.NormalExit, d.Exit, d.Scenario, d.NormalLine, d.Scenario, d.Line)
	}
	for _, name := range slices.Sorted(maps.Keys(r.Skipped)) {
		fmt.Fprintf(&b, "Not run in %s: could not set it up (%s)\n", name, r.Skipped[name])
	}
	if len(r.NotRun) > 0 {
		var names []string
		for _, c := range r.NotRun {
			names = append(names, c.Name())
		}
		fmt.Fprintf(&b, "Not run (command limit, farther from the change): %d more: %s\n", len(names), shortList(names, 12))
	}
	if r.Unavailable != "" {
		b.WriteString("Not checked: " + r.Unavailable + "\n")
	}
	switch r.Status {
	case "differences":
		b.WriteString("Result: results differ from the normal checkout (report only)")
	case "same":
		b.WriteString("Result: every scenario matches the normal checkout")
	default:
		b.WriteString("Result: not checked")
	}
	b.WriteString("\nThe clones hold HEAD only: uncommitted files exist in the normal, symlink, PATH, HOME and offline scenarios.")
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

var (
	timestamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?`)
	duration  = regexp.MustCompile(`\b\d+(\.\d+)?(ns|µs|us|ms|s)\b|\b\d+m\d+(\.\d+)?s\b|\b\d+h\d+m\d+(\.\d+)?s\b`)
)

// normalize hides what legitimately differs between scenarios: the paths
// of the checkout, the scratch directories and HOME (also as their
// resolved real paths), timestamps and durations.
func normalize(out string, paths []string) string {
	var all []string
	for _, p := range paths {
		if p == "" {
			continue
		}
		all = append(all, p, filepath.ToSlash(p))
		if real, err := filepath.EvalSymlinks(p); err == nil {
			all = append(all, real, filepath.ToSlash(real))
		}
	}
	sort.Slice(all, func(i, j int) bool { return len(all[i]) > len(all[j]) })
	for _, p := range all {
		if len(p) > 1 {
			out = strings.ReplaceAll(out, p, "<DIR>")
		}
	}
	out = timestamp.ReplaceAllString(out, "<TIME>")
	return strings.TrimSpace(duration.ReplaceAllString(out, "<DURATION>"))
}
