package debt

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Reuse the source mask for test analysis and predicate discovery. Use
// original source only after locating code: masked literals would make
// different thresholds or labels indistinguishable.
func (e *fileEntry) textFacts(file string, lines []string) {
	ext := path.Ext(file)
	switch {
	case ext == ".rs":
		t := rustMasked(lines)
		depth := braceDepths(t.s)
		e.Circ = circularRust(t, lines, depth)
		e.Rules = textRules(file, lines, t, depth)
	case ext == ".py":
		e.Rules = textRules(file, lines, newCircText(lines, "py"), nil)
	case isJS(file):
		t := newCircText(lines, "ts")
		e.Circ = circularTSModule(t)
		if ext == ".ts" && !strings.HasSuffix(file, ".d.ts") {
			e.Rules = textRules(file, lines, t, braceDepths(t.s))
		}
	}
}

// Each header captures the function name, parameter list and body prefix.
var ruleSyntax = map[string]struct {
	header, paramType *regexp.Regexp
}{
	".py": {
		regexp.MustCompile(`^def\s+(\w+)\s*\(([^()]*)\)\s*(?:->\s*bool\s*)?:(.*)$`),
		regexp.MustCompile(`^(?:int|float|str|bool)?$`),
	},
	".rs": {
		regexp.MustCompile(`^(?:pub(?:\(crate\))?\s+)?fn\s+(\w+)\s*\(([^()]*)\)\s*->\s*bool\s*(\{.*)$`),
		regexp.MustCompile(`^(?:[iu](?:8|16|32|64|128|size)|f32|f64|bool|&str)$`),
	},
	".ts": {
		regexp.MustCompile(`^(?:export\s+)?(?:function|const)\s+(\w+)\s*=?\s*\(([^()]*)\)\s*(?::\s*boolean\s*)?(.*)$`),
		regexp.MustCompile(`^(?:number|string|boolean|bigint)$`),
	},
}

func textRules(file string, lines []string, t circText, depth []int) []ruleFact {
	ext := path.Ext(file)
	var out []ruleFact
	previous := ""
	for i, off := range t.lines {
		end := len(t.s)
		if i+1 < len(t.lines) {
			end = t.lines[i+1]
		}
		code := strings.TrimSpace(t.s[off:end])
		if code == "" {
			continue
		}
		prev := previous
		previous = code
		if depth != nil && depth[off] != 0 || strings.HasPrefix(prev, "@") ||
			ext == ".rs" && strings.HasSuffix(prev, "]") {
			continue // nested, decorated, cfg-gated or attributed
		}
		m := ruleSyntax[ext].header.FindStringSubmatch(lines[i])
		if m == nil || !strings.HasPrefix(code, strings.TrimSpace(strings.TrimSuffix(lines[i], m[3]))) {
			continue
		}
		expr, last := ruleBody(ext, lines, i, strings.TrimSpace(m[3]))
		if sig := textPredicate(ext, m[2], expr); sig != "" {
			out = append(out, newRule(file, ext, m[1], sig, i+1, last+1))
		}
	}
	return out
}

// Only a single expression can own the decision. Never join a TypeScript
// return to its next line (automatic semicolon insertion).
func ruleBody(ext string, lines []string, i int, tail string) (string, int) {
	end := i
	switch ext {
	case ".py":
		if tail == "" && i+1 < len(lines) && strings.IndexAny(lines[i+1], " \t") == 0 {
			end++
			tail = strings.TrimSpace(lines[end])
		}
		ret, ok := strings.CutPrefix(tail, "return ")
		if !ok {
			return "", end
		}
		for _, next := range lines[end+1:] {
			if strings.TrimSpace(next) == "" || strings.HasPrefix(strings.TrimSpace(next), "#") {
				continue
			}
			if strings.IndexAny(next, " \t") == 0 {
				return "", end // a second statement, e.g. yield in a generator
			}
			break
		}
		return strings.TrimSpace(ret), end
	case ".ts":
		if rest, arrow := strings.CutPrefix(tail, "=>"); arrow {
			tail = strings.TrimSpace(rest)
			if !strings.HasPrefix(tail, "{") {
				if !strings.HasSuffix(tail, ";") {
					for _, next := range lines[end+1:] {
						if strings.TrimSpace(next) == "" {
							continue
						}
						if !ruleSyntax[ext].header.MatchString(next) {
							return "", end // the next line might continue the expression
						}
						break
					}
				}
				return strings.TrimSuffix(tail, ";"), end
			}
		}
	}
	if !strings.HasPrefix(tail, "{") {
		return "", end
	}
	body := strings.TrimSpace(tail[1:])
	if body == "" && end+1 < len(lines) {
		end++
		body = strings.TrimSpace(lines[end])
	}
	if strings.HasSuffix(body, "}") {
		body = strings.TrimSpace(strings.TrimSuffix(body, "}"))
	} else if end+1 < len(lines) && strings.TrimSpace(lines[end+1]) == "}" {
		end++
	} else {
		return "", end
	}
	if ret, ok := strings.CutPrefix(body, "return "); ok {
		return strings.TrimSuffix(strings.TrimSpace(ret), ";"), end
	}
	if ext == ".rs" {
		return body, end
	}
	return "", end
}

var (
	ruleParam   = regexp.MustCompile(`^[a-zA-Z_]\w*$`)
	ruleAtom    = regexp.MustCompile(`^(?:[a-zA-Z_]\w*|-?[0-9]+(?:\.[0-9]+)?|"[^"\\]*"|'[^'\\]*')`)
	ruleCompare = regexp.MustCompile(`^(?:===|!==|[<>!=]=|[<>])`)
	ruleJoin    = regexp.MustCompile(`^(?:&&|\|\||and\b|or\b)`)
)

// Match complete comparisons joined by boolean operators. Preserve the
// language, argument positions and types, grouping, operators and literals.
// Anything outside this grammar (including a call or a field read) opts out.
func textPredicate(ext, args, expr string) string {
	if expr == "" {
		return ""
	}
	params := map[string]string{}
	var sig strings.Builder
	for _, arg := range strings.Split(args, ",") {
		name, typ, annotated := strings.Cut(arg, ":")
		name, typ = strings.TrimSpace(name), strings.TrimSpace(typ)
		if !ruleParam.MatchString(name) || params[name] != "" || !ruleSyntax[ext].paramType.MatchString(typ) || annotated && typ == "" {
			return ""
		}
		params[name] = "$" + strconv.Itoa(len(params))
		sig.WriteString(typ + ";")
	}
	needAtom, compares, depth, usesParam := true, 0, 0, false
	for expr != "" {
		var tok string
		switch {
		case needAtom && expr[0] == '(':
			depth++
			tok = "("
		case !needAtom && expr[0] == ')':
			depth--
			if depth < 0 {
				return ""
			}
			tok = ")"
		case needAtom:
			tok = ruleAtom.FindString(expr)
			if ruleParam.MatchString(tok) && params[tok] == "" {
				return "" // global or local read
			}
			needAtom = false
		case ruleCompare.MatchString(expr):
			tok = ruleCompare.FindString(expr)
			needAtom = true
			compares++
		default:
			tok = ruleJoin.FindString(expr)
			if (ext == ".py") != (tok == "and" || tok == "or") {
				return ""
			}
			needAtom = true
		}
		if tok == "" {
			return ""
		}
		expr = strings.TrimLeft(expr[len(tok):], " \t")
		if id := params[tok]; !needAtom && id != "" {
			tok, usesParam = id, true
		}
		sig.WriteByte(0)
		sig.WriteString(tok)
	}
	if needAtom || depth != 0 || compares < 2 || !usesParam {
		return ""
	}
	return sig.String()
}
