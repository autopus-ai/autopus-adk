package impact

import (
	"context"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/jstext"
)

// BrowserSpec is a Playwright spec the change reaches, and by what way.
type BrowserSpec struct {
	File   string `json:"file"`
	Config string `json:"config"`
	Why    string `json:"why"`
	hops   int
}

var (
	browserConfig = regexp.MustCompile(`(?:^|/)playwright[^/]*\.config\.[cm]?[jt]s$`)
	configTestDir = regexp.MustCompile(`\btestDir\s*:\s*["'` + "`" + `]([^"'` + "`" + `$]+)["'` + "`" + `]`)
	specFile      = regexp.MustCompile(`\.(?:spec|test)\.[cm]?[jt]sx?$`)
	configMatch   = regexp.MustCompile(`\btestMatch\s*:\s*(\[[^\]]*\]|[^,\n]+)`)
	matchPart     = regexp.MustCompile("[\"'`]([^\"'`]+)[\"'`]|/((?:\\\\.|[^/\\n])+)/")
	pathAlias     = regexp.MustCompile(`"([^"]+)"\s*:\s*\[([^\]]*)\]`)
	baseURL       = regexp.MustCompile(`"baseUrl"\s*:\s*"([^"]*)"`)
	quoted        = regexp.MustCompile(`"([^"]*)"`)
	// urlLiteral is a path in a string, alone or after a host or a ${base}.
	urlLiteral  = regexp.MustCompile("[\"'`](?:https?://[^/\"'`]+|\\$\\{[^}]*\\})?(/[^\"'`\\s]*)")
	templateArg = regexp.MustCompile(`\$\{[^}]*\}`)
	appPage     = regexp.MustCompile(`(?:^|/)app/((?:.*/)?)(page|layout|template|loading|error|not-found)\.[jt]sx?$`)
	pagesPage   = regexp.MustCompile(`(?:^|/)pages/(.*)\.[jt]sx?$`)
	routeCall   = regexp.MustCompile("(?i)(?:\\b(?:get|post|put|delete|patch|handle|handlefunc|route|fetch)\\s*\\(\\s*[\"'`](?:(?:GET|POST|PUT|DELETE|PATCH) )?|[\"'`](?:\\$\\{[^}]*\\})?)(/[-A-Za-z0-9_/{}.:$]+)")
)

// route is a URL pattern a changed file serves.
type route struct {
	re   *regexp.Regexp
	what string
	hops int
	app  string // the package a page belongs to, "" for an API path
}

// browser finds the Playwright specs that open a changed screen, call a
// changed API path or use a changed or stale mock.
func (p *Project) browser(ctx context.Context, base string) {
	p.StaleMocks = StaleMocks(ctx, p.Root, orHead(base), p.Changed)
	var configs []string
	for _, f := range p.files {
		if browserConfig.MatchString(f) {
			configs = append(configs, f)
		}
	}
	if len(configs) == 0 || len(p.Changed) == 0 {
		return
	}
	g := newGraph(p)
	specs := g.specs(configs)
	reached := reach(g.reverse, p.Changed)
	var stale []string
	for _, s := range p.StaleMocks {
		stale = append(stale, s.File)
	}
	mocks := reach(g.reverse, stale)
	// Page objects and fixtures stand between a spec and the file it uses.
	support := map[string][]string{}
	for f, by := range g.reverse {
		if testData(f) || slices.Contains(p.Changed, f) {
			support[f] = by
		}
	}
	helped := reach(support, p.Changed)
	routes := g.pageRoutes(reached)
	for _, url := range p.changedAPI(ctx, base) {
		if re := routePattern(url, false); re != nil {
			routes = append(routes, route{re: re, what: "calls " + url})
		}
	}
	apps := map[string]bool{} // the packages that have pages of their own
	for _, f := range p.files {
		if !testData(f) && (appPage.MatchString(f) || pagesPage.MatchString(f)) {
			apps[g.pkg(f)] = true
		}
	}
	slices.SortStableFunc(routes, func(a, b route) int { return a.hops - b.hops })
	perConfig := map[string]bool{}
	for _, spec := range sortedKeys(specs) {
		s := BrowserSpec{File: spec, Config: specs[spec]}
		if n, ok := helped[spec]; ok {
			s.Why, s.hops = "it or a file it imports changed", min(n, 1)
		} else if _, ok := mocks[spec]; ok {
			s.Why, s.hops = "it uses a mock without the new field", 1
		} else if r, ok := g.opens(spec, visible(routes, g.pkg(s.Config), apps)); ok {
			s.Why, s.hops = r.what, 1+r.hops
		} else {
			continue
		}
		perConfig[s.Config] = true
		p.Specs = append(p.Specs, s)
	}
	// A mock server the configuration starts serves every spec under it.
	for _, c := range configs {
		if perConfig[c] || !slices.ContainsFunc(append(slices.Clone(stale), p.Changed...), func(f string) bool {
			return testData(f) && strings.Contains(g.read(c), path.Base(f))
		}) {
			continue
		}
		for _, spec := range sortedKeys(specs) {
			if specs[spec] == c {
				p.Specs = append(p.Specs, BrowserSpec{File: spec, Config: c, Why: "the configuration starts a changed or stale mock", hops: 2})
			}
		}
	}
	slices.SortStableFunc(p.Specs, func(a, b BrowserSpec) int { return a.hops - b.hops })
}

// visible leaves out the pages of another app when the configuration's own
// package has pages: the same URL is another screen there.
func visible(routes []route, pkg string, apps map[string]bool) []route {
	if !apps[pkg] {
		return routes
	}
	return slices.DeleteFunc(slices.Clone(routes), func(r route) bool { return r.app != "" && r.app != pkg })
}

func orHead(base string) string {
	if base == "" {
		return "HEAD"
	}
	return base
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// specs maps each spec to the configuration whose test directory holds it
// most closely. Without a testDir, only files that reach Playwright through
// their imports count.
func (g *graph) specs(configs []string) map[string]string {
	out, depth := map[string]string{}, map[string]int{}
	for _, c := range configs {
		text := jstext.Mask(g.read(c), false)
		isSpec := specMatcher(text)
		var dirs []string
		for _, m := range configTestDir.FindAllStringSubmatch(text, -1) {
			dirs = append(dirs, path.Join(path.Dir(c), m[1]))
		}
		named := len(dirs) > 0
		if !named {
			dirs = []string{path.Dir(c)}
		}
		for _, f := range g.p.files {
			if !isSpec(f) || browserConfig.MatchString(f) {
				continue
			}
			for _, dir := range dirs {
				if n := len(dir) + 1; (dir == "." || strings.HasPrefix(f, dir+"/")) && n > depth[f] && (named || g.usesPlaywright(f)) {
					out[f], depth[f] = c, n
				}
			}
		}
	}
	return out
}

func (g *graph) usesPlaywright(spec string) bool {
	for f := range reach(g.imports, []string{spec}) {
		if (f == spec || testData(f)) && strings.Contains(g.read(f), "playwright") {
			return true
		}
	}
	return false
}

// globText turns the quoted text of a file-name glob into a pattern.
var globText = strings.NewReplacer(`\*`, `[^/]*`, `\?`, `[^/]`, `\{`, `(?:`, `\}`, `)`, `,`, `|`, `@\(`, `(?:`, `\)`, `)`, `\|`, `|`)

// specMatcher accepts Playwright's default names and the ones a testMatch
// of the configuration adds. Playwright itself drops a name it does not run.
func specMatcher(config string) func(string) bool {
	res := []*regexp.Regexp{specFile}
	for _, m := range configMatch.FindAllStringSubmatch(config, -1) {
		for _, part := range matchPart.FindAllStringSubmatch(m[1], -1) {
			text := part[2]
			if part[1] != "" {
				text = "(?:^|/)" + globText.Replace(regexp.QuoteMeta(path.Base(part[1]))) + "$"
			}
			if re, err := regexp.Compile(text); err == nil {
				res = append(res, re)
			}
		}
	}
	return func(f string) bool {
		return slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.MatchString(f) })
	}
}

// opens reports the nearest route a spec, or a page object it imports,
// names in a string.
func (g *graph) opens(spec string, routes []route) (route, bool) {
	if len(routes) == 0 {
		return route{}, false
	}
	var urls []string
	for f := range reach(g.imports, []string{spec}) {
		if f != spec && !testData(f) {
			continue // the product's own links are not visits
		}
		for _, m := range urlLiteral.FindAllStringSubmatch(g.read(f), -1) {
			url := templateArg.ReplaceAllString(m[1], "x")
			if i := strings.IndexAny(url, "?#"); i >= 0 {
				url = url[:i]
			}
			if url != "/" {
				url = strings.TrimSuffix(url, "/")
			}
			urls = append(urls, url)
		}
	}
	for _, r := range routes {
		if slices.ContainsFunc(urls, r.re.MatchString) {
			return r, true
		}
	}
	return route{}, false
}

// pageRoutes are the URLs of the Next.js pages and route handlers among the reached files. A
// layout, template, loading or error file serves everything beneath it.
func (g *graph) pageRoutes(reached map[string]int) []route {
	var out []route
	for _, f := range sortedKeys(reached) {
		if testData(f) {
			continue
		}
		dir, below, what := "", false, "opens "
		if m := apiRoute.FindStringSubmatch(f); m != nil {
			dir, what = m[1]+strings.TrimSuffix(m[2], "/index"), "calls "
		} else if m := appPage.FindStringSubmatch(f); m != nil {
			dir, below = m[1], m[2] != "page"
		} else if m := pagesPage.FindStringSubmatch(f); m != nil && !strings.HasPrefix(m[1], "api/") {
			dir = strings.TrimSuffix(m[1], "index")
			below = path.Base(m[1]) == "_app" || path.Base(m[1]) == "_document"
			if below {
				dir = path.Dir(m[1])
			}
		} else {
			continue
		}
		url := routeURL(dir)
		if re := routePattern(url, below); re != nil {
			out = append(out, route{re, what + url, reached[f], g.pkg(f)})
		}
	}
	return out
}

// routeURL is the URL of a directory under app or pages.
func routeURL(dir string) string {
	var parts []string
	for _, s := range strings.Split(strings.Trim(dir, "/"), "/") {
		if s == "" || s == "." || strings.HasPrefix(s, "(") || strings.HasPrefix(s, "@") {
			continue // route groups and slots are not in the URL
		}
		parts = append(parts, s)
	}
	return "/" + strings.Join(parts, "/")
}

// routePattern matches the URLs of a route whose parameters are written
// [id], [...all], :id, {id} or ${id}.
func routePattern(url string, below bool) *regexp.Regexp {
	url = strings.TrimSuffix(url, "/")
	var b strings.Builder
	b.WriteString("^(?:/[a-z]{2}(?:-[A-Za-z]{2})?)?") // a locale prefix
	for _, s := range strings.Split(strings.TrimPrefix(url, "/"), "/") {
		switch {
		case s == "":
		case strings.HasPrefix(s, "[[..."):
			b.WriteString(`(?:/.+)?`)
		case strings.HasPrefix(s, "[..."):
			b.WriteString(`/.+`)
		case strings.HasPrefix(s, "[") || strings.HasPrefix(s, ":") || strings.ContainsAny(s, "{$"):
			b.WriteString(`/[^/]+`)
		default:
			b.WriteString("/" + regexp.QuoteMeta(s))
		}
	}
	if below {
		b.WriteString(`(?:/.*)?`)
	} else {
		b.WriteString(`/?`)
	}
	re, err := regexp.Compile(b.String() + "$")
	if err != nil {
		return nil
	}
	return re
}
