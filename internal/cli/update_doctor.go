package cli

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"sort"

	"github.com/spf13/cobra"
)

// Repeated check IDs are a group (e.g. one platform finding per file).
// Only a positive pass proves recovery. A missing probe is inconclusive.
func doctorFindings(checks []jsonCheck) map[string]string {
	result := map[string]string{}
	priority := map[string]int{"skip": 1, "pass": 2, "warn": 3, "fail": 4}
	for _, check := range checks {
		if priority[check.Status] > priority[result[check.ID]] {
			result[check.ID] = check.Status
		}
	}
	return result
}

func printDoctorComparison(out io.Writer, before, after []jsonCheck) {
	old, current := doctorFindings(before), doctorFindings(after)
	var ids []string
	for id, state := range old {
		if state == "fail" || state == "warn" {
			ids = append(ids, id)
		}
	}
	for id, state := range current {
		if (state == "fail" || state == "warn") && old[id] != "fail" && old[id] != "warn" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	fmt.Fprintf(out, "Doctor comparison: %d affected checks\n", len(ids))
	for _, id := range ids {
		a, b := old[id], current[id]
		kind := doctorTransition(a, b)
		var details bytes.Buffer
		if compareDoctorFiles(&details, id, before, after) && kind == "unchanged" {
			kind = "changed"
		}
		writeDoctorTransition(out, id, kind, a, b)
		_, _ = io.Copy(out, &details)
	}
}

func updateDoctorChecks(cmd *cobra.Command, dir string) []jsonCheck {
	return collectDoctorJSONReport(cmd, doctorOptions{dir: dir}).checks
}

func doctorTransition(a, b string) string {
	switch {
	case b == "" || b == "skip":
		return "unverified"
	case b == "pass":
		return "resolved"
	case a == b:
		return "unchanged"
	case a == "fail":
		return "improved"
	default:
		return "new"
	}
}

func writeDoctorTransition(out io.Writer, id, kind, a, b string) {
	if a == "" {
		a = "absent"
	}
	if b == "" {
		b = "absent"
	}
	fmt.Fprintf(out, "  %s: %s (%s -> %s)\n", kind, terminalSafe(id), a, b)
}

// A completed platform validation enumerates all file findings. A general
// validation error or a skipped platform cannot prove recovery of any file.
func doctorFiles(id string, checks []jsonCheck) (map[string]string, bool) {
	var files []jsonCheck
	complete, incomplete := false, false
	for _, check := range checks {
		if check.ID != id {
			continue
		}
		if name := check.Fields["file"]; name != "" {
			check.ID = name
			files = append(files, check)
			complete = true
		} else if check.Status == "pass" {
			complete = true
		} else {
			incomplete = true
		}
	}
	return doctorFindings(files), complete && !incomplete
}

func compareDoctorFiles(out io.Writer, id string, before, after []jsonCheck) bool {
	prev, _ := doctorFiles(id, before)
	next, complete := doctorFiles(id, after)
	union := maps.Clone(prev)
	maps.Copy(union, next)
	var paths []string
	for path := range union {
		if prev[path] == "fail" || prev[path] == "warn" || next[path] == "fail" || next[path] == "warn" {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	changed := false
	for _, path := range paths {
		a, b := prev[path], next[path]
		if b == "" && complete {
			b = "pass"
		}
		kind := doctorTransition(a, b)
		changed = changed || kind != "unchanged"
		writeDoctorTransition(out, id+" ["+path+"]", kind, a, b)
	}
	return changed
}
