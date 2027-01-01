package debt

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	// tsTestOpen opens a Jest/Vitest/node:test case: it("..."), test('...').
	tsTestOpen = regexp.MustCompile(`^\s*(?:it|test)(?:\.(?:only|concurrent))?\(\s*(['"` + "`" + `])(.*?)['"` + "`" + `]`)
	tsExpect   = regexp.MustCompile(`\bexpect\(`)
	// tsNegative are the matchers that pass on nothing.
	tsNegative = regexp.MustCompile(`^\.(?:toHaveLength\(\s*0\s*\)|toBeNull\(\)|toBeUndefined\(\)|toBeFalsy\(\)|toBe\(\s*(?:0|false|''|""|null|undefined)\s*\)|toEqual\(\s*(?:\[\s*\]|\{\s*\}|''|""|0)\s*\)|toStrictEqual\(\s*(?:\[\s*\]|\{\s*\})\s*\)|not\.)`)
	tsAssign   = regexp.MustCompile(`(?:const|let|var)\s+(?:\{[^}]*\}|\[[^\]]*\]|([A-Za-z_$][\w$]*))\s*(?::[^=]+)?=\s*(?:await\s+)?([A-Za-z_$][\w$.]*)\(`)
	tsCallee   = regexp.MustCompile(`^(?:await\s+)?([A-Za-z_$][\w$.]*)\(`)
)

// vacuousTS are the vacuous cases of a TypeScript or JavaScript test file:
// a case that expects nothing (and asserts nothing another way), or whose
// every expectation passes on nothing for a function no case in the file
// expects something from. Assertions another way: assert, a thrown
// expectation, Cypress should(), Testing Library getBy/findBy (they throw
// when nothing is found), or a local helper that expects something.
func vacuousTS(file string, lines []string) []Item {
	type tcase struct {
		name      string
		line, end int
		subj      []string
		neg, any  bool
		unknown   bool
		allowed   bool
		command   bool
	}
	code, comments := maskSource("js", lines)
	helpers := tsHelpers(code)
	var cases []tcase
	positive := map[string]bool{}
	for i := 0; i < len(code); i++ {
		m := tsTestOpen.FindStringSubmatch(code[i])
		if m == nil {
			continue
		}
		end := blockEnd(code, i)
		failed, guarded := tsCommandOutcome(code[i : end+1])
		c := tcase{name: m[2], line: i + 1, end: end + 1, neg: !guarded, command: failed, allowed: allowVacuous(comments, i+1)}
		vars := map[string]string{}
		for j := i; j <= end; j++ {
			l := code[j]
			if a := tsAssign.FindStringSubmatch(l); a != nil && a[1] != "" {
				vars[a[1]] = tsSubject(a[2])
			}
			if strings.Contains(l, "assert") || strings.Contains(l, "toThrow") && !strings.Contains(l, "not.toThrow") ||
				tsCypress.MatchString(l) || tsThrowingQuery.MatchString(l) {
				c.any, c.neg = true, false
				for _, q := range tsThrowingQuery.FindAllStringSubmatch(l, -1) {
					positive[tsSubject(q[1])] = true
				}
			}
			for _, h := range helpers {
				if hm := regexp.MustCompile(`(?:^|[^\w.$])` + regexp.QuoteMeta(h) + `\(`).FindStringIndex(l); hm != nil {
					c.any, c.neg = true, false
					if cm := tsCallee.FindStringSubmatch(strings.TrimSpace(paren(l[hm[1]:]))); cm != nil {
						positive[tsSubject(cm[1])] = true
					}
				}
			}
			for _, loc := range tsExpect.FindAllStringIndex(l, -1) {
				arg, rest := parenArg(l[loc[1]:])
				c.any = true
				subject := ""
				if cm := tsCallee.FindStringSubmatch(strings.TrimSpace(arg)); cm != nil {
					subject = tsSubject(cm[1])
				} else if v, ok := vars[strings.TrimSpace(arg)]; ok {
					subject = v
				}
				if tsNegative.MatchString(rest) {
					c.unknown = c.unknown || subject == ""
					c.subj = append(c.subj, subject)
				} else {
					c.neg = false
					if subject != "" {
						positive[subject] = true
					}
				}
			}
		}
		cases = append(cases, c)
		i = end
	}
	var out []Item
	for _, c := range cases {
		reason := ""
		title := truncate(c.name, 60)
		prefix := string(KindVacuous) + "\x00"
		switch {
		case c.allowed:
		case c.command:
			reason, prefix = commandReason, commandCheckPrefix
			title = c.name
		case !c.any:
			reason = "expects nothing"
		case c.neg && !c.unknown:
			hit := true
			for _, s := range c.subj {
				hit = hit && !positive[s]
			}
			if hit {
				sort.Strings(c.subj)
				reason = fmt.Sprintf("expects only empty, zero or nothing from %s, and no case in this file expects something from it",
					strings.Join(dedupe(c.subj), ", "))
			}
		}
		if reason != "" {
			out = append(out, Item{Kind: KindVacuous, Key: prefix + file + "\x00" + c.name,
				File: file, Line: c.line, Lines: c.end - c.line + 1, Text: title + ": " + reason, Ends: []int{c.end}})
		}
	}
	return out
}

var (
	// tsCypress is a Cypress assertion; tsThrowingQuery a Testing Library
	// query that throws when nothing matches.
	tsCypress       = regexp.MustCompile(`\bcy\..*\.should\(`)
	tsThrowingQuery = regexp.MustCompile(`\b((?:get|find)(?:All)?By\w+)\(`)
	tsFuncDecl      = regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+([A-Za-z_$][\w$]*)\s*\(|^\s*(?:export\s+)?const\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s*)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*=>`)
	tsQueryPrefix   = regexp.MustCompile(`^(?:query|get|find)(?:All)?(By\w+)$`)
)

// tsSubject names the function a checked value came from; Testing
// Library's queryBy/getBy/findBy of one query name the same subject, so a
// getByText positive control covers a queryByText that finds nothing.
func tsSubject(callee string) string {
	name := lastPart(callee)
	if m := tsQueryPrefix.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return name
}

// tsHelpers are the functions a test file defines that expect something.
func tsHelpers(code []string) []string {
	var out []string
	for i, l := range code {
		m := tsFuncDecl.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		name := m[1] + m[2]
		if tsExpect.MatchString(strings.Join(code[i:blockEnd(code, i)+1], "\n")) {
			out = append(out, name)
		}
	}
	return out
}

// blockEnd is the line where the brace block opened on line i closes.
func blockEnd(code []string, i int) int {
	depth, end := 0, i
	for j := i; j < len(code) && j < i+400; j++ {
		depth += strings.Count(code[j], "{") - strings.Count(code[j], "}")
		end = j
		if j > i && depth <= 0 || j == i && depth == 0 && strings.Contains(code[j], "}") {
			break
		}
	}
	return end
}

func lastPart(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// parenArg splits the text after an opening parenthesis into the argument
// up to its matching close and what follows.
func parenArg(s string) (arg, rest string) {
	depth := 1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[:i], s[i+1:]
			}
		}
	}
	return s, ""
}

// testFacts shares input and syntax trees between the two test checks.
func (e *fileEntry) testFacts(root, f string) (*vacFile, *circFacts) {
	lang := writeLang(f)
	if lang != "go" && lang != "js" {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
	if err != nil || len(data) > maxScanBytes || strings.Contains(string(data[:min(len(data), 1024)]), "Code generated") {
		return nil, nil
	}
	lines := strings.Split(string(data), "\n")
	if lang == "go" {
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, f, data, parser.SkipObjectResolution)
		if err != nil {
			return nil, nil
		}
		e.ShadowsLen = shadowsLen(tree)
		return vacuousGo(fset, tree, lines), circularGoFile(f, fset, tree)
	}
	return &vacFile{Items: vacuousTS(f, lines)}, circularTSTest(f, string(data), lines)
}
