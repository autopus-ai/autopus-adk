package impact

import (
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	dynamicImport = regexp.MustCompile(`\b(?:require|import)\s*\(\s*[^\s"']`)
	scriptImport  = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*(?:\(\s*)?|\brequire\(\s*)["']([^"']+)["']`)
	apiPattern    = regexp.MustCompile("(?im)(?:^\\s*|(?:get|post|put|delete|patch|handlefunc|handle)\\s*\\(\\s*|[\"'])(?:[\"']?(?:GET |POST |PUT |DELETE |PATCH )?)(/[-a-z0-9_/{.}:]+)[\"' :]")
	dbPattern     = regexp.MustCompile("(?i)\\b(?:create|alter|drop|truncate)\\s+(?:table|index|view|type|function)\\s+(?:if (?:not )?exists )?[`\"]?([a-z_][a-z0-9_.]*)")
)

func (p *Project) contract(file string) {
	lower := "/" + strings.ToLower(file)
	api := strings.Contains(lower, "/api/") || strings.Contains(lower, "swagger") || strings.Contains(lower, "openapi") || strings.HasSuffix(lower, ".proto") || strings.Contains(lower, "graphql")
	db := strings.HasSuffix(lower, ".sql") || strings.Contains(lower, "/migrations/") || strings.HasSuffix(lower, ".prisma")
	generated := strings.Contains(lower, "/generated/") || strings.Contains(lower, ".generated.") || strings.Contains(lower, ".gen.") || strings.HasSuffix(lower, ".pb.go")
	info, err := os.Lstat(filepath.Join(p.Root, file))
	var data []byte
	if err == nil && info.Mode().IsRegular() && info.Size() <= 4<<20 {
		data, _ = os.ReadFile(filepath.Join(p.Root, file))
	}
	if generated || strings.Contains(string(data[:min(512, len(data))]), "Code generated ") {
		p.Generated = append(p.Generated, file)
	}
	if db {
		p.Database = append(p.Database, file)
		for _, m := range dbPattern.FindAllSubmatch(data, -1) {
			p.Database = append(p.Database, string(m[1]))
		}
	}
	if api {
		p.API = append(p.API, file)
	}
	if api || path.Ext(file) == ".go" || script(file) {
		for _, m := range apiPattern.FindAllSubmatch(data, -1) {
			if api || strings.Contains(string(m[0]), "(") || strings.HasPrefix(string(m[1]), "/api/") {
				p.API = append(p.API, string(m[1]))
			}
		}
	}
}

var scriptExtensions = []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".vue", ".svelte"}

func script(file string) bool { return slices.Contains(scriptExtensions, path.Ext(file)) }

func (p *Project) followImports(module string) {
	reverse := map[string][]string{}
	goFiles := map[string][]string{}
	known := map[string]bool{}
	goChanged, tsChanged := false, false
	for _, file := range p.Changed {
		goChanged = goChanged || path.Ext(file) == ".go"
		tsChanged = tsChanged || script(file)
	}
	for _, file := range p.files {
		known[file] = true
	}
	for _, file := range p.files {
		if file != "go.mod" && path.Base(file) == "go.mod" && goChanged {
			p.widen("multiple Go modules")
			return
		}
		if path.Ext(file) == ".go" && goChanged {
			goFiles[path.Dir(file)] = append(goFiles[path.Dir(file)], file)
			if module == "" || !p.addGoImports(file, module, reverse) {
				p.widen("unresolved Go imports: " + file)
				return
			}
		}
		if script(file) && tsChanged && !p.addScriptImports(file, known, reverse) {
			p.widen("unresolved script imports: " + file)
			return
		}
	}
	seen := map[string]bool{}
	queue := slices.Clone(p.Affected)
	for len(queue) > 0 {
		file := queue[0]
		queue = queue[1:]
		if seen[file] {
			continue
		}
		seen[file] = true
		if path.Ext(file) == ".go" {
			dir := path.Dir(file)
			queue = append(queue, goFiles[dir]...)
			delete(goFiles, dir)
			queue = append(queue, reverse["go:"+dir]...)
			delete(reverse, "go:"+dir)
		} else {
			queue = append(queue, reverse[file]...)
		}
	}
	for file := range seen {
		p.Affected = append(p.Affected, file)
	}
}

func (p *Project) addGoImports(file, module string, reverse map[string][]string) bool {
	abs := filepath.Join(p.Root, file)
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	ast, err := parser.ParseFile(token.NewFileSet(), abs, nil, parser.ImportsOnly)
	if err != nil {
		return false
	}
	for _, imp := range ast.Imports {
		name, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return false
		}
		if name == module || strings.HasPrefix(name, module+"/") {
			dir := path.Clean(strings.TrimPrefix(strings.TrimPrefix(name, module), "/"))
			reverse["go:"+dir] = append(reverse["go:"+dir], file)
		}
	}
	return true
}

func (p *Project) addScriptImports(file string, known map[string]bool, reverse map[string][]string) bool {
	abs := filepath.Join(p.Root, file)
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return false
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return false
	}
	if dynamicImport.Match(data) {
		return false
	}
	for _, match := range scriptImport.FindAllSubmatch(data, -1) {
		name := string(match[1])
		if strings.HasPrefix(name, "@/") || strings.HasPrefix(name, "~/") {
			return false
		}
		if !strings.HasPrefix(name, ".") {
			continue
		}
		target := path.Join(path.Dir(file), name)
		found := false
		for _, candidate := range scriptCandidates(target) {
			if known[candidate] {
				reverse[candidate] = append(reverse[candidate], file)
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func scriptCandidates(target string) []string {
	candidates := []string{target}
	if script(target) {
		target = strings.TrimSuffix(target, path.Ext(target))
	}
	for _, ext := range scriptExtensions {
		candidates = append(candidates, target+ext, target+"/index"+ext)
	}
	return candidates
}
