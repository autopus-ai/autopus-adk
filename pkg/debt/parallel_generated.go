package debt

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	tsWireHeader    = regexp.MustCompile(`^// (?:autopus:generated\b|Code generated\b.*DO NOT EDIT\b)`)
	tsWireExport    = regexp.MustCompile(`(?m)^[ \t]*export\s+(?:interface|type)\s+([A-Z]\w*)\s*(?:[={]|extends\b)`)
	tsWireImport    = regexp.MustCompile(`(?m)^[ \t]*import\s+(?:type\s+)?(\*\s+as\s+\w+|\{[^}]*\})\s+from\s+['"](\.{1,2}/[^'"\r\n]+)['"]`)
	tsWireBase      = regexp.MustCompile(`^(?:export\s+)?(?:type\s+\w+\s*=\s*(.*?)\s*&|interface\s+\w+\s+extends\s+(\w+(?:\.\w+)?))\s*\{`)
	tsWireWrapper   = regexp.MustCompile(`^(?:Required|Partial|Readonly)\s*<(.+)>$`)
	tsWireSelection = regexp.MustCompile(`^(?:Omit|Pick)\s*<(.+),\s*['"]\w+['"](?:\s*\|\s*['"]\w+['"])*\s*>$`)
)

// Generated files are not candidates themselves. Keep only direct type exports
// so changing the generator output invalidates evidence even on a warm scan.
func generatedTSExports(root, file string) map[string]bool {
	if !strings.HasSuffix(file, ".generated.ts") && !strings.HasSuffix(file, ".gen.ts") {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil
	}
	lines := strings.Split(string(data), "\n")
	header := strings.TrimSpace(lines[0])
	if !tsWireHeader.MatchString(header) {
		return nil
	}
	code, top := tsWireLines(lines)
	exports := make(map[string]bool)
	for i, line := range code {
		if m := tsWireExport.FindStringSubmatch(line); top[i] && m != nil {
			exports[m[1]] = true
		}
	}
	return exports
}

// Nested namespaces can shadow both the imported name and the target
// declaration. Count only braces outside comments and string literals.
func tsWireLines(lines []string) ([]string, []bool) {
	code, _ := maskSource("ts", lines)
	top := make([]bool, len(code))
	depth := 0
	for i, line := range code {
		top[i] = depth == 0
		body := blankStrings(line, "\"'`")
		depth += strings.Count(body, "{") - strings.Count(body, "}")
	}
	return code, top
}

// The record reader can miss fields split across a line boundary or stop
// before another union arm. Keep the warning whenever coverage is uncertain.
func completeTSView(code []string, record shape) bool {
	body := blankStrings(strings.Join(code[record.Line-1:record.End], "\n"), "\"'`")
	fields, tail, closed := strings.Cut(body, "}")
	if !closed || strings.Count(fields, ":") != len(record.Members) {
		return false
	}
	if tail = strings.TrimSpace(tail); tail != "" {
		return tail == ";"
	}
	for _, line := range code[record.End:] {
		if next := strings.TrimSpace(line); next != "" {
			return !strings.HasPrefix(next, "|") && !strings.HasPrefix(next, "&")
		}
	}
	return true
}

type tsWireBinding struct{ module, original string }

// Note only a generated base, not references within a field or a union.
// Unsupported expressions keep the normal name comparison.
func linkGeneratedTS(file string, lines []string, records []shape) {
	if len(records) == 0 {
		return
	}
	code, top := tsWireLines(lines)
	imports := map[string]tsWireBinding{}
	for _, m := range tsWireImport.FindAllStringSubmatch(strings.Join(code, "\n"), -1) {
		module := path.Join(path.Dir(file), m[2])
		if !strings.HasSuffix(module, ".ts") {
			module += ".ts"
		}
		if strings.HasPrefix(m[1], "*") {
			imports[strings.Fields(m[1])[2]] = tsWireBinding{module, "*"}
			continue
		}
		for _, spec := range strings.Split(strings.Trim(m[1], "{}"), ",") {
			names := strings.Fields(strings.TrimPrefix(strings.TrimSpace(spec), "type "))
			if len(names) == 1 || (len(names) == 3 && names[1] == "as") {
				imports[names[len(names)-1]] = tsWireBinding{module, names[0]}
			}
		}
	}
	for i, record := range records {
		m := tsWireBase.FindStringSubmatch(strings.TrimSpace(code[record.Line-1]))
		if m == nil || !top[record.Line-1] || !completeTSView(code, record) {
			continue
		}
		ref := m[1] + m[2]
		for {
			inner := tsWireWrapper.FindStringSubmatch(ref)
			if inner == nil {
				inner = tsWireSelection.FindStringSubmatch(ref)
			}
			if inner == nil {
				break
			}
			ref = strings.TrimSpace(inner[1])
		}
		local, typ, qualified := strings.Cut(ref, ".")
		b := imports[local]
		if (qualified && b.original == "*" && typ == record.Name) || (!qualified && b.original == record.Name) {
			records[i].BaseModule = b.module
		}
	}
}

// A generated base explains a shared name, but not hand-written fields or
// lists. Filter after matching declarations: projects that already declared
// these aliases must not get a stale row or spend that row on a manual copy.
func withoutGeneratedNames(items []Item, files []string, entries map[string]*fileEntry) []Item {
	derived := make(map[string]bool)
	for _, file := range files {
		for _, typ := range entries[file].Types {
			if typ.BaseModule == "" {
				continue
			}
			if mod := entries[typ.BaseModule]; mod != nil && mod.GeneratedExports[typ.Name] {
				derived[fmt.Sprintf("%s:%d", file, typ.Line)] = true
			}
		}
	}
	if len(derived) == 0 {
		return items
	}
	out := items[:0]
	for _, it := range items {
		if it.Kind == KindMirror && parallelKind(it.Key) == "name" {
			if derived[fmt.Sprintf("%s:%d", it.File, it.Line)] {
				continue
			}
			peers, ends := it.Also[:0], it.Ends[:1]
			for i, peer := range it.Also {
				if !derived[peer] {
					peers = append(peers, peer)
					ends = append(ends, it.Ends[i+1])
				}
			}
			if len(peers) == 0 {
				continue
			}
			it.Also, it.Ends = peers, ends
		}
		out = append(out, it)
	}
	return out
}
