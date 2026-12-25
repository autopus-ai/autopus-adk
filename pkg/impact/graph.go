package impact

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// graph is the script import graph of a project, read leniently: an import
// it cannot place is left out instead of widening the answer.
type graph struct {
	p       *Project
	known   map[string]bool
	aliases map[string][][2]string // package directory -> (pattern, target), * as tsconfig writes it
	text    map[string]string
	imports map[string][]string
	reverse map[string][]string
}

func newGraph(p *Project) *graph {
	g := &graph{p: p, known: map[string]bool{}, aliases: map[string][][2]string{}, text: map[string]string{},
		imports: map[string][]string{}, reverse: map[string][]string{}}
	for _, f := range p.files {
		g.known[f] = true
	}
	for _, f := range p.files {
		if base := path.Base(f); base == "tsconfig.json" || base == "jsconfig.json" {
			dir := path.Dir(f)
			text := g.read(f)
			root := dir
			if m := baseURL.FindStringSubmatch(text); m != nil {
				root = path.Join(dir, m[1])
			}
			for _, m := range pathAlias.FindAllStringSubmatch(text, -1) {
				for _, to := range quoted.FindAllStringSubmatch(m[2], -1) {
					g.aliases[dir] = append(g.aliases[dir], [2]string{m[1], path.Join(root, to[1])})
				}
			}
			if root != dir || strings.Contains(text, `"baseUrl"`) {
				g.aliases[dir] = append(g.aliases[dir], [2]string{"*", root + "/*"})
			}
		}
	}
	for _, f := range p.files {
		if !script(f) {
			continue
		}
		for _, m := range scriptImport.FindAllStringSubmatch(g.read(f), -1) {
			for _, to := range g.resolve(f, m[1]) {
				g.imports[f] = append(g.imports[f], to)
				g.reverse[to] = append(g.reverse[to], f)
			}
		}
	}
	return g
}

func (g *graph) read(f string) string {
	if t, ok := g.text[f]; ok {
		return t
	}
	t, _ := readRegular(filepath.Join(g.p.Root, filepath.FromSlash(f)))
	g.text[f] = t
	return t
}

func (g *graph) resolve(from, name string) []string {
	var targets []string
	if strings.HasPrefix(name, ".") {
		targets = []string{path.Join(path.Dir(from), name)}
	} else {
		for dir := path.Dir(from); ; dir = path.Dir(dir) {
			for _, a := range g.aliases[dir] {
				prefix, wild := strings.CutSuffix(a[0], "*")
				if rest, ok := strings.CutPrefix(name, prefix); ok && (wild || rest == "") {
					targets = append(targets, strings.Replace(a[1], "*", rest, 1))
				}
			}
			if rest, ok := strings.CutPrefix(name, "@/"); ok && len(targets) == 0 && g.known[path.Join(dir, "package.json")] {
				targets = append(targets, path.Join(dir, "src", rest), path.Join(dir, rest))
			}
			if len(targets) > 0 || dir == "." {
				break
			}
		}
	}
	for _, t := range targets {
		for _, c := range scriptCandidates(t) {
			if g.known[c] {
				return []string{c}
			}
		}
	}
	return nil
}

// pkg is the directory of the package.json above a file.
func (g *graph) pkg(f string) string {
	for dir := path.Dir(f); ; dir = path.Dir(dir) {
		if g.known[path.Join(dir, "package.json")] || dir == "." {
			return dir
		}
	}
}

// reach walks edges from start and returns each file with its distance.
func reach(edges map[string][]string, start []string) map[string]int {
	seen := map[string]int{}
	queue := slices.Clone(start)
	for _, f := range start {
		seen[f] = 0
	}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		for _, to := range edges[f] {
			if _, ok := seen[to]; !ok {
				seen[to] = seen[f] + 1
				queue = append(queue, to)
			}
		}
	}
	return seen
}
