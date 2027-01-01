package debt

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
)

const commandCheckPrefix = string(KindVacuous) + "\x00command\x00"
const commandReason = "treats external command failure as an empty result; check the exit status and fail on unexpected errors"

var (
	tsLocalCommand   = regexp.MustCompile(`\b(?:function|const|var|let)\s+(exec(?:File)?Sync)\b`)
	tsTryCommand     = regexp.MustCompile(`\btry\s*\{\s*([\w$]+)\s*=\s*(?:(child_process|childProcess|cp)\s*\.\s*)?(exec(?:File)?Sync)\s*\(`)
	tsCatch          = regexp.MustCompile(`^\s*(?:\.\s*toString\s*\([^()]*\))?\s*;?\s*\}\s*catch\s*(?:\(\s*([\w$]+)(?:\s*:\s*\w+)?\s*\))?\s*\{`)
	tsEmptyFallback  = regexp.MustCompile(`^\s*([\w$]+)\s*=\s*(?:""|''|\[\s*\])\s*;?\s*$`)
	tsStdoutFallback = regexp.MustCompile(`^\s*([\w$]+)\s*=\s*\(?\s*([\w$]+)(?:\s+as\s+[^()]+)?\s*\)?\s*\??\.\s*stdout\s*(?:\??\.\s*toString\s*\([^()]*\)\s*)?(?:(?:\?\?|\|\|)\s*(?:""|''|\[\s*\]))?\s*;?\s*$`)
	tsEmptyInit      = regexp.MustCompile(`\b(?:let|var)\s+([\w$]+)\s*(?::\s*string\s*)?=\s*(?:""|'')\s*;?\s*$`)
	tsFollow         = regexp.MustCompile(`^\s*;?\s*(?:(?:const|let|var)\s+([\w$]+)\s*=\s*|expect\s*\(\s*)([\w$]+)`)
	tsTransform      = regexp.MustCompile(`^\s*\.\s*(?:split|filter|trim|toString|map)\s*\(`)
	tsEmptyResult    = regexp.MustCompile(`^\s*\)\s*\.(?:toHaveLength\(\s*0\s*\)|to(?:Strict)?Equal\(\s*(?:\[\s*\]|""|'')\s*\)|toBe\(\s*(?:""|'')\s*\))`)
	tsZeroLength     = regexp.MustCompile(`^\s*\.length\s*\)\s*\.to(?:Be|Equal)\(\s*0\s*\)`)
)

// Follow only consecutive declarations and projections. A reassignment,
// different variable, or intervening control flow ends the proof.
func commandEmptyExpectation(s, name string) bool {
	for {
		next := tsFollow.FindStringSubmatch(s)
		if next == nil || next[2] != name {
			return false
		}
		s = s[len(next[0]):]
		for {
			call := tsTransform.FindString(s)
			if call == "" {
				break
			}
			end := (circText{s: s}).match(len(call) - 1)
			if end < 0 {
				return false
			}
			s = s[end:]
		}
		if next[1] == "" {
			return tsEmptyResult.MatchString(s) || tsZeroLength.MatchString(s)
		}
		name = next[1]
	}
}

// A catch is evidence only when it unconditionally substitutes an empty
// value for that command's result. Never infer failure from an unrelated
// catch, or from a handler which may validate an exit status and rethrow.
func tsCommandOutcome(code []string) (failed, guarded bool) {
	body := strings.Join(code, "\n")
	if !strings.Contains(body, "catch") {
		return false, false
	}
	t := circText{s: blankStrings(body, "\"'`")}
	local := map[string]bool{}
	for _, decl := range tsLocalCommand.FindAllStringSubmatch(t.s, -1) {
		local[decl[1]] = true
	}
	for _, m := range tsTryCommand.FindAllStringSubmatchIndex(t.s, -1) {
		if m[4] < 0 && local[t.s[m[6]:m[7]]] {
			continue
		}
		end := t.match(m[1] - 1)
		if end < 0 {
			continue
		}
		handler := tsCatch.FindStringSubmatch(t.s[end:])
		if handler == nil {
			continue
		}
		start := end + len(handler[0])
		stop := t.match(start - 1)
		if stop < 0 {
			continue
		}
		name := t.s[m[2]:m[3]]
		catch := t.s[start : stop-1]
		if !commandEmptyExpectation(t.s[stop:], name) {
			continue
		}
		if strings.TrimSpace(catch) == "" {
			init := tsEmptyInit.FindStringSubmatch(t.s[:m[0]])
			if init == nil || init[1] != name {
				continue
			}
		} else {
			empty := tsEmptyFallback.FindStringSubmatch(catch)
			stdout := tsStdoutFallback.FindStringSubmatch(catch)
			if (empty == nil || empty[1] != name) && (stdout == nil || stdout[1] != name || stdout[2] != handler[1]) {
				// A rethrow is a failure check, even if the ordinary matcher
				// sees only an empty result from split or filter.
				guarded = guarded || strings.Contains(catch, "throw ")
				continue
			}
		}
		return true, false
	}
	return false, guarded
}

// Limit the Go check to a direct os/exec invocation discarding the error,
// immediately followed by the only assertion on its output.
func goCommandFailure(f *ast.File, fn *ast.FuncDecl, tv string) bool {
	list := fn.Body.List
	if len(list) != 2 {
		return false
	}
	as, ok := list[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 2 || len(as.Rhs) != 1 {
		return false
	}
	out, ok := as.Lhs[0].(*ast.Ident)
	ignored, blank := as.Lhs[1].(*ast.Ident)
	if !ok || out.Name == "_" || !blank || ignored.Name != "_" {
		return false
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != "Output" && method.Sel.Name != "CombinedOutput" {
		return false
	}
	cmd, ok := method.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	makeCmd, ok := cmd.Fun.(*ast.SelectorExpr)
	if !ok || makeCmd.Sel.Name != "Command" && makeCmd.Sel.Name != "CommandContext" {
		return false
	}
	pkg, ok := makeCmd.X.(*ast.Ident)
	if !ok || pkg.Name == tv {
		return false
	}
	for _, im := range f.Imports {
		if strings.Trim(im.Path.Value, "\"") != "os/exec" || !(im.Name == nil && pkg.Name == "exec" || im.Name != nil && im.Name.Name == pkg.Name) {
			continue
		}
		calls := map[string]string{out.Name: "os/exec"}
		switch check := list[1].(type) {
		case *ast.IfStmt:
			cmp, ok := check.Cond.(*ast.BinaryExpr)
			if ok && check.Init == nil && check.Else == nil && failsIn(check.Body, tv) != nil {
				return (cmp.Op == token.NEQ || cmp.Op == token.GTR) && zeroLit(cmp.Y) && subjectOf(cmp.X, calls) == "os/exec"
			}
		case *ast.ExprStmt:
			c, ok := check.X.(*ast.CallExpr)
			if !ok || len(c.Args) < 2 || !passesT(c.Args[:1], tv) {
				return false
			}
			assert, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			recv, ok := assert.X.(*ast.Ident)
			if !ok || recv.Name != "assert" && recv.Name != "require" {
				return false
			}
			switch assert.Sel.Name {
			case "Empty", "Equal", "Len", "Zero":
				a := classify(assert.Sel.Name, c.Args, calls)
				return a.negative && a.subject == "os/exec"
			}
		}
	}
	return false
}
