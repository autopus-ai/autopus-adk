package verifygate

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// SkippedTest is a test the change added or edited that ran and proved
// nothing: it skipped itself, or every one of its subtests did.
type SkippedTest struct {
	Key    string `json:"key"` // "import/path.TestName"
	File   string `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason,omitempty"`
}

// TestOutcome is what one test proved in a `go test -json` run.
type TestOutcome struct {
	// Action is pass, fail or skip; skip also when only its subtests were.
	Action  string
	Skipped bool
	Reason  string
}

// GoTestOutcomes reads the ended tests of a `go test -json` log, subtests
// included, by "import/path.TestName/sub". A test whose every leaf subtest was skipped counts as skipped, though Go
// reports it as passed.
func GoTestOutcomes(log []byte) map[string]TestOutcome {
	type node struct {
		action string
		last   string
		child  bool
	}
	nodes := map[string]*node{}
	get := func(key string) *node {
		if nodes[key] == nil {
			nodes[key] = &node{}
		}
		return nodes[key]
	}
	sc := bufio.NewScanner(bytes.NewReader(log))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var ev goTestEvent
		line := sc.Bytes()
		if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &ev) != nil || ev.Test == "" || ev.Package == "" {
			continue
		}
		n := get(ev.Package + "\x00" + ev.Test)
		if i := strings.LastIndexByte(ev.Test, '/'); i >= 0 {
			get(ev.Package + "\x00" + ev.Test[:i]).child = true
		}
		switch ev.Action {
		case "output":
			if text := strings.TrimSpace(ev.Output); text != "" && !strings.HasPrefix(text, "===") && !strings.HasPrefix(text, "---") {
				n.last = text
			}
		case "pass", "fail", "skip":
			// Under -count a test that ran once was not skipped.
			if n.action == "" || n.action == "skip" || ev.Action == "fail" {
				n.action = ev.Action
			}
		}
	}
	leaves := map[string][]*node{}
	for key, n := range nodes {
		for at := key; !n.child; { // a leaf counts for every test above it
			i := strings.LastIndexByte(at, '/')
			if i <= strings.IndexByte(at, 0) {
				break
			}
			at = at[:i]
			leaves[at] = append(leaves[at], n)
		}
	}
	out := map[string]TestOutcome{}
	for key, n := range nodes {
		pkg, test, _ := strings.Cut(key, "\x00")
		if n.action == "" {
			continue
		}
		o := TestOutcome{Action: n.action, Skipped: n.action == "skip", Reason: n.last}
		subs := leaves[key]
		if n.action == "pass" && len(subs) > 0 && !slices.ContainsFunc(subs, func(s *node) bool { return s.action != "skip" }) {
			o.Action, o.Skipped = "skip", true
			var reasons []string
			for _, s := range subs {
				if s.last != "" {
					reasons = append(reasons, s.last)
				}
			}
			slices.Sort(reasons)
			o.Reason = "every subtest was skipped"
			if len(reasons) > 0 {
				o.Reason += ": " + reasons[0]
			}
		}
		out[pkg+"."+test] = o
	}
	return out
}

// ChangedTest is a top-level Go test with a line the change adds or edits.
type ChangedTest struct {
	Dir, Name, File string
	Line            int
	// Skips is the line of the first Skip call in its body, 0 for none;
	// Always marks one no condition guards.
	Skips  int
	Always bool
	// Allowed: `autopus:allow skipped-test <reason>` in it or its doc comment.
	Allowed bool
}

var allowSkipRe = regexp.MustCompile(`(?m)^[\s/*]*autopus:allow\s+skipped-test\s+\S`)

// ChangedTests lists the Go tests with an added or edited line.
func ChangedTests(root string, added Added) []ChangedTest {
	var out []ChangedTest
	for _, f := range added.Files() {
		if !strings.HasSuffix(f, "_test.go") || strings.Contains("/"+f, "/testdata/") || strings.HasPrefix(f, "vendor/") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f, src, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			continue
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !goTestName.MatchString(fn.Name.Name) || fn.Name.Name == "TestMain" {
				continue
			}
			from, to := fset.Position(fn.Pos()).Line, fset.Position(fn.End()).Line
			if !added.Touches(f, from, to) {
				continue
			}
			t := ChangedTest{Dir: path.Dir(f), Name: fn.Name.Name, File: f, Line: from}
			t.Skips, t.Always = skipCall(fset, fn)
			start := fn.Pos()
			if fn.Doc != nil {
				start = fn.Doc.Pos()
			}
			for _, c := range file.Comments {
				if c.Pos() >= start && c.End() <= fn.End() && slices.ContainsFunc(c.List, func(l *ast.Comment) bool {
					return allowSkipRe.MatchString(l.Text)
				}) {
					t.Allowed = true
				}
			}
			out = append(out, t)
		}
	}
	return out
}

// Files lists the files with added lines, sorted.
func (a Added) Files() []string {
	var out []string
	for f := range a.Lines {
		out = append(out, f)
	}
	for f := range a.Whole {
		if a.Lines[f] == nil {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out
}

// skipCall finds the first Skip, Skipf or SkipNow on the test's own
// parameter; always is true for one that is a statement of the body itself with no
// return before it.
func skipCall(fset *token.FileSet, fn *ast.FuncDecl) (line int, always bool) {
	param := ""
	if len(fn.Type.Params.List) == 1 && len(fn.Type.Params.List[0].Names) == 1 {
		param = fn.Type.Params.List[0].Names[0].Name
	}
	isSkip := func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, sel.Sel.Name) {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && id.Name == param
	}
	for _, st := range fn.Body.List {
		if ex, ok := st.(*ast.ExprStmt); ok && isSkip(ex.X) {
			return fset.Position(ex.Pos()).Line, true
		}
		if mayReturn(st) {
			break
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, lit := n.(*ast.FuncLit); lit {
			return false // a subtest's own skip leaves the other subtests
		}
		if line == 0 && n != nil && isSkip(n) {
			line = fset.Position(n.Pos()).Line
		}
		return line == 0
	})
	return line, false
}

// mayReturn reports a statement that can end the function.
func mayReturn(st ast.Stmt) bool {
	found := false
	ast.Inspect(st, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt, *ast.BranchStmt:
			found = true
		}
		return !found
	})
	return found
}

// Unproven matches the changed tests with the outcomes of a run: the ones
// that were skipped without a stated reason to allow it, and the ones the
// run does not mention.
func Unproven(root string, tests []ChangedTest, outcomes map[string]TestOutcome) (skipped []SkippedTest, absent []ChangedTest) {
	for _, t := range tests {
		if t.Allowed {
			continue
		}
		key := importPath(root, t.Dir) + "." + t.Name
		o, ok := outcomes[key]
		switch {
		case !ok:
			absent = append(absent, t)
		case o.Skipped:
			skipped = append(skipped, SkippedTest{Key: key, File: t.File, Line: t.Line, Reason: o.Reason})
		}
	}
	return skipped, absent
}

// importPath is the import path of a directory of root, by the nearest
// go.mod at or above it.
func importPath(root, dir string) string {
	for at := dir; ; at = path.Dir(at) {
		if module := goModule(filepath.Join(root, filepath.FromSlash(at))); module != "" {
			rel := strings.TrimPrefix(strings.TrimPrefix(dir, at), "/")
			if at == "." && dir != "." {
				rel = dir
			}
			return strings.TrimSuffix(module+"/"+rel, "/")
		}
		if at == "." {
			return dir
		}
	}
}

// skippedInRun are the changed tests a finished run skipped.
func skippedInRun(ctx context.Context, root string, logs [][]byte) []SkippedTest {
	if len(logs) == 0 {
		return nil
	}
	outcomes := map[string]TestOutcome{}
	for _, log := range logs {
		for key, o := range GoTestOutcomes(log) {
			outcomes[key] = o // the later step ran the whole package
		}
	}
	skipped, _ := Unproven(root, ChangedTests(root, AddedLines(ctx, root)), outcomes)
	return skipped
}
