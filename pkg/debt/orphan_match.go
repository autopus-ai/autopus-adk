package debt

import (
	"regexp"
	"strings"
)

// idInterp is a placeholder that names an identifier ({workspace_id},
// ${agentId}, ${encodeURIComponent(resource.id)}): it stands for a route
// parameter, never for a literal segment such as an action.
var idInterp = regexp.MustCompile(`\$\{[^}]*?(?:id|Id|ID)\)*\s*\}|\{\w*(?:id|Id|ID)\}`)

// callSegments are a client path's segments, an id placeholder as "#".
func callSegments(p string) []string {
	segs := segments(idInterp.ReplaceAllString(p, "#"))
	for k, s := range segs {
		if strings.Contains(s, "#") {
			segs[k] = "#"
		}
	}
	return segs
}

// literal is a segment that is neither a placeholder nor a version or api
// prefix.
func literal(s string) bool {
	return s != "#" && !strings.Contains(s, "*") && !versionSeg.MatchString(s)
}

func literals(segs []string) int {
	n := 0
	for _, s := range segs {
		if literal(s) {
			n++
		}
	}
	return n
}

// lastLiteral is the index of a route's last literal segment, or -1.
func lastLiteral(segs []string) int {
	for k := len(segs) - 1; k >= 0; k-- {
		if !versionSeg.MatchString(segs[k]) {
			return k
		}
	}
	return -1
}

func segMatch(a, b string) bool {
	if a == "#" || b == "#" { // an id placeholder stands for a parameter only
		return a == b || a == "*" || b == "*"
	}
	return a == b || a == "*" || b == "*" || globMatch(a, b) || globMatch(b, a)
}

// globMatch matches a segment that mixes text with placeholders
// (step-up* from "step-up${suffix}") against a literal one.
func globMatch(pat, s string) bool {
	parts := strings.Split(pat, "*")
	if len(parts) < 2 || strings.Contains(s, "*") || !strings.HasPrefix(s, parts[0]) || !strings.HasSuffix(s[len(parts[0]):], parts[len(parts)-1]) {
		return false
	}
	return len(s) >= len(parts[0])+len(parts[len(parts)-1])
}

// match reports whether a call site names a route: its segments match the
// route's tail (a base URL or group prefix may come before it), or, for an
// open fragment, a run of the route followed by more. loose is a match
// that puts a call literal where the route has a parameter
// (review-runs/preparations against review-runs/:id).
//
// A run matches when every segment matches and it covers the route's last
// literal. A call literal must meet the same route literal: once when the
// call names that last literal itself, twice when a placeholder stands for
// it (workspaces/{id}/symphony/{action} names symphony/enable;
// messages/{id} does not name messages/search). A test-support file's
// placeholder never stands for a literal: a probe's loop names its own.
func (c *callSite) match(r route) (ok, loose bool) {
	cs := c.segs
	for len(cs) > 0 && (cs[0] == "*" || cs[0] == "#") { // a base URL interpolated in front
		cs = cs[1:]
	}
	if len(cs) == 0 || len(cs) > len(r.segs) && !r.partial {
		return false, false
	}
	last := lastLiteral(r.segs)
	runAt := func(at int) (bool, bool) {
		if last < at || last >= at+len(cs) {
			return false, false
		}
		lits, need, loose := 0, 1, false
		if cs[last-at] != r.segs[last] {
			need = 2
			if c.support {
				return false, false
			}
		}
		for k := range cs {
			if at+k >= len(r.segs) || !segMatch(cs[k], r.segs[at+k]) {
				return false, false
			}
			if cs[k] == r.segs[at+k] && literal(cs[k]) {
				lits++
			}
			loose = loose || r.segs[at+k] == "*" && literal(cs[k])
		}
		return lits >= need, loose
	}
	if c.open {
		for at := 0; at+len(cs) < len(r.segs); at++ {
			if ok, loose := runAt(at); ok {
				return ok, loose
			}
		}
		return false, false
	}
	if len(cs) <= len(r.segs) {
		return runAt(len(r.segs) - len(cs))
	}
	// A partial route: the call names more of the path than the route shows.
	cs = cs[len(cs)-len(r.segs):]
	return runAt(0)
}

// namer reports whether a call names some route exactly (no literal where
// the route has a parameter). A router prefers a static segment to a
// parameter, so such a call is that route's, not a loose match's.
func namer(routes []route) func(*callSite) bool {
	byLit := map[string][]route{}
	for _, r := range routes {
		for _, v := range append([]route{r}, r.alts...) {
			for _, s := range v.segs {
				if literal(s) {
					byLit[s] = append(byLit[s], v)
				}
			}
		}
	}
	memo := map[*callSite]bool{}
	return func(c *callSite) bool {
		named, done := memo[c]
		if done {
			return named
		}
		for _, s := range c.segs {
			if !literal(s) || named {
				continue
			}
			for _, v := range byLit[s] {
				if ok, loose := c.match(v); ok && !loose {
					named = true
					break
				}
			}
		}
		memo[c] = named
		return named
	}
}
