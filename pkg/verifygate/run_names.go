package verifygate

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// Runner headings are display hints only. They must never become Go baseline
// keys or evidence that an assertion was executed.
var webFailure = regexp.MustCompile(`^(?:FAIL\s+(.+\.[cm]?[jt]sx?\s+>\s+.+)|✖\s+(.+)\s+\([0-9.]+ms\)|not ok [0-9]+ - (.+))$`)

// The retry limit and same-tree reminders keep only the first line. Capture
// names before the output tail discards early failures in a long test run.
func failedTestHint(step Step, keys []string, text string) string {
	const maxBytes = 8 << 10
	var names strings.Builder
	seen := map[string]bool{}
	add := func(name string) bool {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return true
		}
		if names.Len()+len(name) > maxBytes {
			names.WriteString(" …")
			return false
		}
		seen[name] = true
		if names.Len() > 0 {
			names.WriteString(", ")
		}
		names.WriteString(name)
		return true
	}
	if step.GoTestJSON {
		for _, key := range keys {
			if !add(key) {
				break
			}
		}
	} else if step.Name == "node --test" || strings.HasSuffix(step.Name, " run test") {
		for line := range strings.Lines(text) {
			line = strings.TrimSpace(vitestColor.ReplaceAllString(line, ""))
			if m := webFailure.FindStringSubmatch(line); m != nil && !add(m[1]+m[2]+m[3]) {
				break
			}
		}
	}
	if names.Len() == 0 {
		return ""
	}
	safe, _ := secretscan.Redact(names.String())
	return "; failed: " + safe
}
