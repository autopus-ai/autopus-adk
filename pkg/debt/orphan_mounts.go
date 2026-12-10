package debt

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

// A Go handler often registers its routes on a group it is handed
// (h.RegisterRoutes(group)); the prefix lives at the mount site. The mount
// index follows the group from the call that passes it to the parameter
// that receives it, across files, so a route resolves to its full path.

var (
	goFuncSig = regexp.MustCompile(`^func\s+(?:\(\s*(?:(\w+)\s+)?\*?(\w+)(?:\[[^\]]*\])?\s*\)\s*)?(\w+)\s*(?:\[[^\]]*\])?\(([^)]*)\)`)
	goPkg     = regexp.MustCompile(`^package\s+(\w+)`)
	// goField is a struct field or a variable typed by a constructor or a
	// composite literal: the name and the (package-qualified) type.
	goField     = regexp.MustCompile(`^\s+(\w+)\s+\*?(?:(\w+)\.)?([A-Z]\w*)\s*(?:` + "`" + `.*)?$`)
	goCtorVar   = regexp.MustCompile(`(\w+)\s*:?=\s*&?(?:(\w+)\.)?(?:New)?([A-Z]\w*)[({]`)
	goCall      = regexp.MustCompile(`(?:^|[^\w.])((?:\w+\.)*)(\w+)\(`)
	goInlineGrp = regexp.MustCompile(`^(\w+)\.(?:Group|Route)\(\s*"(/[^"]*)"`)
	routerType  = regexp.MustCompile(`(?:Router|Group|RouterGroup)$`)
)

// mountKey names a Go function: package directory, receiver type ("" for
// a plain function) and name.
type mountKey struct{ dir, recv, name string }

// goSig is a function that takes a router or a group as a parameter.
type goSig struct {
	key     mountKey
	pkg     string
	recvVar string
	params  []string
	router  map[string]bool
	types   map[string][2]string // parameter -> {package, type}
}

// groupRef is where a router variable's path starts: at the router root
// (abs), at a router parameter of the enclosing function (param), or
// unknown; rel is the path the groups add after that start.
type groupRef struct {
	abs   bool
	param string
	rel   string
}

// mountSite is a call that passes a group to a function.
type mountSite struct {
	caller     mountKey
	from       groupRef
	dir, chain string
	name       string
	arg        int
	local      [2]string // the type of a single-name receiver made in the caller
}

type mountIndex struct {
	sigs     map[mountKey]*goSig
	types    map[string]map[string][2]string // dir -> name -> {package, type}
	mounts   []mountSite
	prefixes map[mountKey]map[string]map[string]bool // param -> absolute prefixes
}

func parseSig(dir, pkg, line string) *goSig {
	m := goFuncSig.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	s := &goSig{key: mountKey{dir, m[2], m[3]}, pkg: pkg, recvVar: m[1], router: map[string]bool{}, types: map[string][2]string{}}
	var pending []string
	for _, part := range strings.Split(m[4], ",") {
		fs := strings.Fields(part)
		switch {
		case len(fs) == 1:
			pending = append(pending, fs[0])
		case len(fs) >= 2:
			pending = append(pending, fs[0])
			typ := strings.TrimLeft(fs[len(fs)-1], "*")
			q, t, ok := strings.Cut(typ, ".")
			if !ok {
				q, t = "", typ
			}
			for _, n := range pending {
				s.params = append(s.params, n)
				s.router[n] = routerType.MatchString(typ)
				s.types[n] = [2]string{q, t}
			}
			pending = nil
		}
	}
	return s
}

// buildMounts indexes the router-taking functions, the types of fields and
// variables, and the mount sites of the product Go files, then resolves
// the prefixes each router parameter receives.
func buildMounts(files []srcFile) *mountIndex {
	ix := &mountIndex{sigs: map[mountKey]*goSig{}, types: map[string]map[string][2]string{}, prefixes: map[mountKey]map[string]map[string]bool{}}
	for _, f := range files {
		if !f.product || path.Ext(f.path) != ".go" {
			continue
		}
		dir, pkg := path.Dir(f.path), ""
		if ix.types[dir] == nil {
			ix.types[dir] = map[string][2]string{}
		}
		note := func(name, q, typ string) {
			if old, ok := ix.types[dir][name]; ok && old != [2]string{q, typ} {
				typ = "" // two types under one name: ambiguous
			}
			ix.types[dir][name] = [2]string{q, typ}
		}
		for _, l := range f.lines {
			if m := goPkg.FindStringSubmatch(l); m != nil {
				pkg = m[1]
			} else if s := parseSig(dir, pkg, l); s != nil {
				ix.sigs[s.key] = s
			} else if m := goField.FindStringSubmatch(l); m != nil {
				note(m[1], m[2], m[3])
			}
		}
		scanGoRoutes(f, nil, func(cur *goSig, call, name string, arg int, from groupRef, local [2]string) {
			ix.mounts = append(ix.mounts, mountSite{caller: cur.key, from: from, dir: dir, chain: call, name: name, arg: arg, local: local})
		})
	}
	ix.resolve()
	return ix
}

// callee is the function a mount site calls, when exactly one fits. The
// receiver is the caller's own (m.method), a parameter or a variable the
// caller made (h.RegisterRoutes), a field of the caller's receiver
// (m.field.RegisterRoutes), or a package (pkg.Register); anything longer
// is left unresolved rather than guessed.
func (ix *mountIndex) callee(ms mountSite, caller *goSig) *goSig {
	parts := strings.Split(strings.TrimSuffix(ms.chain, "."), ".")
	if ms.chain == "" {
		return ix.sigs[mountKey{ms.dir, "", ms.name}]
	}
	if caller == nil {
		return nil
	}
	var t [2]string
	pt, isParam := caller.types[parts[0]]
	switch {
	case len(parts) == 1 && parts[0] == caller.recvVar:
		return ix.sigs[mountKey{ms.dir, caller.key.recv, ms.name}]
	case len(parts) == 1 && isParam:
		t = pt
	case len(parts) == 1 && ms.local[1] != "":
		t = ms.local
	case len(parts) == 1:
		t = [2]string{parts[0], ""} // a package function: pkg.RegisterRoutes(g)
	case len(parts) == 2 && parts[0] == caller.recvVar:
		if t = ix.types[ms.dir][parts[1]]; t[1] == "" {
			return nil // unknown or ambiguous field
		}
	default:
		return nil
	}
	qual, recv := t[0], t[1]
	var found *goSig
	for k, s := range ix.sigs {
		if k.recv != recv || k.name != ms.name || qual != "" && s.pkg != qual || qual == "" && k.dir != ms.dir {
			continue
		}
		if found != nil {
			return nil
		}
		found = s
	}
	return found
}

// resolve passes the absolute prefixes along the mount sites until no new
// one appears (bounded, so a cycle ends).
func (ix *mountIndex) resolve() {
	for round, changed := 0, true; changed && round < 10; round++ {
		changed = false
		for _, ms := range ix.mounts {
			caller := ix.sigs[ms.caller]
			s := ix.callee(ms, caller)
			if s == nil || ms.arg >= len(s.params) || !s.router[s.params[ms.arg]] {
				continue
			}
			var from []string
			if ms.from.abs {
				from = []string{ms.from.rel}
			} else {
				for p := range ix.prefixes[ms.caller][ms.from.param] {
					from = append(from, p+ms.from.rel)
				}
			}
			for _, p := range from {
				if ix.prefixes[s.key] == nil {
					ix.prefixes[s.key] = map[string]map[string]bool{}
				}
				set := ix.prefixes[s.key][s.params[ms.arg]]
				if set == nil {
					set = map[string]bool{}
					ix.prefixes[s.key][s.params[ms.arg]] = set
				}
				if !set[p] && len(set) < 16 {
					set[p], changed = true, true
				}
			}
		}
	}
}

// prefixesOf are the absolute prefixes a router parameter receives, sorted.
func (ix *mountIndex) prefixesOf(cur *goSig, param string) []string {
	if ix == nil || cur == nil {
		return nil
	}
	var out []string
	for p := range ix.prefixes[cur.key][param] {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// callArgs are the top-level arguments of the call whose "(" is at open.
func callArgs(line string, open int) []string {
	var args []string
	depth, start := 0, open+1
	for i := open; i < len(line); i++ {
		switch line[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return append(args, strings.TrimSpace(line[start:i]))
			}
		case ',':
			if depth == 1 {
				args, start = append(args, strings.TrimSpace(line[start:i])), i+1
			}
		case '"':
			for i++; i < len(line) && line[i] != '"'; i++ {
				if line[i] == '\\' {
					i++
				}
			}
		}
	}
	return append(args, strings.TrimSpace(line[start:]))
}

// scanGoRoutes walks a Go file's functions, tracking where each router
// variable's path starts, and reports each route registration and each
// call that passes a router variable or an inline group as an argument.
func scanGoRoutes(f srcFile, onRoute func(line int, cur *goSig, ref groupRef, p string), onMount func(cur *goSig, chain, name string, arg int, from groupRef, local [2]string)) {
	dir, pkg := path.Dir(f.path), ""
	var cur *goSig
	prefix, known, base := map[string]string{}, map[string]bool{}, map[string]string{}
	locals := map[string][2]string{} // variables the current function made: h := pkg.NewT()
	ref := func(v string) groupRef {
		if cur != nil && cur.router[v] {
			return groupRef{param: v}
		}
		if b, ok := base[v]; ok {
			return groupRef{param: b, rel: prefix[v]}
		}
		return groupRef{abs: known[v] || isRouterRoot(v), rel: prefix[v]}
	}
	for i, l := range f.lines {
		if m := goPkg.FindStringSubmatch(l); m != nil {
			pkg = m[1]
		}
		if strings.HasPrefix(l, "func ") {
			cur, base, locals = parseSig(dir, pkg, l), map[string]string{}, map[string][2]string{}
			continue
		}
		if m := goCtorVar.FindStringSubmatch(l); m != nil {
			locals[m[1]] = [2]string{m[2], m[3]}
		}
		if m := goGroup.FindStringSubmatch(l); m != nil {
			r := ref(m[2])
			prefix[m[1]], known[m[1]] = r.rel+m[3], r.abs
			delete(base, m[1])
			if r.param != "" {
				base[m[1]] = r.param
			}
			continue
		}
		if onRoute != nil {
			for _, m := range goRoute.FindAllStringSubmatch(l, -1) {
				p := m[2]
				if sp := strings.IndexByte(p, ' '); sp >= 0 { // Go 1.22 "GET /path"
					p = p[sp+1:]
				}
				onRoute(i+1, cur, ref(m[1]), p)
			}
		}
		if onMount == nil || cur == nil {
			continue
		}
		for _, at := range goCall.FindAllStringSubmatchIndex(l, -1) {
			chain, name := l[at[2]:at[3]], l[at[4]:at[5]]
			for k, a := range callArgs(l, at[1]-1) {
				var r groupRef
				if m := goInlineGrp.FindStringSubmatch(a); m != nil {
					r = ref(m[1])
					r.rel += m[2]
				} else if isIdent(a) {
					r = ref(a)
				}
				if r.abs || r.param != "" {
					onMount(cur, chain, name, k, r, locals[strings.TrimSuffix(chain, ".")])
				}
			}
		}
	}
}
