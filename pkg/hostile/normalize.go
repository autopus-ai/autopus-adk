package hostile

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	timestamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?`)
	// elapsed matches measured durations only: a fractional one (1.234s,
	// 12.5ms), one alone in parentheses ("(23s)"), or one after took /
	// elapsed / in / after. A configured value
	// such as "timeout 30s" stays, so a changed setting is still a
	// difference.
	elapsed = regexp.MustCompile(`\b\d+\.\d+(ns|µs|us|ms|s)\b|\b\d+m\d+(\.\d+)?s\b|\(\d+(ns|µs|us|ms|s|m|h)\)|` +
		`(?i)\b(took|elapsed|in|after)\s+\d+(\.\d+)?(ns|µs|us|ms|s|m|h)\b`)
)

// normalize hides what legitimately differs between scenarios: the paths
// of the checkout, the scratch directories and HOME (also as their
// resolved real paths), every path under the run's own TMPDIR (whole: a
// command's temporary names are random), timestamps and measured
// durations.
func normalize(out string, paths []string, tmp string) string {
	if tmp != "" {
		for _, t := range variants(tmp) {
			out = regexp.MustCompile(regexp.QuoteMeta(t)+`[^\s'"]*`).ReplaceAllString(out, "<TMP>")
		}
	}
	var all []string
	for _, p := range paths {
		if p != "" {
			all = append(all, variants(p)...)
		}
	}
	sort.Slice(all, func(i, j int) bool { return len(all[i]) > len(all[j]) })
	for _, p := range all {
		if len(p) > 1 {
			out = strings.ReplaceAll(out, p, "<DIR>")
		}
	}
	out = timestamp.ReplaceAllString(out, "<TIME>")
	out = elapsed.ReplaceAllStringFunc(out, func(m string) string {
		if word, _, ok := strings.Cut(m, " "); ok && !strings.ContainsAny(word, "0123456789") {
			return word + " <DURATION>"
		}
		return "<DURATION>"
	})
	return strings.TrimSpace(out)
}

// variants are a path as given, with forward slashes, and resolved.
func variants(p string) []string {
	out := []string{p, filepath.ToSlash(p)}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		out = append(out, real, filepath.ToSlash(real))
	}
	return out
}
