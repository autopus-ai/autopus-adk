package debt

import (
	"path"
	"regexp"
	"strings"
)

// KindUnsafeWrite is a file write, rename or removal through a raw API in a
// project that declares a safe write helper (one that refuses symbolic
// links and files it does not own). It blocks until the code uses the
// helper or a comment says why it may not: `autopus:allow unsafe-write
// <reason>` on the line or the line above.
const KindUnsafeWrite Kind = "unsafe-write"

// KindSafeHelper is a file that declares itself a safe write helper, which
// exempts every write in it. Declaring one is a person's decision: a new
// declaration blocks until the baseline records it, and one without a
// reason declares nothing.
const KindSafeHelper Kind = "safe-write-helper"

// SafeHelperMark declares a safe write helper, followed by why.
const SafeHelperMark = "autopus:safe-write-helper"

var (
	// An annotation is a comment that starts with it: one that only
	// mentions it (documentation of the rule) declares nothing.
	allowWrite  = regexp.MustCompile(`^[\s/*#!-]*autopus:allow\s+unsafe-write\s+\S`)
	helperMark  = regexp.MustCompile(`^[\s/*#!-]*autopus:safe-write-helper\b[\s:]*(.*)`)
	goOSImport  = regexp.MustCompile(`^\s*(?:import\s+)?(\w+)\s+"(os|io/ioutil)"`)
	goWriteFlag = regexp.MustCompile(`O_WRONLY|O_RDWR|O_CREATE|O_APPEND|O_TRUNC`)
	rsWrite     = regexp.MustCompile(`\bfs::(?:write|remove_file|remove_dir|remove_dir_all|rename)\(|\bFile::create\(`)
	rsOpen      = regexp.MustCompile(`\b(?:File::options|OpenOptions::new)\(\)`)
	rsOpenWrite = regexp.MustCompile(`\.(?:write|append|create|create_new|truncate)\(\s*true\s*\)`)
	pyWrite     = regexp.MustCompile(`\bshutil\.(?:rmtree|move)\(|\bos\.(?:remove|unlink|rename|replace|rmdir|removedirs)\(|\.(?:write_text|write_bytes|unlink|rmdir)\(`)
	pyOpen      = regexp.MustCompile(`(\b(?:io|codecs)\.|\.|\b)open\(`)
)

// helperDecl is a file's safe write helper declaration.
type helperDecl struct {
	Line   int
	Reason string
}

// unsafeWrites are a product file's raw writes, without the ones a comment
// allows, and its safe write helper declaration if any. Strings and
// comments never count as calls; annotations count only in comments.
func unsafeWrites(file string, lines []string) (items []Item, helper *helperDecl) {
	lang := writeLang(file)
	if lang == "" {
		return nil, nil
	}
	code, comments := maskSource(lang, lines)
	find := writeFinder(lang, code)
	for i := range code {
		if m := helperMark.FindStringSubmatch(comments[i]); m != nil && helper == nil {
			helper = &helperDecl{Line: i + 1, Reason: strings.TrimSpace(m[1])}
		}
		at := find(i)
		if at < 0 || inString(code[i][:at]) {
			continue
		}
		if allowWrite.MatchString(comments[i]) || i > 0 && allowWrite.MatchString(comments[i-1]) {
			continue
		}
		norm := strings.Join(strings.Fields(code[i]), " ")
		items = append(items, Item{Kind: KindUnsafeWrite, Key: string(KindUnsafeWrite) + "\x00" + file + "\x00" + digest(norm),
			File: file, Line: i + 1, Lines: 1, Text: truncate(strings.TrimSpace(code[i][at:]), 60)})
	}
	return items, helper
}

// writeFinder returns, for a line index, where on that code line a raw
// write starts, or -1.
func writeFinder(lang string, code []string) func(int) int {
	idx := func(re *regexp.Regexp, s string) int {
		if m := re.FindStringIndex(s); m != nil {
			return m[0]
		}
		return -1
	}
	switch lang {
	case "go":
		aliases := []string{"os", "ioutil"}
		for _, l := range code {
			if m := goOSImport.FindStringSubmatch(l); m != nil && m[1] != "_" && m[1] != "." {
				aliases = append(aliases, regexp.QuoteMeta(m[1]))
			}
		}
		who := `\b(?:` + strings.Join(aliases, "|") + `)\.`
		write := regexp.MustCompile(who + `(?:WriteFile|Create|Rename|Remove|RemoveAll|Truncate)\b`)
		open := regexp.MustCompile(who + `OpenFile\(`)
		return func(i int) int {
			if at := idx(write, code[i]); at >= 0 {
				return at
			}
			at := idx(open, code[i])
			if at < 0 {
				return -1
			}
			if goWriteFlag.MatchString(strings.Join(code[i:min(i+3, len(code))], " ")) || goWriteFlag.MatchString(enclosingFunc(code, i)) {
				return at
			}
			return -1
		}
	case "js":
		calls := jsWriteCalls(code)
		return func(i int) int {
			if calls == nil {
				return -1
			}
			return idx(calls, code[i])
		}
	case "py":
		return func(i int) int {
			if at := idx(pyWrite, code[i]); at >= 0 {
				return at
			}
			return pyOpenWrite(code[i])
		}
	case "rs":
		return func(i int) int {
			if at := idx(rsWrite, code[i]); at >= 0 {
				return at
			}
			if at := idx(rsOpen, code[i]); at >= 0 && rsOpenWrite.MatchString(strings.Join(code[i:min(i+4, len(code))], " ")) {
				return at
			}
			return -1
		}
	}
	return func(int) int { return -1 }
}

// enclosingFunc is the Go function around line i: from the line that opens
// it to the next one that opens another.
func enclosingFunc(code []string, i int) string {
	from, to := i, i
	for from > 0 && !strings.HasPrefix(code[from], "func ") {
		from--
	}
	for to+1 < len(code) && !strings.HasPrefix(code[to+1], "func ") {
		to++
	}
	return strings.Join(code[from:to+1], "\n")
}

// pyOpenWrite finds an open() that writes: the builtin (or io/codecs.open)
// with a mode, as its second positional argument or mode=, that writes; a
// method x.open (pathlib) with such a mode as its first. -1 otherwise.
func pyOpenWrite(code string) int {
	for _, m := range pyOpen.FindAllStringSubmatchIndex(code, -1) {
		if inString(code[:m[0]]) {
			continue
		}
		args := splitArgs(paren(code[m[1]:]))
		recv := code[m[2]:m[3]]
		pos := 1
		if recv == "." {
			pos = 0
		}
		mode := ""
		n := 0
		for _, a := range args {
			a = strings.TrimSpace(a)
			if k, v, ok := strings.Cut(a, "="); ok && isIdent(strings.TrimSpace(k)) {
				if strings.TrimSpace(k) == "mode" {
					mode = strings.TrimSpace(v)
				}
				continue
			}
			if n == pos {
				mode = a
			}
			n++
		}
		if writeMode(mode) {
			return m[0]
		}
	}
	return -1
}

// writeMode reports a string literal mode that writes, appends or creates.
func writeMode(lit string) bool {
	if len(lit) < 2 || (lit[0] != '"' && lit[0] != '\'') || lit[len(lit)-1] != lit[0] {
		return false
	}
	return strings.ContainsAny(lit[1:len(lit)-1], "wax+")
}

// paren is the text up to the parenthesis that closes the one before s.
func paren(s string) string { arg, _ := parenArg(s); return arg }

// splitArgs splits an argument list at its top-level commas, outside
// strings and brackets.
func splitArgs(s string) []string {
	var out []string
	depth, from := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
		case c == ',' && depth == 0:
			out = append(out, s[from:i])
			from = i + 1
		}
	}
	return append(out, s[from:])
}

func writeLang(file string) string {
	switch {
	case path.Ext(file) == ".go":
		return "go"
	case isJS(file):
		return "js"
	case path.Ext(file) == ".py":
		return "py"
	case path.Ext(file) == ".rs":
		return "rs"
	}
	return ""
}
