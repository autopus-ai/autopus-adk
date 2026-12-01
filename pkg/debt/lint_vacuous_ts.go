package debt

import (
	"fmt"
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
// expects something from.
func vacuousTS(file string, lines []string) []Item {
	type tcase struct {
		name    string
		line    int
		subj    []string
		neg     bool
		any     bool
		unknown bool
	}
	var cases []tcase
	positive := map[string]bool{}
	for i := 0; i < len(lines); i++ {
		m := tsTestOpen.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		end := i
		depth := 0
		for j := i; j < len(lines) && j < i+400; j++ {
			depth += strings.Count(lines[j], "{") - strings.Count(lines[j], "}")
			end = j
			if j > i && depth <= 0 {
				break
			}
		}
		c := tcase{name: m[2], line: i + 1, neg: true}
		vars := map[string]string{}
		for j := i; j <= end; j++ {
			l := lines[j]
			if a := tsAssign.FindStringSubmatch(l); a != nil && a[1] != "" {
				vars[a[1]] = lastPart(a[2])
			}
			if strings.Contains(l, "assert") || strings.Contains(l, "toThrow") && !strings.Contains(l, "not.toThrow") {
				c.any, c.neg = true, false
			}
			for _, loc := range tsExpect.FindAllStringIndex(l, -1) {
				arg, rest := parenArg(l[loc[1]:])
				c.any = true
				subject := ""
				if cm := tsCallee.FindStringSubmatch(arg); cm != nil {
					subject = lastPart(cm[1])
				} else if v, ok := vars[strings.TrimSpace(arg)]; ok {
					subject = v
				}
				if tsNegative.MatchString(rest) {
					if subject == "" {
						c.unknown = true
					}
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
		switch {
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
			out = append(out, Item{Kind: KindVacuous, Key: string(KindVacuous) + "\x00" + file + "\x00" + c.name,
				File: file, Line: c.line, Lines: 1, Text: truncate(c.name, 60) + ": " + reason})
		}
	}
	return out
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

// vacuousTests reads a test file of a language the measure knows (Go,
// TypeScript, JavaScript) for vacuous tests.
func vacuousTests(root, f string) []Item {
	lang := writeLang(f)
	if lang != "go" && lang != "js" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
	if err != nil || len(data) > maxScanBytes || strings.Contains(string(data[:min(len(data), 1024)]), "Code generated") {
		return nil
	}
	if lang == "go" {
		return vacuousGo(f, data)
	}
	return vacuousTS(f, strings.Split(string(data), "\n"))
}
