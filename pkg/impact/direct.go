package impact

import (
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// direct lists what is one step from the change: the changed sources, the
// other files of a changed Go package, the files that import a changed one,
// and the browser specs that use a changed page or path. It is read apart from Affected, which widens to
// every source as soon as one dependency cannot be followed.
func (p *Project) direct() {
	names := map[string]bool{}
	for _, f := range p.files {
		names[f] = true
	}
	var goDirs, scripts = map[string]bool{}, map[string]bool{}
	for _, f := range p.Changed {
		if !verifygate.IsSource(f) || !names[f] {
			continue
		}
		p.Direct = append(p.Direct, f)
		if path.Ext(f) == ".go" {
			goDirs[path.Dir(f)] = true
		} else if script(f) {
			scripts[f] = true
		}
	}
	modules := map[string]string{} // directory -> module path
	for _, f := range p.files {
		if path.Base(f) == "go.mod" && len(goDirs) > 0 {
			text, _ := readRegular(filepath.Join(p.Root, filepath.FromSlash(f)))
			for _, l := range strings.Split(text, "\n") {
				if w := strings.Fields(l); len(w) >= 2 && w[0] == "module" {
					modules[path.Dir(f)] = strings.Trim(w[1], "\"`")
					break
				}
			}
		}
	}
	packages := map[string]bool{}
	for dir := range goDirs {
		for at := dir; ; at = path.Dir(at) {
			if m := modules[at]; m != "" {
				rel := strings.TrimPrefix(dir, at)
				if at == "." {
					rel = dir
				}
				packages[path.Join(m, rel)] = true
				break
			}
			if at == "." {
				break
			}
		}
	}
	var g *graph
	if len(scripts) > 0 {
		g = newGraph(p)
	}
	for _, f := range p.files {
		switch {
		case path.Ext(f) == ".go" && len(goDirs) > 0:
			if goDirs[path.Dir(f)] || importsAny(filepath.Join(p.Root, filepath.FromSlash(f)), packages) {
				p.Direct = append(p.Direct, f)
			}
		case g != nil && script(f):
			for _, to := range g.imports[f] {
				if scripts[to] {
					p.Direct = append(p.Direct, f)
				}
			}
		}
	}
	for _, s := range p.Specs {
		if s.hops <= 1 { // it, its fixture, or the very page or API path it uses
			p.Direct = append(p.Direct, s.File)
		}
	}
	p.Direct = unique(p.Direct)
}

func importsAny(file string, packages map[string]bool) bool {
	if len(packages) == 0 {
		return false
	}
	tree, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		return false
	}
	for _, imp := range tree.Imports {
		if name, err := strconv.Unquote(imp.Path.Value); err == nil && packages[name] {
			return true
		}
	}
	return false
}
