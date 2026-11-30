package replay

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

var (
	// tokenRun is a long run of token characters, slashes and pluses
	// included (an AWS secret key has them).
	tokenRun = regexp.MustCompile(`[A-Za-z0-9_\-/+=.]{20,}`)
	// secretPrefix is a credential by its well-known shape: an AWS access
	// key, a JWT, a bearer token, a password in a URL.
	secretPrefix = regexp.MustCompile(`\b(AKIA|ASIA)[A-Z0-9]{16}\b|\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9._-]+|(?i)(bearer|token|password|passwd|secret|api[_-]?key)([=: ]+)[^\s'"&]{8,}|://[^/\s:@]+:[^/\s@]+@`)
)

// secret reports a run that looks like a key rather than a path or a word:
// letters and digits mixed, both cases or a digit-heavy run, and not a path.
func secret(m string) bool {
	if strings.HasPrefix(m, "/") || strings.HasPrefix(m, ".") || strings.Count(m, "/") > 3 {
		return false // a path
	}
	var lower, upper, digit int
	for _, r := range m {
		switch {
		case r >= 'a' && r <= 'z':
			lower++
		case r >= 'A' && r <= 'Z':
			upper++
		case r >= '0' && r <= '9':
			digit++
		}
	}
	return digit > 0 && lower+upper > 0 && (lower > 0 && upper > 0 || digit >= 6)
}

// Sample is an input shown as an example: its first line, cut, with
// secret-looking strings masked.
func Sample(s string) string {
	first, rest, multi := strings.Cut(s, "\n")
	first = secretPrefix.ReplaceAllStringFunc(first, func(m string) string {
		if i := strings.Index(m, "://"); i == 0 {
			return "://[masked]@"
		}
		for _, sep := range []string{"=", ": ", ":", " "} {
			if i := strings.Index(m, sep); i > 0 && !strings.HasPrefix(m, "eyJ") && !strings.HasPrefix(m, "AKIA") && !strings.HasPrefix(m, "ASIA") {
				return m[:i+len(sep)] + "[masked]"
			}
		}
		return "[masked]"
	})
	first = tokenRun.ReplaceAllStringFunc(first, func(m string) string {
		if secret(m) {
			return "[masked]"
		}
		return m
	})
	if r := []rune(first); len(r) > 120 {
		first = string(r[:120]) + "…"
	}
	if multi && rest != "" {
		first += " ⏎…"
	}
	return first
}

// FirstWord is the program an input starts with: past leading `cd dir &&`
// steps and NAME=value assignments, the base name of a path.
func FirstWord(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	for {
		t := strings.TrimSpace(s)
		fields := strings.Fields(t)
		if len(fields) == 0 {
			return "(empty)"
		}
		w := fields[0]
		rest := strings.TrimSpace(t[len(w):])
		switch {
		case assignment(w) && (strings.HasPrefix(rest, ";") || strings.HasPrefix(rest, "&&")):
			s = strings.TrimLeft(rest, ";& ") // S=dir; cmd
		case assignment(w):
			s = rest // NAME=value cmd
		case (w == "cd" || w == "pushd") && len(fields) > 2 && (fields[2] == "&&" || fields[2] == ";" || strings.HasSuffix(fields[1], ";")):
			_, after, _ := strings.Cut(rest, fields[2])
			if strings.HasSuffix(fields[1], ";") {
				after = strings.TrimSpace(rest[len(fields[1]):])
			}
			s = after
		default:
			return Sample(path.Base(w))
		}
	}
}

func assignment(w string) bool {
	i := strings.IndexByte(w, '=')
	return i > 0 && !strings.ContainsAny(w[:i], "/-.")
}

type group struct {
	word  string
	items []string
}

// groups are the inputs by first word, largest first.
func groups(inputs []string) []group {
	by := map[string][]string{}
	for _, s := range inputs {
		w := FirstWord(s)
		by[w] = append(by[w], s)
	}
	out := make([]group, 0, len(by))
	for w, items := range by {
		out = append(out, group{w, items})
	}
	sort.Slice(out, func(a, b int) bool {
		if len(out[a].items) != len(out[b].items) {
			return len(out[a].items) > len(out[b].items)
		}
		return out[a].word < out[b].word
	})
	return out
}

// Options shape a summary: how many first-word groups per decision or
// transition, and how many examples per group.
type Options struct {
	Groups, Samples int
}

func (o Options) write(b *strings.Builder, inputs []string) {
	for i, g := range groups(inputs) {
		if i == o.Groups {
			fmt.Fprintf(b, "    … %d more first words\n", len(groups(inputs))-o.Groups)
			break
		}
		fmt.Fprintf(b, "    %s %d\n", g.word, len(g.items))
		shown := map[string]bool{}
		for _, s := range g.items {
			if len(shown) == o.Samples {
				break
			}
			if e := Sample(s); !shown[e] {
				shown[e] = true
				fmt.Fprintf(b, "      %s\n", e)
			}
		}
	}
}

// Diff summarizes how head's decisions differ from base's: the inputs
// whose decision changed, by transition (most first), each by first word
// with examples.
func Diff(inputs, base, head []string, o Options) string {
	type key struct{ from, to string }
	by := map[key][]string{}
	changed := 0
	for i := range inputs {
		if base[i] == head[i] {
			continue
		}
		changed++
		k := key{base[i], head[i]}
		by[k] = append(by[k], inputs[i])
	}
	keys := make([]key, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		if len(by[keys[a]]) != len(by[keys[b]]) {
			return len(by[keys[a]]) > len(by[keys[b]])
		}
		return keys[a].from+keys[a].to < keys[b].from+keys[b].to
	})
	var b strings.Builder
	fmt.Fprintf(&b, "changed: %d of %d inputs\n", changed, len(inputs))
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s → %s: %d\n", Sample(k.from), Sample(k.to), len(by[k]))
		o.write(&b, by[k])
	}
	return b.String()
}

// Distribution summarizes decisions alone (no base to compare with): the
// inputs per decision, each by first word with examples.
func Distribution(inputs, head []string, o Options) string {
	by := map[string][]string{}
	for i, d := range head {
		by[d] = append(by[d], inputs[i])
	}
	ds := make([]string, 0, len(by))
	for d := range by {
		ds = append(ds, d)
	}
	sort.Slice(ds, func(a, b int) bool {
		if len(by[ds[a]]) != len(by[ds[b]]) {
			return len(by[ds[a]]) > len(by[ds[b]])
		}
		return ds[a] < ds[b]
	})
	var b strings.Builder
	fmt.Fprintf(&b, "decisions of %d inputs:\n", len(inputs))
	for _, d := range ds {
		fmt.Fprintf(&b, "  %s: %d\n", Sample(d), len(by[d]))
		o.write(&b, by[d])
	}
	return b.String()
}
