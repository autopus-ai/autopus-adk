package debt

import (
	"path"
	"regexp"
	"strings"
)

var (
	// goRoute is a Go router registration: net/http, chi, gin, echo, fiber.
	goRoute = regexp.MustCompile(`(?:^|[^\w])(\w+)\.(?:Get|Post|Put|Patch|Delete|Head|Options|All|Any|GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|HandleFunc|Handle|Method|MethodFunc)\(\s*(?:http\.Method\w+\s*,\s*|"[A-Z]+"\s*,\s*)?"((?:[A-Z]+ )?/[^"]*)"`)
	goGroup = regexp.MustCompile(`(\w+)\s*:?=\s*(\w+)\.(?:Group|Route|Mount)\(\s*"(/[^"]*)"`)
	// jsRoute is an Express, Fastify, Koa or Hono registration.
	jsRoute   = regexp.MustCompile(`(?:^|[^\w.])(\w+)\.(?:get|post|put|patch|delete|all|head|options)\(\s*['"\x60](/[^'"\x60]*)['"\x60]\s*,`)
	jsServers = []string{"express", "fastify", "koa-router", "@koa/router", "hono"}
	literalRe = regexp.MustCompile("\"([^\"\\\\]*(?:\\\\.[^\"\\\\]*)*)\"|'([^'\\\\]*(?:\\\\.[^'\\\\]*)*)'|`([^`]*)`")
	interpRe  = regexp.MustCompile(`\$\{[^}]*\}|\{[^}/]*\}|%[sdvq]|:\w+(?:<[^>/]*>)?\??|\[[^\]/]*\]`)
	hostRe    = regexp.MustCompile(`^[a-z]+://[^/]*`)
	// baseFirst is a path after a formatted base URL: "{}/api", "%s/api".
	baseFirst  = regexp.MustCompile(`^(?:\{\w*\}|%s)/`)
	versionSeg = regexp.MustCompile(`^(api|v\d+(\.\d+)?|\*|)$`)
	// routeGroupRe is a Next.js route group directory, which is not a path segment.
	routeGroupRe = regexp.MustCompile(`/\([^)]*\)`)
)

// route is one registered path: its segments, "*" for a parameter.
type route struct {
	file    string
	line    int
	path    string
	segs    []string
	partial bool    // a prefix the registration did not show (a group passed in)
	alts    []route // the same registration under another mount prefix
}

func segments(p string) []string {
	p = interpRe.ReplaceAllString(p, "*")
	var out []string
	for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
		if strings.Trim(s, "*") == "" && s != "" {
			s = "*"
		}
		out = append(out, s) // a mixed segment (step-up*) stays a pattern
	}
	return out
}

// routesOf are a file's route registrations, with the prefixes of the
// groups made in the same file or, for a group passed in, the prefixes it
// was mounted at.
func routesOf(f srcFile, ix *mountIndex) []route {
	ext := path.Ext(f.path)
	var out []route
	switch {
	case ext == ".go":
		scanGoRoutes(f, func(line int, cur *goSig, ref groupRef, p string) {
			r := route{file: f.path, line: line, path: ref.rel + p, partial: !ref.abs}
			for k, pre := range ix.prefixesOf(cur, ref.param) {
				alt := route{file: f.path, line: line, path: pre + ref.rel + p}
				if k == 0 {
					r = alt
				} else {
					r.alts = append(r.alts, alt)
				}
			}
			r.segs = segments(r.path)
			for k := range r.alts {
				r.alts[k].segs = segments(r.alts[k].path)
			}
			out = append(out, r)
		}, nil)
	case isJS(f.path):
		if base := strings.TrimSuffix(path.Base(f.path), ext); base == "route" && strings.Contains("/"+f.path, "/app/") {
			p := "/" + strings.SplitN("/"+path.Dir(f.path), "/app/", 2)[1]
			p = routeGroupRe.ReplaceAllString(p, "")
			return []route{{file: f.path, line: 1, path: p, segs: segments(p)}}
		}
		if i := strings.Index("/"+f.path, "/pages/api/"); i >= 0 {
			p := "/" + strings.TrimSuffix(("/" + f.path)[i+len("/pages/"):], ext)
			p = strings.TrimSuffix(p, "/index")
			return []route{{file: f.path, line: 1, path: p, segs: segments(p)}}
		}
		if !importsAny(f.lines, jsServers) {
			return nil
		}
		for i, l := range f.lines {
			for _, m := range jsRoute.FindAllStringSubmatch(l, -1) {
				out = append(out, route{file: f.path, line: i + 1, path: m[2], segs: segments(m[2]), partial: true})
			}
		}
	}
	return out
}

func isRouterRoot(v string) bool {
	switch v {
	case "app", "router", "r", "mux", "e", "engine", "server", "srv", "http":
		return true
	}
	return false
}

func importsAny(lines []string, pkgs []string) bool {
	for _, l := range lines {
		if m := jsImportRe.FindStringSubmatch(l); m != nil && jsPkg(m[1], pkgs) {
			return true
		}
	}
	return false
}

// callSite is a path a client names: segments, and whether it is a
// fragment that continues (a literal ending in "/" joined to more).
type callSite struct {
	segs    []string
	open    bool
	support bool // in a test-support file (an e2e probe, a fixture)
}

// callSites are the path-like string literals of non-test code, except on
// route registration lines themselves.
func callSites(files []srcFile, regLines map[string]bool) map[string][]*callSite {
	byLast := map[string][]*callSite{} // indexed by each meaningful segment
	for _, f := range files {
		if f.test {
			continue
		}
		for i, l := range f.lines {
			if !strings.Contains(l, "/") || regLines[f.path+":"+itoa(i+1)] || isCommentLine(strings.TrimSpace(l)) {
				continue
			}
			for _, m := range literalRe.FindAllStringSubmatch(l, -1) {
				s := m[1] + m[2] + m[3]
				s = hostRe.ReplaceAllString(s, "")
				if !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "${") && !baseFirst.MatchString(s) || strings.ContainsAny(s, " \n<>") {
					continue
				}
				if q := strings.IndexAny(s, "?#"); q >= 0 {
					s = s[:q]
				}
				c := &callSite{segs: callSegments(s), open: strings.HasSuffix(s, "/") && len(s) > 1, support: testSupport(f.path)}
				if !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "${") && literals(c.segs) < 2 {
					continue // "{}/preview": too little after a formatted base to name a route
				}
				seen := map[string]bool{}
				for _, seg := range c.segs {
					if !versionSeg.MatchString(seg) && seg != "#" && !seen[seg] {
						seen[seg] = true
						byLast[seg] = append(byLast[seg], c)
					}
				}
			}
		}
	}
	return byLast
}

func itoa(n int) string {
	var b [20]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			return string(b[i:])
		}
	}
}

// uncalledRoutes are the registered routes no call site names, in the
// project's own non-test code or the extra caller roots.
func uncalledRoutes(files, callers []srcFile) []Item {
	var routes []route
	regLines := map[string]bool{}
	ix := buildMounts(files)
	for _, f := range files {
		if !f.product {
			continue
		}
		for _, r := range routesOf(f, ix) {
			routes = append(routes, r)
			regLines[r.file+":"+itoa(r.line)] = true
		}
	}
	sites := callSites(append(append([]srcFile(nil), files...), callers...), regLines)
	names := namer(routes)
	var out []Item
	for _, r := range routes {
		called, known := false, false
		for _, v := range append([]route{r}, r.alts...) {
			// Every literal segment is a lookup key: a call may hold a
			// placeholder ({action}) where the route has its last literal.
			for k := lastLiteral(v.segs); k >= 0 && !called; k-- {
				if versionSeg.MatchString(v.segs[k]) {
					continue
				}
				known = true
				for _, c := range sites[v.segs[k]] {
					if ok, loose := c.match(v); ok && (!loose || !names(c)) {
						called = true
						break
					}
				}
			}
		}
		if known && !called {
			out = append(out, orphanItem(OrphanRoute, r.file, r.line, r.path, r.path+": no client code requests it"))
		}
	}
	return out
}
