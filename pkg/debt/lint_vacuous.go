package debt

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"sort"
	"strings"
)

// KindVacuous is a test that cannot fail for the reason it exists: it
// asserts nothing, or asserts only that a result is empty, zero, nil or
// error-free while no test in its file shows the same function returning
// something. A check of "none" passes just as well when the code is broken.
const KindVacuous Kind = "vacuous-test"

const independentCheckPrefix = string(KindVacuous) + "\x00expectation\x00"

var allowVacuousRe = regexp.MustCompile(`^[\s/*#!-]*autopus:allow\s+vacuous-test\s+\S`)

// negativeAsserts pass on an empty, zero or missing result.
var negativeAsserts = map[string]bool{"Empty": true, "Zero": true, "NoError": true, "Nil": true, "False": true,
	"NotContains": true, "NoFileExists": true, "NoDirExists": true, "Emptyf": true, "Zerof": true, "NoErrorf": true,
	"Nilf": true, "Falsef": true, "NotContainsf": true}

// assertMethods are the testify assertions, by name, on any receiver but t.
var assertMethods = map[string]bool{"Equal": true, "EqualValues": true, "NotEqual": true, "True": true, "Contains": true,
	"NotEmpty": true, "Len": true, "NotNil": true, "Error": true, "ErrorIs": true, "ErrorContains": true, "ErrorAs": true,
	"Greater": true, "GreaterOrEqual": true, "Less": true, "LessOrEqual": true, "Positive": true, "Negative": true,
	"Regexp": true, "JSONEq": true, "ElementsMatch": true, "Subset": true, "FileExists": true, "DirExists": true,
	"Same": true, "Panics": true, "PanicsWithValue": true, "InDelta": true, "WithinDuration": true, "IsType": true,
	"Implements": true, "Eventually": true, "Condition": true, "Fail": true, "FailNow": true, "Equalf": true, "Truef": true,
	"Containsf": true, "Lenf": true, "NotEmptyf": true, "Errorf": true, "NotPanics": true}

// goAssertion is one assertion of a test: whether it can only pass on
// "nothing", and the function whose result it checks ("" when unknown).
type goAssertion struct {
	negative bool
	subject  string
}

// vacTest is a test that may be vacuous, as one file shows it: it asserts
// nothing (Subjects empty), or only "nothing" about the functions in
// Subjects. Whether another test of the package shows one of them
// returning something is settled when the package's files are joined.
type vacTest struct {
	Name              string
	Line, End         int
	Subjects          []string
	Reason, Predicate string
	BuiltinLen        string
	Command           bool // a failed external tool produced the empty result
	Allowed           bool // `autopus:allow vacuous-test <reason>` above it
}

// helperArg is a call handing t to a helper, with the functions whose
// results it hands over.
type helperArg struct {
	Helper   string
	Subjects []string
}

// vacFile is what a test file says about vacuous tests: its candidates,
// the functions its assertions show returning something, the helpers it
// calls with t and the helpers it defines that assert something positive.
// TypeScript files are settled on their own (Items).
type vacFile struct {
	Tests      []vacTest
	Positive   []string
	HelperArgs []helperArg
	PosHelpers []string
	Items      []Item
}

// vacuousGo reads a Go test file's tests.
func vacuousGo(fset *token.FileSet, f *ast.File, lines []string) *vacFile {
	_, comments := maskSource("go", lines)
	out := &vacFile{}
	positive := map[string]bool{}
	imports := goImportNames(f)
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		tv := testingParam(fn)
		if tv == "" {
			continue
		}
		r := readGoTest(fn, tv)
		isTest := strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain"
		if isTest && goCommandFailure(f, fn, tv) {
			line := fset.Position(fn.Pos()).Line
			out.Tests = append(out.Tests, vacTest{
				Name: fn.Name.Name, Line: line, End: fset.Position(fn.End()).Line,
				Command: true, Allowed: allowVacuous(comments, line),
			})
			continue
		}
		if isTest && !r.other && !r.fails && len(r.asserts) == 1 {
			if reason, pred := uninformativeCheck(fn.Body, tv); reason != "" {
				line := fset.Position(fn.Pos()).Line
				test := vacTest{
					Name: fn.Name.Name, Line: line, End: fset.Position(fn.End()).Line,
					Reason: reason, Allowed: allowVacuous(comments, line),
				}
				if pred == "len" {
					if imports["len"] {
						continue
					}
					test.BuiltinLen = f.Name.Name
				} else if pred != "" {
					test.Predicate = f.Name.Name + "." + pred
				}
				out.Tests = append(out.Tests, test)
				continue
			}
		}
		for _, s := range r.positive {
			positive[s] = true
		}
		out.HelperArgs = append(out.HelperArgs, r.helperArgs...)
		if !isTest {
			if r.checksSomething() {
				out.PosHelpers = append(out.PosHelpers, fn.Name.Name)
			}
			continue
		}
		if r.other || r.fails {
			continue
		}
		t := vacTest{Name: fn.Name.Name, Line: fset.Position(fn.Pos()).Line, End: fset.Position(fn.End()).Line}
		t.Allowed = allowVacuous(comments, t.Line)
		known := true
		for _, a := range r.asserts {
			if !a.negative || a.subject == "" {
				known = false
				break
			}
			t.Subjects = append(t.Subjects, a.subject)
		}
		if known {
			out.Tests = append(out.Tests, t)
		}
	}
	out.Positive = sortedKeys(positive)
	return out
}

// allowVacuous reports an allow comment on a test's first line or the
// line above it.
func allowVacuous(comments []string, line int) bool {
	for _, i := range []int{line - 1, line - 2} {
		if i >= 0 && i < len(comments) && allowVacuousRe.MatchString(comments[i]) {
			return true
		}
	}
	return false
}

// vacuousItems joins each package's test files: a candidate is vacuous
// when it asserts nothing, or when no test or helper of its package shows
// any of its functions returning something.
func vacuousItems(files []string, entries map[string]*fileEntry) []Item {
	type pkg struct {
		positive map[string]bool
		helpers  map[string]bool
		args     []helperArg
	}
	pkgs := map[string]*pkg{}
	pure := map[string]bool{}
	shadowed := map[string]bool{}
	for _, f := range files {
		if name := entries[f].ShadowsLen; name != "" {
			shadowed[path.Join(path.Dir(f), name)] = true
		}
		for _, name := range entries[f].Predicates {
			pure[path.Join(path.Dir(f), name)] = true
		}
		v := entries[f].Vac
		if v == nil {
			continue
		}
		p := pkgs[path.Dir(f)]
		if p == nil {
			p = &pkg{positive: map[string]bool{}, helpers: map[string]bool{}}
			pkgs[path.Dir(f)] = p
		}
		for _, s := range v.Positive {
			p.positive[s] = true
		}
		for _, h := range v.PosHelpers {
			p.helpers[h] = true
		}
		p.args = append(p.args, v.HelperArgs...)
	}
	for _, p := range pkgs {
		for _, a := range p.args {
			if p.helpers[a.Helper] {
				for _, s := range a.Subjects {
					p.positive[s] = true
				}
			}
		}
	}
	var out []Item
	for _, f := range files {
		v := entries[f].Vac
		if v == nil {
			continue
		}
		out = append(out, v.Items...)
		p := pkgs[path.Dir(f)]
		for _, t := range v.Tests {
			if t.BuiltinLen != "" && shadowed[path.Join(path.Dir(f), t.BuiltinLen)] {
				continue
			}
			if t.Predicate != "" && !pure[path.Join(path.Dir(f), t.Predicate)] {
				continue
			}
			prefix := string(KindVacuous) + "\x00"
			reason := "asserts nothing"
			if t.Command {
				prefix, reason = commandCheckPrefix, commandReason
			} else if t.Reason != "" {
				reason = t.Reason
				prefix = independentCheckPrefix
			}
			if len(t.Subjects) > 0 {
				hit := false
				for _, s := range t.Subjects {
					hit = hit || p.positive[s]
				}
				if hit {
					continue
				}
				subjects := append([]string(nil), t.Subjects...)
				sort.Strings(subjects)
				reason = fmt.Sprintf("asserts only empty, zero or no error on %s, and no test or helper of this package shows it returning something",
					strings.Join(dedupe(subjects), ", "))
			}
			if t.Allowed {
				continue
			}
			out = append(out, Item{Kind: KindVacuous, Key: prefix + f + "\x00" + t.Name,
				File: f, Line: t.Line, Lines: t.End - t.Line + 1, Text: t.Name + ": " + reason, Ends: []int{t.End}})
		}
	}
	return out
}

func dedupe(s []string) []string {
	var out []string
	for i, x := range s {
		if i == 0 || x != s[i-1] {
			out = append(out, x)
		}
	}
	return out
}
