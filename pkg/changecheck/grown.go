package changecheck

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// grownStructs maps "dir.Type" to the fields the change added to a struct
// that existed before it.
func grownStructs(ctx context.Context, root, base string, added verifygate.Added) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, f := range added.Files() {
		if added.Whole[f] || !goProduct(root, f) {
			continue
		}
		now, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, "git", "show", base+":"+f)
		cmd.Dir = root
		then, err := cmd.Output()
		if err != nil {
			continue // a new file: nothing older can copy its types
		}
		old := structFields(then)
		for name, fields := range structFields(now) {
			before, existed := old[name]
			for field := range fields {
				if existed && !before[field] {
					key := path.Dir(f) + "." + name
					if out[key] == nil {
						out[key] = map[string]bool{}
					}
					out[key][field] = true
				}
			}
		}
	}
	return out
}

func structFields(src []byte) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	file, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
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
			fields := map[string]bool{}
			for _, f := range st.Fields.List {
				for _, n := range f.Names {
					fields[n.Name] = true
				}
			}
			out[ts.Name.Name] = fields
		}
	}
	return out
}

// literalFiles are the tracked and untracked Go files that write a literal
// of a grown type.
func literalFiles(ctx context.Context, root string, grown map[string]map[string]bool) []string {
	if len(grown) == 0 {
		return nil
	}
	args := []string{"grep", "-lzE", "--untracked", "--no-color"}
	names := map[string]bool{}
	for key := range grown {
		names[key[strings.LastIndexByte(key, '.')+1:]] = true
	}
	for _, n := range sortedKeys(names) {
		args = append(args, "-e", `(^|[^A-Za-z0-9_])`+regexp.QuoteMeta(n)+`(\[[^]]*\])?\{`)
	}
	cmd := exec.CommandContext(ctx, "git", append(args, "--", "*.go")...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil // no match
	}
	return strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
}
