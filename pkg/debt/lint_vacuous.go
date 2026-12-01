package debt

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// KindVacuous is a test that cannot fail for the reason it exists: it
// asserts nothing, or asserts only that a result is empty, zero, nil or
// error-free while no test in its file shows the same function returning
// something. A check of "none" passes just as well when the code is broken.
const KindVacuous Kind = "vacuous-test"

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

// vacuousGo are the vacuous tests of a Go test file.
func vacuousGo(file string, src []byte) []Item {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	type test struct {
		name    string
		line    int
		asserts []goAssertion
		other   bool // a call handing t to a helper, or t.Error/Fatal: something may fail
	}
	var tests []test
	positive := map[string]bool{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Name.Name == "TestMain" {
			continue
		}
		tv := testingParam(fn)
		if tv == "" {
			continue
		}
		tt := test{name: fn.Name.Name, line: fset.Position(fn.Pos()).Line, other: compileOrRace(fn.Body, tv)}
		calls := assignedCalls(fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			recv := ""
			if ok {
				if id, isID := sel.X.(*ast.Ident); isID {
					recv = id.Name
				}
			}
			switch {
			case ok && recv == tv && strings.HasPrefix(sel.Sel.Name, "Skip"):
				tt.other = true // a skipped test is not a check
			case ok && recv == tv && (strings.HasPrefix(sel.Sel.Name, "Error") || strings.HasPrefix(sel.Sel.Name, "Fatal") || strings.HasPrefix(sel.Sel.Name, "Fail")):
				tt.other = true
			case ok && recv != tv && (negativeAsserts[sel.Sel.Name] || assertMethods[sel.Sel.Name]):
				a := classify(sel.Sel.Name, call.Args, calls)
				tt.asserts = append(tt.asserts, a)
				if !a.negative && a.subject != "" {
					positive[a.subject] = true
				}
			case passesT(call.Args, tv):
				tt.other = true
			}
			return true
		})
		tests = append(tests, tt)
	}
	var out []Item
	for _, t := range tests {
		reason := ""
		switch {
		case t.other:
		case len(t.asserts) == 0:
			reason = "asserts nothing"
		default:
			var subjects []string
			all := true
			for _, a := range t.asserts {
				if !a.negative || a.subject == "" || positive[a.subject] {
					all = false
					break
				}
				subjects = append(subjects, a.subject)
			}
			if all {
				sort.Strings(subjects)
				reason = fmt.Sprintf("asserts only empty, zero or no error on %s, and no test in this file shows it returning something",
					strings.Join(dedupe(subjects), ", "))
			}
		}
		if reason != "" {
			out = append(out, Item{Kind: KindVacuous, Key: string(KindVacuous) + "\x00" + file + "\x00" + t.name,
				File: file, Line: t.line, Lines: 1, Text: t.name + ": " + reason})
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
