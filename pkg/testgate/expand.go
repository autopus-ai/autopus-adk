package testgate

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	// varRef is $NAME, $1, ${NAME} and ${NAME:-default}; ${NAME:?text} reads
	// as ${NAME}.
	varRef     = regexp.MustCompile(`\$(?:\{([A-Za-z_][A-Za-z0-9_]*|[0-9])(?::([-?])([^${}]*))?\}|([A-Za-z_][A-Za-z0-9_]*|[0-9]))`)
	arrayStart = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)(\+?)=$`)
	arrayRef   = regexp.MustCompile(`^\$\{([A-Za-z_][A-Za-z0-9_]*)\[[@*]\]\}$`)
)

// setArray records NAME=( ... ) or NAME+=( ... ), resolved now.
func (w *walker) setArray(name string, words []string, extend bool) {
	var items []string
	if extend {
		items = slices.Clone(w.arrays[name])
	}
	for _, word := range w.splice(words) {
		if value, ok := w.expand(word); ok {
			word = value
		}
		items = append(items, word)
	}
	w.arrays = maps.Clone(w.arrays)
	if w.arrays == nil {
		w.arrays = map[string][]string{}
	}
	w.arrays[name] = items
}

// splice puts the items of a known array where "${NAME[@]}" stands.
func (w *walker) splice(words []string) []string {
	var out []string
	for i, word := range words {
		if m := arrayRef.FindStringSubmatch(word); m != nil {
			if items, ok := w.arrays[m[1]]; ok {
				if out == nil {
					out = slices.Clone(words[:i])
				}
				out = append(out, items...)
				continue
			}
		}
		if out != nil {
			out = append(out, word)
		}
	}
	if out == nil {
		return words
	}
	return out
}

func (w *walker) reason(word string) {
	if value, ok := strings.CutPrefix(word, ReasonVar+"="); ok && strings.TrimSpace(value) != "" {
		w.out.Reason = strings.TrimSpace(value)
	}
}

func (w *walker) assign(word string) {
	w.reason(word)
	m := assignWord.FindStringSubmatch(word)
	if m == nil {
		return
	}
	value, ok := w.expand(word[len(m[0]):])
	if !ok {
		value = unknownWord
	}
	w.env[m[1]] = value
}

// lookup reads a variable of the command line, or of this machine when the
// command runs here.
func (w *walker) lookup(name string) (string, bool) {
	if value, set := w.env[name]; set {
		return value, true
	}
	if w.ci {
		return "", false
	}
	return os.LookupEnv(name)
}

// expand resolves $NAME and ${NAME}; ok is false when something is left that
// only a shell can resolve.
func (w *walker) expand(word string) (string, bool) {
	ok := true
	if root := RepoRoot(w.dir); root != "" {
		word = topLevel.ReplaceAllLiteralString(word, root)
	}
	out := varRef.ReplaceAllStringFunc(word, func(ref string) string {
		m := varRef.FindStringSubmatch(ref)
		name := m[1] + m[4]
		value, set := w.lookup(name)
		if m[2] == "-" && value == "" {
			return m[3]
		}
		if set {
			ok = ok && !strings.Contains(value, unknownWord)
			return value
		}
		ok = false
		return ref
	})
	if strings.ContainsAny(out, "$`") {
		return out, false
	}
	if out == "~" || strings.HasPrefix(out, "~/") {
		home, err := os.UserHomeDir()
		if err != nil || w.ci {
			return out, false
		}
		out = home + out[1:]
	}
	return out, ok
}

// path resolves a word against the current directory, "" when unknown.
func (w *walker) path(word string) string {
	value, ok := w.expand(word)
	switch {
	case !ok || value == "":
		return ""
	case filepath.IsAbs(value):
		return filepath.Clean(value)
	case w.dir == "":
		return ""
	}
	return filepath.Join(w.dir, value)
}
