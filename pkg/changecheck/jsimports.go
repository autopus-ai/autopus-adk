package changecheck

import (
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/jstext"
)

var (
	markup = regexp.MustCompile(`\.(?:vue|svelte|astro)$`)
	// These read code whose comments and strings are blanked, so an import
	// inside a string is not one; the module name is read from the source.
	jsFrom     = regexp.MustCompile(`(?:^|[^\w$.])(import|export)\b([\w$*\s{},]*?)\bfrom\s*["']`)
	jsCall     = regexp.MustCompile("(?:^|[^\\w$.])(import|require)\\s*\\(\\s*[\"'`]")
	jsType     = regexp.MustCompile(`^type(?:\s+[\w$]|\s*[*{])`) // import type X, not a default import named type
	jsDefault  = regexp.MustCompile(`^[\w$]+`)
	jsBraces   = regexp.MustCompile(`\{([^}]*)\}`)
	script     = regexp.MustCompile(`(?is)<script\b[^>]*>(.*?)</script\s*>`)
	astroCode  = regexp.MustCompile(`(?s)^\s*---\r?\n(.*?)\r?\n---`)
	typeAt     = regexp.MustCompile(`(?:\btypeof|\btype\s+[\w$]+(?:<[^=]*>)?\s*=)$`)
	typeMember = regexp.MustCompile(`^\s*\)\s*\.\s*[\w$]+\s*(\(?)`)
	aliasName  = regexp.MustCompile(`\*\s*as\s+([\w$]+)`)
)

// jsImport is one import, require or re-export of a module.
type jsImport struct {
	module   string
	names    []string // the exports it names
	whole    bool     // it takes the module as a value: * as M, import(), require()
	alias    string   // M of * as M, or of a default import
	all      bool     // export * passes every export on
	from, to int      // its lines
}

// typeOnly reports an import("m") at code[from:], whose string opens at
// quote, that only names a type: typeof import("m"), type X = import("m").Y,
// or a member named in an annotation.
func typeOnly(code string, from, quote int) bool {
	before := strings.TrimRight(code[max(0, from-200):from], " \t\r\n")
	if typeAt.MatchString(before) {
		return true
	}
	end := strings.IndexByte(code[quote+1:], code[quote])
	if end < 0 || before == "" || !strings.ContainsRune(":<|&,", rune(before[len(before)-1])) || strings.HasSuffix(before, "||") || strings.HasSuffix(before, "&&") {
		return false
	}
	m := typeMember.FindStringSubmatch(code[quote+end+2:])
	return m != nil && m[1] != "("
}

// jsImports are the imports of a file that take a value, with its code: the
// source with comments and the inside of strings blanked.
func jsImports(file, src string) (code string, out []jsImport) {
	if markup.MatchString(file) {
		src = scripts(file, src)
	}
	code = jstext.Mask(src, true)
	line := func(at int) int { return 1 + strings.Count(src[:at], "\n") }
	module := func(quote int) string {
		rest := src[quote+1:]
		if end := strings.IndexByte(rest, src[quote]); end >= 0 {
			return rest[:end]
		}
		return ""
	}
	for _, m := range jsFrom.FindAllStringSubmatchIndex(code, -1) {
		clause := strings.TrimSpace(code[m[4]:m[5]])
		if jsType.MatchString(clause) {
			continue
		}
		i := jsImport{module: module(m[1] - 1), from: line(m[2]), to: line(m[1]), whole: strings.Contains(clause, "*")}
		if as := aliasName.FindStringSubmatch(clause); as != nil {
			i.alias = as[1]
		} else if def := jsDefault.FindString(clause); def != "" {
			i.whole, i.alias = true, def
		}
		i.all = clause == "*"
		braces := jsBraces.FindStringSubmatch(clause)
		if braces != nil {
			for _, spec := range strings.Split(braces[1], ",") {
				if f := strings.Fields(spec); len(f) > 0 && (f[0] != "type" || len(f) == 1 || f[1] == "as") {
					i.names = append(i.names, f[0])
				}
			}
		}
		if braces != nil && len(i.names) == 0 && strings.Trim(jsBraces.ReplaceAllString(clause, ""), " \t\r\n,") == "" {
			continue // only types
		}
		out = append(out, i)
	}
	for _, m := range jsCall.FindAllStringSubmatchIndex(code, -1) {
		if typeOnly(code, m[2], m[1]-1) {
			continue
		}
		out = append(out, jsImport{module: module(m[1] - 1), from: line(m[1] - 1), to: line(m[1] - 1), whole: true})
	}
	return code, out
}

// scripts blanks everything of a component file but its script, keeping
// every offset and line.
func scripts(file, src string) string {
	out := []byte(src)
	for i, c := range out {
		if c != '\n' {
			out[i] = ' '
		}
	}
	keep := script.FindAllStringSubmatchIndex(src, -1)
	if strings.HasSuffix(file, ".astro") {
		keep = append(keep, astroCode.FindAllStringSubmatchIndex(src, 1)...)
	}
	for _, m := range keep {
		copy(out[m[2]:m[3]], src[m[2]:m[3]])
	}
	return string(out)
}
