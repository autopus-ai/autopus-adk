package verifyci

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// The overlay maps absolute original paths to private copies. Never modify
// source files, even briefly, and reject ambiguous build-tag variants.
func setupOverlay(root, rel, scratch string, helpers map[string]string, tests map[string]bool) (string, error) {
	dir := root
	var err error
	if rel != "." {
		dir, err = adapter.SafeWorkspacePath(root, rel)
		if err != nil {
			return "", err
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	replace := map[string]string{}
	seen := map[string]bool{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		src, err := harnessfb.ReadFile(root, filepath.Join(rel, e.Name()))
		if err != nil {
			return "", err
		}
		patched, err := instrumentSetup(src, helpers, tests, seen)
		if err != nil {
			return "", fmt.Errorf("%s: %w", e.Name(), err)
		}
		if patched == nil {
			continue
		}
		name := fmt.Sprintf("overlay_%d_test.go", len(replace))
		if err = harnessfb.WritePrivateFile(scratch, name, patched); err != nil {
			return "", err
		}
		replace[filepath.Join(dir, e.Name())] = filepath.Join(scratch, name)
	}
	if len(seen) != len(helpers)+len(tests) {
		return "", fmt.Errorf("missing setup or test declaration")
	}
	body, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	return filepath.Join(scratch, "overlay.json"), harnessfb.WritePrivateFile(scratch, "overlay.json", body)
}

// Splice at parser offsets to preserve build constraints, directives and
// original line numbers. The defer is registered before the helper body.
func instrumentSetup(src []byte, helpers map[string]string, tests, seen map[string]bool) ([]byte, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	imports := map[string]string{}
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		name := p
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[p] = name
	}
	clock := imports["time"]
	var insert string
	if clock == "" {
		clock = "_autopusClock"
		for bytes.Contains(src, []byte(clock)) {
			clock += "_"
		}
		insert = fmt.Sprintf("; import %s \"time\"", clock)
	}
	var out bytes.Buffer
	prev := fs.PositionFor(f.Name.End(), false).Offset
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		name := fn.Name.Name
		if helpers[name] == "" && !tests[name] {
			continue
		}
		if seen[name] {
			return nil, fmt.Errorf("ambiguous declaration %s", name)
		}
		seen[name] = true
		if helpers[name] == "" {
			continue
		}
		if fn.Body == nil || len(fn.Type.Params.List) == 0 {
			return nil, fmt.Errorf("unsupported helper %s", name)
		}
		arg := fn.Type.Params.List[0]
		star, ok := arg.Type.(*ast.StarExpr)
		if !ok || len(arg.Names) != 1 {
			return nil, fmt.Errorf("unsupported helper argument in %s", name)
		}
		sel, ok := star.X.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "T" {
			return nil, fmt.Errorf("expected *testing.T in %s", name)
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != imports["testing"] || clock == "." || clock == "_" {
			return nil, fmt.Errorf("unsupported testing or time import in %s", name)
		}
		if out.Len() == 0 {
			out.Write(src[:prev])
			out.WriteString(insert)
		}
		end := fs.PositionFor(fn.Body.Lbrace, false).Offset + 1
		out.Write(src[prev:end])
		prev = end
		start := "_autopusStart"
		for start == clock || start == arg.Names[0].Name {
			start += "_"
		}
		fmt.Fprintf(&out, `defer func(%s %s.Time) { %s.Attr("autopus.setup", %q+%s.Since(%s).String()) }(%s.Now());`, start, clock, arg.Names[0].Name, helpers[name]+" ", clock, start, clock)
	}
	if out.Len() == 0 {
		return nil, nil
	}
	out.Write(src[prev:])
	return out.Bytes(), nil
}
