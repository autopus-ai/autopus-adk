package impact

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/jstext"
	"github.com/insajin/autopus-adk/pkg/qa/testpath"
)

// StaleMock is an object in test data that has the fields of a response
// type but not the one the change added to it.
type StaleMock struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Type  string `json:"type"`
	At    string `json:"at"` // where the type is declared
	Field string `json:"field"`
}

func (s StaleMock) String() string {
	return fmt.Sprintf("%s:%d answers like %s (%s) but has no %q", s.File, s.Line, s.Type, s.At, s.Field)
}

// wireType is a type that crosses the API: its field names on the wire.
type wireType struct {
	name, at   string
	old, added []string
	optional   []string // a mock may leave these out
}

// requestType is a type a client sends: no mock answers with it. Go's own
// testdata is left out too: the Go tests that read it are in the plan.
var requestType = regexp.MustCompile(`(?i)(?:request|req|params|input|payload)$`)

const (
	maxStaleMocks = 20
	maxMockBytes  = 4 << 20
)

// StaleMocks compares the test data of root with the fields the change
// since base added to its wire types: Go structs with json tags and
// TypeScript interfaces and object types. It reports mocks the change did
// not bring along; a match on names is a lead, not proof.
func StaleMocks(ctx context.Context, root, base string, changed []string) []StaleMock {
	var kinds []wireType
	for _, f := range changed {
		if !productFile(f) || testData(f) {
			continue
		}
		var fields func([]byte) map[string]wireType
		switch {
		case path.Ext(f) == ".go" && !strings.HasSuffix(f, "_test.go"):
			fields = goWire
		case script(f):
			fields = tsWire
		default:
			continue
		}
		now, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		then, err := gitOutput(ctx, root, "show", base+":"+f)
		if err != nil {
			continue // a new type has no older mock
		}
		before := fields([]byte(then))
		for name, t := range fields(now) {
			prev, ok := before[name]
			if !ok || len(prev.old) < 2 || requestType.MatchString(name) {
				continue
			}
			w := wireType{name: name, at: f + ":" + t.at, old: prev.old}
			for _, n := range t.old {
				if !slices.Contains(prev.old, n) && !slices.Contains(t.optional, n) {
					w.added = append(w.added, n)
				}
			}
			if len(w.added) > 0 {
				kinds = append(kinds, w)
			}
		}
	}
	if len(kinds) == 0 {
		return nil
	}
	slices.SortFunc(kinds, func(a, b wireType) int { return strings.Compare(a.at, b.at) })
	list, err := gitOutput(ctx, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil
	}
	var out []StaleMock
	for _, f := range unique(strings.Split(list, "\x00")) {
		if ctx.Err() != nil || len(out) >= maxStaleMocks {
			break
		}
		if strings.Contains("/"+f, "/testdata/") || !productFile(f) || !testData(f) || !(script(f) || path.Ext(f) == ".json") {
			continue
		}
		data, ok := readRegular(filepath.Join(root, filepath.FromSlash(f)))
		if !ok || !slices.ContainsFunc(kinds, func(k wireType) bool { return strings.Contains(data, k.old[0]) || strings.Contains(data, k.old[1]) }) {
			continue
		}
		objects := objectKeys(data)
		for _, k := range kinds {
			for _, o := range objects {
				if missing := k.staleIn(o); missing != "" {
					out = append(out, StaleMock{File: f, Line: o.line, Type: k.name, At: k.at, Field: missing})
					break // one place per file and type is enough to open it
				}
			}
		}
	}
	return out[:min(len(out), maxStaleMocks)]
}

func readRegular(name string) (string, bool) {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMockBytes {
		return "", false
	}
	data, err := os.ReadFile(name)
	return string(data), err == nil
}

// mockDirs hold stand-ins for a server, beside the directories testpath knows.
var mockDirs = map[string]bool{"fixtures": true, "__fixtures__": true, "mocks": true, "__mocks__": true, "msw": true}

// testData is a file that stands in for the product in tests.
func testData(f string) bool {
	return testpath.IsTestPath(f) || slices.ContainsFunc(strings.Split(path.Dir(f), "/"), func(d string) bool { return mockDirs[d] })
}

// staleIn is the first added field an object of this type lacks, or "". An
// object is of the type when it has most of the older fields, at least
// three, or all of them and nothing else, and is not a spread of another.
func (k wireType) staleIn(o object) string {
	if o.spread {
		return ""
	}
	hits := 0
	for _, f := range k.old {
		if slices.Contains(o.keys, f) {
			hits++
		}
	}
	whole := hits == len(k.old) && len(o.keys) == hits
	if !whole && (hits < 3 || 10*hits < 6*len(k.old) || 2*hits < len(o.keys)) {
		return ""
	}
	for _, f := range k.added {
		if !slices.Contains(o.keys, f) {
			return f
		}
	}
	return ""
}

func goWire(src []byte) map[string]wireType {
	out := map[string]wireType{}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "", src, parser.SkipObjectResolution)
	if err != nil {
		return out
	}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			ts, ok := sp.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			w := wireType{name: ts.Name.Name, at: strconv.Itoa(set.Position(ts.Pos()).Line)}
			for _, f := range st.Fields.List {
				if f.Tag == nil {
					continue
				}
				tag, _ := strconv.Unquote(f.Tag.Value)
				if name, opts, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ","); name != "" && name != "-" {
					w.old = append(w.old, name)
					if strings.Contains(opts, "omitempty") || strings.Contains(opts, "omitzero") {
						w.optional = append(w.optional, name)
					}
				}
			}
			out[w.name] = w
		}
	}
	return out
}

var (
	tsType = regexp.MustCompile(`(?m)^[ \t]*(?:export\s+)?(?:default\s+)?(?:declare\s+)?(?:interface|type)\s+(\w+)`)
	// A bracket left in the text means a method, not a field.
	tsField = regexp.MustCompile(`(?:^|[\n;,])\s*(?:readonly\s+)?["']?([A-Za-z_$][\w$-]*)["']?(\??)\s*:`)
)

// tsWire reads the object types of a script by the fields written in them:
// the body of an interface, and the first object of a type (type A = Base &
// {…}, Readonly<{…}>).
func tsWire(src []byte) map[string]wireType {
	out := map[string]wireType{}
	text := jstext.Mask(string(src), false)
	for _, m := range tsType.FindAllStringSubmatchIndex(text, -1) {
		body := typeBody(text[m[1]:])
		if body < 0 {
			continue
		}
		w := wireType{name: text[m[2]:m[3]], at: strconv.Itoa(1 + strings.Count(text[:m[2]], "\n"))}
		for _, f := range tsField.FindAllStringSubmatch(ownLevel(text[m[1]+body:]), -1) {
			w.old = append(w.old, f[1])
			if f[2] != "" {
				w.optional = append(w.optional, f[1])
			}
		}
		out[w.name] = w
	}
	return out
}

// typeBody is the offset after the brace that opens a declaration's object,
// or -1: type parameters and extends clauses before it are passed over.
func typeBody(s string) int {
	at, angle, assigned := -1, 0, false
	jstext.Scan(s, func(i int, c byte, k jstext.Kind) bool {
		switch {
		case k != jstext.Code:
		case c == '{' && (angle == 0 || assigned):
			at = i + 1
			return false
		case c == '<':
			angle++
		case c == '>' && i > 0 && s[i-1] == '=':
			return false // a function type
		case c == '>':
			angle--
		case c == '=' && angle == 0:
			assigned = true
		case c == ';', c == '(', c == '\n' && assigned && strings.TrimSpace(s[:i]) != "" && ended(s[:i], s[i:]):
			return false
		}
		return true
	})
	return at
}

// ended reports a line break that ends a type alias.
func ended(before, after string) bool {
	before, after = strings.TrimSpace(before), strings.TrimSpace(after)
	return !strings.HasSuffix(before, "=") && !strings.HasSuffix(before, "&") && !strings.HasSuffix(before, "|") && !strings.HasSuffix(before, "<") &&
		!strings.HasPrefix(after, "&") && !strings.HasPrefix(after, "|") && !strings.HasPrefix(after, "{")
}

// ownLevel is the body that starts after an opening brace, up to its close,
// with the inside of nested brackets left out.
func ownLevel(s string) string {
	var b strings.Builder
	depth := 0
	jstext.Scan(s, func(_ int, c byte, k jstext.Kind) bool {
		open, shut := k == jstext.Code && strings.IndexByte("{([<", c) >= 0, k == jstext.Code && strings.IndexByte("})]", c) >= 0
		switch {
		case shut && depth == 0:
			return false
		case shut || c == '>' && k == jstext.Code && depth > 0:
			depth--
		case open:
			if depth == 0 {
				b.WriteByte(c)
			}
			depth++
		case depth == 0:
			b.WriteByte(c)
		}
		return true
	})
	return b.String()
}
