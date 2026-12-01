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
	jsRoute    = regexp.MustCompile(`(?:^|[^\w.])(\w+)\.(?:get|post|put|patch|delete|all|head|options)\(\s*['"\x60](/[^'"\x60]*)['"\x60]\s*,`)
	jsServers  = []string{"express", "fastify", "koa-router", "@koa/router", "hono"}
	literalRe  = regexp.MustCompile("\"([^\"\\\\]*(?:\\\\.[^\"\\\\]*)*)\"|'([^'\\\\]*(?:\\\\.[^'\\\\]*)*)'|`([^`]*)`")
	interpRe   = regexp.MustCompile(`\$\{[^}]*\}|\{[^}/]*\}|%[sdvq]|:\w+|\[[^\]/]*\]`)
	hostRe     = regexp.MustCompile(`^[a-z]+://[^/]*`)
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
	partial bool // a prefix the registration did not show (a group passed in)
}

func segments(p string) []string {
	p = interpRe.ReplaceAllString(p, "*")
	var out []string
	for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
		if strings.ContainsAny(s, "*") {
			s = "*"
		}
		out = append(out, s)
	}
	return out
}

// routesOf are a file's route registrations, with the prefixes of the
// groups made in the same file.
func routesOf(f srcFile) []route {
	ext := path.Ext(f.path)
	var out []route
	switch {
	case ext == ".go":
		prefix := map[string]string{}
		known := map[string]bool{}
		for i, l := range f.lines {
			if m := goGroup.FindStringSubmatch(l); m != nil {
				prefix[m[1]], known[m[1]] = prefix[m[2]]+m[3], known[m[2]] || isRouterRoot(m[2])
				continue
			}
			for _, m := range goRoute.FindAllStringSubmatch(l, -1) {
				p := m[2]
				if sp := strings.IndexByte(p, ' '); sp >= 0 { // Go 1.22 "GET /path"
					p = p[sp+1:]
				}
				full := prefix[m[1]] + p
				out = append(out, route{file: f.path, line: i + 1, path: full, segs: segments(full), partial: !known[m[1]] && !isRouterRoot(m[1])})
			}
		}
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
	segs []string
	open bool
}

// callSites are the path-like string literals of non-test code, except on
// route registration lines themselves.
func callSites(files []srcFile, regLines map[string]bool) map[string][]callSite {
	byLast := map[string][]callSite{} // indexed by each meaningful segment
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
				if !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "${") || strings.ContainsAny(s, " \n<>") {
					continue
				}
				if q := strings.IndexAny(s, "?#"); q >= 0 {
					s = s[:q]
				}
				c := callSite{segs: segments(s), open: strings.HasSuffix(s, "/") && len(s) > 1}
				seen := map[string]bool{}
				for _, seg := range c.segs {
					if !versionSeg.MatchString(seg) && !seen[seg] {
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

func segMatch(a, b string) bool { return a == b || a == "*" || b == "*" }

// calls reports whether a call site names a route: its segments match the
// route's tail (a base URL or group prefix may come before it), or, for an
// open fragment, a run of the route followed by more.
func (c callSite) calls(r route) bool {
	cs := c.segs
	for len(cs) > 0 && cs[0] == "*" { // a base URL interpolated in front
		cs = cs[1:]
	}
	if len(cs) == 0 || len(cs) > len(r.segs) && !r.partial {
		return false
	}
	runAt := func(at int) bool {
		for k := range cs {
			if at+k >= len(r.segs) || !segMatch(cs[k], r.segs[at+k]) {
				return false
			}
		}
		return true
	}
	if c.open {
		for at := 0; at+len(cs) < len(r.segs); at++ {
			if runAt(at) {
				return true
			}
		}
		return false
	}
	if len(cs) <= len(r.segs) {
		return runAt(len(r.segs) - len(cs))
	}
	// A partial route: the call names more of the path than the route shows.
	off := len(cs) - len(r.segs)
	for k := range r.segs {
		if !segMatch(cs[off+k], r.segs[k]) {
			return false
		}
	}
	return true
}

// uncalledRoutes are the registered routes no call site names, in the
// project's own non-test code or the extra caller roots.
func uncalledRoutes(files, callers []srcFile) []Item {
	var routes []route
	regLines := map[string]bool{}
	for _, f := range files {
		if !f.product {
			continue
		}
		for _, r := range routesOf(f) {
			routes = append(routes, r)
			regLines[r.file+":"+itoa(r.line)] = true
		}
	}
	sites := callSites(append(append([]srcFile(nil), files...), callers...), regLines)
	var out []Item
	for _, r := range routes {
		key := ""
		for k := len(r.segs) - 1; k >= 0; k-- {
			if !versionSeg.MatchString(r.segs[k]) {
				key = r.segs[k]
				break
			}
		}
		if key == "" {
			continue // a root or parameter-only path: cannot tell
		}
		called := false
		for _, c := range sites[key] {
			if c.calls(r) {
				called = true
				break
			}
		}
		if !called {
			out = append(out, orphanItem(OrphanRoute, r.file, r.line, r.path, r.path+": no client code requests it"))
		}
	}
	return out
}
