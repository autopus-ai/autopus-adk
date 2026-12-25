package changecheck

import (
	"context"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

var (
	uiSource = regexp.MustCompile(`\.(?:[cm]?[jt]sx?|vue|svelte|astro)$`)
	// The allow comment ends the import's line or is the line above.
	jsAllow      = regexp.MustCompile(`(?:^|//|/\*)[\s/*]*autopus:allow\s+shared-component\s+[^\s*/]`)
	jsAllowAbove = regexp.MustCompile(`^\s*(?://|/\*|\*)[\s/*]*autopus:allow\s+shared-component\s+[^\s*/]`)
)

// Bypasses are the imports a change adds that go around a shared component:
// a library component one of shared wraps, in a file outside that component.
// A file that imported it before the change, under this name or the one it
// was renamed from, is not new.
func Bypasses(ctx context.Context, root, base string, shared []config.SharedComponent) []debt.Item {
	if len(shared) == 0 {
		return nil
	}
	added := verifygate.AddedLinesSince(ctx, root, base)
	var out []debt.Item
	moved := &moves{root: root, base: base}
	for _, f := range added.Files() {
		if !uiSource.MatchString(f) || verifygate.IsTest(f) || debt.IsThirdParty(f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		src := string(data)
		var before *string
		for _, c := range shared {
			own := path.Clean(c.Path)
			if f == own || strings.HasPrefix(f, own+"/") {
				continue
			}
			for _, r := range c.Replaces {
				at := bypass(f, src, r)
				at = slices.DeleteFunc(at, func(i jsImport) bool { return !added.Touches(f, i.from, i.to) || allowed(src, i) })
				if len(at) == 0 {
					continue
				}
				if before == nil {
					was := show(ctx, root, base, f)
					if was == "" {
						was = moved.from(ctx, src)
					}
					before = &was
				}
				if len(bypass(f, *before, r)) > 0 {
					continue
				}
				out = append(out, item(debt.KindSharedComponent, f, at[0].from, r+" is used directly; use "+c.Path, r))
			}
		}
	}
	return out
}

// exportPath is the export a module path names: Dialog for Dialog,
// Dialog.js and Dialog/index.js.
func exportPath(sub string) string {
	sub = strings.TrimSuffix(sub, path.Ext(sub))
	return path.Base(strings.TrimSuffix(sub, "/index"))
}

// bypass are the imports of src that take what replaces names.
func bypass(file, src, replaces string) []jsImport {
	if src == "" {
		return nil
	}
	module, name, named := config.SplitExport(replaces)
	code, imports := jsImports(file, src)
	var out []jsImport
	for _, i := range imports {
		sub, under := strings.CutPrefix(i.module, module+"/")
		if i.module != module && !under {
			continue
		}
		if !named || slices.Contains(i.names, name) || i.all || under && exportPath(sub) == name || i.whole && usesExport(code, i.alias, name) {
			out = append(out, i)
		}
	}
	return out
}

// usesExport reports code that takes an export from a module value: M.Name,
// or { Name } unpacked from it. Without an alias (import(), require()) any
// member of that name counts.
func usesExport(code, alias, name string) bool {
	n, from := regexp.QuoteMeta(name), `(?:await\s+)?(?:import|require)\b`
	owner := ""
	if alias != "" {
		from = regexp.QuoteMeta(alias) + `(?:[^\w$]|$)`
		owner = `(?:^|[^\w$.])` + regexp.QuoteMeta(alias) + `\s*`
	}
	if alias == "" && regexp.MustCompile(`\{[^}]*\b`+n+`\b[^}]*\}\s*\)\s*=>`).MatchString(code) {
		return true // import("m").then(({ Name }) => ...)
	}
	return regexp.MustCompile(owner + `\.\s*` + n + `(?:[^\w$]|$)|\{[^}]*\b` + n + `\b[^}]*\}\s*=\s*` + from).MatchString(code)
}

// allowed reports a comment on the import or the line above that says why it
// may stay.
func allowed(src string, i jsImport) bool {
	lines := strings.Split(src, "\n")
	if i.from > 1 && jsAllowAbove.MatchString(lines[i.from-2]) {
		return true
	}
	return slices.ContainsFunc(lines[i.from-1:i.to], jsAllow.MatchString)
}

func show(ctx context.Context, root, base, file string) string {
	cmd := exec.CommandContext(ctx, "git", "show", base+":./"+file)
	cmd.Dir = root
	out, _ := cmd.Output()
	return string(out)
}
