package impact

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// apiRoute is a Next.js route handler: its path is its URL.
var apiRoute = regexp.MustCompile(`(?:^|/)(?:app/((?:.*/)?)route|pages/(api/.*))\.[jt]sx?$`)

// changedAPI lists the URL paths whose handling the change edits: the ones
// on an added or removed line, the ones written in an edited Go function,
// and the ones registered for an edited Go function in its package or in one
// that imports it.
func (p *Project) changedAPI(ctx context.Context, base string) []string {
	var out []string
	take := func(text string) {
		for _, m := range routeCall.FindAllStringSubmatch(text, -1) {
			out = append(out, m[1])
		}
	}
	handlers := map[string][]string{} // package directory -> edited functions
	for _, f := range p.Changed {
		if testData(f) || !script(f) && path.Ext(f) != ".go" {
			continue
		}
		now, _ := readRegular(filepath.Join(p.Root, filepath.FromSlash(f)))
		then, _ := gitOutput(ctx, p.Root, "show", orHead(base)+":"+f)
		take(changedLines(then, now))
		if path.Ext(f) != ".go" {
			continue
		}
		before := goFuncs(then)
		for name, body := range goFuncs(now) {
			if before[name] == body {
				continue
			}
			_, plain, _ := strings.Cut(name, ".")
			handlers[path.Dir(f)] = append(handlers[path.Dir(f)], plain)
			if strings.Count(body, "\n") < 30 { // a longer one is a route table: its edited lines say which
				take(body)
			}
		}
	}
	for _, f := range p.files {
		if len(handlers) == 0 || path.Ext(f) != ".go" || testData(f) {
			continue
		}
		names := slices.Clone(handlers[path.Dir(f)])
		text, _ := readRegular(filepath.Join(p.Root, filepath.FromSlash(f)))
		for dir, list := range handlers {
			if dir != path.Dir(f) && dir != "." && strings.Contains(text, "/"+dir+`"`) {
				names = append(names, list...)
			}
		}
		if len(names) == 0 {
			continue
		}
		for _, l := range strings.Split(text, "\n") {
			if m := routeCall.FindStringIndex(l); m != nil && namesAny(l[m[1]:], names) {
				take(l)
			}
		}
	}
	return unique(out)
}

// changedLines are the lines only one of two versions has.
func changedLines(then, now string) string {
	count := map[string]int{}
	for _, l := range strings.Split(then, "\n") {
		count[l]--
	}
	for _, l := range strings.Split(now, "\n") {
		count[l]++
	}
	var b strings.Builder
	for l, n := range count {
		if n != 0 {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

// goFuncs maps "Receiver.Name" to the source of each function.
func goFuncs(src string) map[string]string {
	out := map[string]string{}
	set := token.NewFileSet()
	tree, err := parser.ParseFile(set, "", src, parser.SkipObjectResolution)
	if err != nil {
		return out
	}
	text := func(n ast.Node) string {
		return src[set.PositionFor(n.Pos(), false).Offset:set.PositionFor(n.End(), false).Offset]
	}
	for _, d := range tree.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			owner := ""
			if fn.Recv != nil && len(fn.Recv.List) == 1 {
				owner = text(fn.Recv.List[0].Type)
			}
			out[owner+"."+fn.Name.Name] = text(fn)
		}
	}
	return out
}

var word = regexp.MustCompile(`[A-Za-z_]\w*`)

func namesAny(text string, names []string) bool {
	return slices.ContainsFunc(word.FindAllString(text, -1), func(w string) bool { return slices.Contains(names, w) })
}
