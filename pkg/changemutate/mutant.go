// Package changemutate breaks the Go lines a change added, one small edit at a
// time, and runs the tests the change edited against each break. A break the
// tests do not notice (a surviving mutant) is a line those tests do not
// prove. Mutants are laid over the work tree with `go test -overlay`; the
// work tree itself is never written.
package changemutate

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

// Planted is one deliberate break of a changed line: the planted fault of
// pkg/qa/mutate (File, Line, Operator) with Original and Mutated holding the
// expression it changed rather than the whole line, and the byte edits that
// make it.
type Planted struct {
	mutate.Mutant
	edits []edit
}

// edit replaces src[from:to] with text.
type edit struct {
	from, to int
	text     string
}

// Describe is the mutant as one report line.
func Describe(m mutate.Mutant) string {
	return m.Operator + ": `" + m.Original + "` -> `" + m.Mutated + "`"
}

// Apply returns src with the mutant's edits made.
func (m Planted) Apply(src []byte) []byte {
	edits := slices.Clone(m.edits)
	slices.SortFunc(edits, func(a, b edit) int { return b.from - a.from })
	out := slices.Clone(src)
	for _, e := range edits {
		out = append(out[:e.from:e.from], append([]byte(e.text), out[e.to:]...)...)
	}
	return out
}

// The kinds of break.
const (
	OpFlipComparison = "flip comparison"
	OpSwapLogic      = "swap && and ||"
	OpNegateIf       = "negate condition"
	OpSkipErrReturn  = "skip error return"
	OpZeroReturn     = "return zero value"
	OpFlipConstant   = "flip constant"
)

var flipped = map[token.Token]token.Token{
	token.EQL: token.NEQ, token.NEQ: token.EQL, token.LSS: token.GEQ,
	token.GEQ: token.LSS, token.GTR: token.LEQ, token.LEQ: token.GTR,
	token.LAND: token.LOR, token.LOR: token.LAND,
}

// equivalentMark on a line, or alone on the line above, says the mutants of
// that line are equivalent (no test can tell them apart); a reason must
// follow it.
var equivalentMark = regexp.MustCompile(`autopus:equivalent-mutant\s+\S`)

var generatedHeader = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// Generate returns the mutants of the lines of one Go source file for which
// changed reports true. A file that does not parse, or a generated one,
// yields none.
func Generate(file string, src []byte, changed func(line int) bool) []Planted {
	if generatedHeader.Match(src) {
		return nil
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	g := &generator{file: file, src: src, fset: fset, tf: fset.File(f.Pos()),
		skip: suppressed(fset, f, src), changed: changed}
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		g.visit(n, enclosingResults(stack))
		return true
	})
	return g.out
}

type generator struct {
	file    string
	src     []byte
	fset    *token.FileSet
	tf      *token.File
	skip    map[int]bool
	changed func(int) bool
	out     []Planted
}

func (g *generator) off(p token.Pos) int { return g.tf.Offset(p) }

func (g *generator) line(p token.Pos) int { return g.fset.Position(p).Line }

// add records a mutant of node n made by edits, when its line changed.
func (g *generator) add(op string, at token.Pos, n ast.Node, edits ...edit) {
	line := g.line(at)
	if !g.changed(line) || g.skip[line] {
		return
	}
	from, to := g.off(n.Pos()), g.off(n.End())
	m := Planted{Mutant: mutate.Mutant{File: g.file, Line: line, Operator: op}, edits: edits}
	m.Original = shorten(string(g.src[from:to]))
	m.Mutated = shorten(string(m.Apply(g.src)[from : to+lenDelta(edits)]))
	g.out = append(g.out, m)
}

func lenDelta(edits []edit) int {
	d := 0
	for _, e := range edits {
		d += len(e.text) - (e.to - e.from)
	}
	return d
}

func (g *generator) visit(n ast.Node, results *ast.FieldList) {
	switch n := n.(type) {
	case *ast.BinaryExpr:
		if to, ok := flipped[n.Op]; ok {
			op := OpFlipComparison
			if n.Op == token.LAND || n.Op == token.LOR {
				op = OpSwapLogic
			}
			at := g.off(n.OpPos)
			g.add(op, n.OpPos, n, edit{at, at + len(n.Op.String()), to.String()})
		}
	case *ast.IfStmt:
		g.visitIf(n)
	case *ast.ReturnStmt:
		g.visitReturn(n, results)
	case *ast.BasicLit:
		if n.Kind == token.INT && (n.Value == "0" || n.Value == "1") {
			at := g.off(n.Pos())
			g.add(OpFlipConstant, n.Pos(), n, edit{at, at + 1, map[string]string{"0": "1", "1": "0"}[n.Value]})
		}
	}
}

// visitIf negates a condition that is not a comparison (flipping the
// comparison already negates it) and skips an `if x != nil { return ... }`
// by making its condition false while still using every name in it.
func (g *generator) visitIf(n *ast.IfStmt) {
	cond := ast.Unparen(n.Cond)
	from, to := g.off(n.Cond.Pos()), g.off(n.Cond.End())
	if bin, ok := cond.(*ast.BinaryExpr); ok && bin.Op == token.NEQ && isNil(bin.Y) && returnsOnly(n) {
		g.add(OpSkipErrReturn, n.If, n.Cond, edit{from, from, "false && ("}, edit{to, to, ")"})
		return
	}
	if bin, ok := cond.(*ast.BinaryExpr); ok && bin.Op != token.LAND && bin.Op != token.LOR && flipped[bin.Op] != token.ILLEGAL {
		return
	}
	g.add(OpNegateIf, n.If, n.Cond, edit{from, from, "!("}, edit{to, to, ")"})
}

func returnsOnly(n *ast.IfStmt) bool {
	if n.Else != nil || len(n.Body.List) != 1 {
		return false
	}
	_, ok := n.Body.List[0].(*ast.ReturnStmt)
	return ok
}

// visitReturn replaces each returned value that is not already a zero
// value with the zero value of its declared type.
func (g *generator) visitReturn(n *ast.ReturnStmt, results *ast.FieldList) {
	types := resultTypes(results)
	if len(types) != len(n.Results) {
		return // a bare return, or `return f()` spreading several values
	}
	for i, r := range n.Results {
		if isZeroLiteral(r) {
			continue
		}
		typ := string(g.src[g.off(types[i].Pos()):g.off(types[i].End())])
		from, to := g.off(r.Pos()), g.off(r.End())
		g.add(OpZeroReturn, r.Pos(), r, edit{from, to, zeroOf(typ)})
	}
}

// zeroOf spells the zero value of a type written as typ: a literal for
// the predeclared types, `*new(T)` for any other type.
func zeroOf(typ string) string {
	switch typ {
	case "error", "any", "interface{}":
		return "nil"
	case "bool":
		return "false"
	case "string":
		return `""`
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
		"uintptr", "byte", "rune", "float32", "float64":
		return "0"
	}
	return "*new(" + typ + ")"
}

func isNil(e ast.Expr) bool { id, ok := e.(*ast.Ident); return ok && id.Name == "nil" }

func isZeroLiteral(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return e.Name == "nil" || e.Name == "false"
	case *ast.BasicLit:
		return e.Value == "0" || e.Value == `""` || e.Value == "``"
	}
	return false
}

// enclosingResults is the result list of the innermost function in stack.
func enclosingResults(stack []ast.Node) *ast.FieldList {
	for i := len(stack) - 1; i >= 0; i-- {
		switch fn := stack[i].(type) {
		case *ast.FuncDecl:
			return fn.Type.Results
		case *ast.FuncLit:
			return fn.Type.Results
		}
	}
	return nil
}

// resultTypes expands `(a, b int, err error)` to one type per value.
func resultTypes(fl *ast.FieldList) []ast.Expr {
	var out []ast.Expr
	if fl == nil {
		return nil
	}
	for _, f := range fl.List {
		for range max(len(f.Names), 1) {
			out = append(out, f.Type)
		}
	}
	return out
}

// suppressed returns the lines an equivalent-mutant comment covers.
func suppressed(fset *token.FileSet, f *ast.File, src []byte) map[int]bool {
	lines := map[int]bool{}
	for _, cg := range f.Comments {
		if !slices.ContainsFunc(cg.List, func(c *ast.Comment) bool { return equivalentMark.MatchString(c.Text) }) {
			continue
		}
		start, end := fset.Position(cg.Pos()), fset.Position(cg.End())
		for l := start.Line; l <= end.Line; l++ {
			lines[l] = true // a trailing comment covers the code it follows
		}
		lineStart := bytes.LastIndexByte(src[:start.Offset], '\n') + 1
		lineEnd := bytes.IndexByte(src[end.Offset:], '\n')
		if lineEnd < 0 {
			lineEnd = len(src) - end.Offset
		}
		before := strings.TrimSpace(string(src[lineStart:start.Offset]))
		after := strings.TrimSpace(string(src[end.Offset : end.Offset+lineEnd]))
		if before == "" && after == "" {
			lines[end.Line+1] = true // a comment (any number of lines) alone covers the next line
		}
	}
	return lines
}

func shorten(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:77] + "..."
	}
	return s
}
