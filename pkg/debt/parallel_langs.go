package debt

import (
	"path"
	"regexp"
	"strings"
)

// Record types and enums of languages without a parser here, read by
// pattern: Python, Rust, Java, Kotlin, C# and Swift. Each yields what Go and
// TypeScript yield: a type's name and field names, and an enum's members
// as a list (lower-cased, so Planner and "planner" are the same value).

var (
	pyClass   = regexp.MustCompile(`^(\s*)class\s+([A-Za-z_]\w*)\s*(\(([^)]*)\))?\s*:`)
	pyField   = regexp.MustCompile(`^\s+([a-z_]\w*)\s*:\s*[^=\s]`)
	pySelf    = regexp.MustCompile(`self\.([a-z_]\w*)\s*(?::[^=]*)?=[^=]`)
	pyMember  = regexp.MustCompile(`^\s+([A-Z][A-Z0-9_]*)\s*=`)
	braceType = regexp.MustCompile(`^\s*((?:\w+\s+)*)(?:data\s+)?(class|record|struct|interface)\s+([A-Z]\w*)`)
	braceEnum = regexp.MustCompile(`^\s*((?:\w+\s+)*)enum\s+(?:class\s+)?([A-Z]\w*)`)
	// declField is a field or property declaration: Rust `name: T`, Kotlin
	// and Swift `val|var|let name: T`, Java and C# `T name;`, `T name = …`
	// or `T Name { get; … }`.
	declField = regexp.MustCompile(`^\s*(?:(?:pub(?:\([\w:]+\))?|public|private|protected|internal|static|final|readonly|const|volatile|transient|open|override|lateinit|fileprivate|weak|required)\s+)*` +
		`(?:(?:val|var|let)\s+(\w+)\s*:|(\w+)\s*:\s*[\w&'(\[]|[\w<>\[\],.?]+\s+(\w+)\s*(?:=|;|\{\s*get))`)
	ctorParam = regexp.MustCompile(`(?:val|var)?\s*(\w+)\s*:\s*[\w<>?,.\[\] ]+|[\w<>\[\].?]+\s+(\w+)\s*$`)
	enumIdent = regexp.MustCompile(`^[A-Za-z_]\w*$`)
	// nextDecl starts another declaration: the one before it had no body.
	nextDecl = regexp.MustCompile(`\b(class|record|struct|interface|enum|object|fun|fn|func|impl|trait)\b`)
)

// langTypes are the record types of a Python, Rust, Java, Kotlin, C# or
// Swift file.
func langTypes(file string, lines []string) []shape {
	var out []shape
	switch path.Ext(file) {
	case ".py":
		for i, l := range lines {
			m := pyClass.FindStringSubmatch(l)
			if m == nil || strings.Contains(m[4], "Enum") {
				continue
			}
			names := map[string]bool{}
			end := pyBody(lines, i, len(m[1]), func(b string) {
				if f := pyField.FindStringSubmatch(b); f != nil && indent(b) == indent(firstBody(lines, i)) {
					names[f[1]] = true
				}
				for _, s := range pySelf.FindAllStringSubmatch(b, -1) {
					names[s[1]] = true
				}
			})
			out = append(out, shape{Name: m[2], Line: i + 1, End: end + 1, Members: sortedKeys(names), Exported: !strings.HasPrefix(m[2], "_")})
		}
	case ".rs", ".java", ".kt", ".kts", ".cs", ".swift":
		for i, l := range lines {
			m := braceType.FindStringSubmatch(l)
			if m == nil || strings.Contains(m[1], "enum") {
				continue
			}
			names := map[string]bool{}
			if open := strings.Index(l, "("); open >= 0 && (strings.Contains(m[1], "data") || m[2] == "record" || strings.Contains(l, "data class")) {
				head := l[open+1:]
				if c := strings.Index(head, ")"); c >= 0 {
					head = head[:c]
				}
				for _, p := range strings.Split(head, ",") {
					if c := ctorParam.FindStringSubmatch(strings.TrimSpace(p)); c != nil {
						names[strings.ToLower(c[1]+c[2])] = true
					}
				}
			}
			end := braceBody(lines, i, func(b string) {
				if strings.Contains(b, "(") && !strings.Contains(b, "=") {
					return // a method, not a field
				}
				if f := declField.FindStringSubmatch(b); f != nil {
					names[strings.ToLower(f[1]+f[2]+f[3])] = true
				}
			})
			mods := " " + m[1]
			out = append(out, shape{Name: m[3], Line: i + 1, End: end + 1, Members: sortedKeys(names),
				Exported: !strings.Contains(mods, " private ") && !strings.Contains(mods, " fileprivate ") && (path.Ext(file) != ".rs" || strings.Contains(mods, "pub"))})
		}
	}
	return out
}

// langEnums are the enums of a Python, Rust, Java, Kotlin, C# or Swift file
// as lists of their lower-cased members.
func langEnums(file string, lines []string) []shape {
	var out []shape
	add := func(i, end int, vals map[string]bool) {
		out = append(out, shape{Line: i + 1, End: end + 1, Members: sortedKeys(vals)})
	}
	switch path.Ext(file) {
	case ".py":
		for i, l := range lines {
			m := pyClass.FindStringSubmatch(l)
			if m == nil || !strings.Contains(m[4], "Enum") {
				continue
			}
			vals := map[string]bool{}
			end := pyBody(lines, i, len(m[1]), func(b string) {
				if f := pyMember.FindStringSubmatch(b); f != nil {
					vals[strings.ToLower(f[1])] = true
				}
			})
			add(i, end, vals)
		}
	case ".rs", ".java", ".kt", ".kts", ".cs", ".swift":
		for i, l := range lines {
			if braceEnum.FindStringSubmatch(l) == nil {
				continue
			}
			vals := map[string]bool{}
			stop, swift := false, path.Ext(file) == ".swift"
			end := braceBody(lines, i, func(b string) {
				if stop {
					return
				}
				b = strings.TrimSpace(b)
				if swift {
					if !strings.HasPrefix(b, "case ") {
						return // a computed property or method, not a member
					}
					b = strings.TrimPrefix(b, "case ")
				}
				if k := strings.Index(b, ";"); k >= 0 { // Java: members end at the first ';'
					b, stop = b[:k], true
				}
				for _, part := range strings.Split(b, ",") {
					name := strings.TrimSpace(part)
					if k := strings.IndexAny(name, "(={ "); k >= 0 {
						name = name[:k]
					}
					if enumIdent.MatchString(name) {
						vals[strings.ToLower(name)] = true
					}
				}
			})
			add(i, end, vals)
		}
	}
	return out
}

// braceBody calls f with each line at depth one of the brace block opened
// on line i, and returns the block's last line. A declaration with no body
// (a Kotlin data class, a Rust newtype, a C# positional record) ends where a
// ';' or another declaration comes before any '{': the next block is not its.
func braceBody(lines []string, i int, f func(string)) int {
	depth, opened, oneLine := 0, false, false
	for j := i; j < len(lines) && j < i+300; j++ {
		l := lines[j]
		if !opened {
			pre := l
			if k := strings.Index(l, "{"); k >= 0 {
				pre = l[:k]
			}
			if strings.Contains(pre, ";") || (j > i && nextDecl.MatchString(pre)) {
				return i
			}
		}
		if opened && depth == 1 {
			f(l)
		}
		for k := 0; k < len(l); k++ {
			switch l[k] {
			case '{':
				depth++
				if !opened && j == i && !oneLine {
					if c := strings.LastIndex(l, "}"); c > k {
						oneLine = true
						f(l[k+1 : c]) // a one-line block, read once
					}
				}
				opened = true
			case '}':
				depth--
			}
		}
		if opened && depth <= 0 {
			return j
		}
	}
	return i
}

// pyBody calls f with each line of the Python block under line i (deeper
// than ind), and returns its last line.
func pyBody(lines []string, i, ind int, f func(string)) int {
	end := i
	for j := i + 1; j < len(lines) && j < i+300; j++ {
		l := lines[j]
		if strings.TrimSpace(l) == "" {
			continue
		}
		if indent(l) <= ind {
			break
		}
		f(l)
		end = j
	}
	return end
}

func firstBody(lines []string, i int) string {
	for j := i + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) != "" {
			return lines[j]
		}
	}
	return ""
}

func indent(l string) int { return len(l) - len(strings.TrimLeft(l, " \t")) }
