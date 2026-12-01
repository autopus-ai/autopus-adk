package debt

import (
	"regexp"
	"strings"
)

// jsFSModule is node's fs modules and fs-extra, as an import names them.
const jsFSModule = `['"](?:node:)?fs(?:/promises)?['"]|['"]fs-extra['"]`

var (
	jsDefaultImport = regexp.MustCompile(`import\s+(?:\*\s+as\s+)?([A-Za-z_$][\w$]*)\s+from\s*(?:` + jsFSModule + `)`)
	jsRequireAlias  = regexp.MustCompile(`(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*require\(\s*(?:` + jsFSModule + `)\s*\)`)
	jsNamedImport   = regexp.MustCompile(`(?s)import\s*\{([^}]*)\}\s*from\s*(?:` + jsFSModule + `)`)
	jsNamedRequire  = regexp.MustCompile(`(?s)(?:const|let|var)\s*\{([^}]*)\}\s*=\s*require\(\s*(?:` + jsFSModule + `)\s*\)`)
)

// jsWriters are the functions of node's fs modules and fs-extra that write,
// rename or remove.
var jsWriters = strings.Fields("writeFile writeFileSync appendFile appendFileSync rm rmSync rmdir rmdirSync unlink unlinkSync " +
	"rename renameSync createWriteStream truncate truncateSync copyFile copyFileSync cp cpSync outputFile outputFileSync " +
	"outputJson outputJsonSync outputJSON writeJson writeJsonSync writeJSON remove removeSync move moveSync emptyDir emptyDirSync")

// jsWriteCalls matches the writing calls of a file's fs imports: through a
// module alias (fs.writeFile, pfs.writeFile, nodeFs.promises.rm) or a name
// imported or destructured from the module (writeFile, put for
// writeFileSync as put). Nil when the file imports no fs module.
func jsWriteCalls(code []string) *regexp.Regexp {
	text := strings.Join(code, "\n")
	writers := map[string]bool{}
	for _, w := range jsWriters {
		writers[w] = true
	}
	var aliases, names []string
	for _, re := range []*regexp.Regexp{jsDefaultImport, jsRequireAlias} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			aliases = append(aliases, regexp.QuoteMeta(m[1]))
		}
	}
	for _, re := range []*regexp.Regexp{jsNamedImport, jsNamedRequire} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			for _, part := range strings.Split(m[1], ",") {
				src, local := part, part
				if a, b, ok := strings.Cut(part, " as "); ok {
					src, local = a, b
				} else if a, b, ok := strings.Cut(part, ":"); ok {
					src, local = a, b
				}
				src, local = strings.TrimSpace(src), strings.TrimSpace(local)
				switch {
				case src == "promises" && isIdent(local):
					aliases = append(aliases, regexp.QuoteMeta(local))
				case writers[src] && isIdent(local):
					names = append(names, regexp.QuoteMeta(local))
				}
			}
		}
	}
	if len(aliases)+len(names) == 0 {
		return nil
	}
	var alts []string
	if len(aliases) > 0 {
		alts = append(alts, `\b(?:`+strings.Join(aliases, "|")+`)(?:\.promises)?\.(?:`+strings.Join(jsWriters, "|")+`)\(`)
	}
	if len(names) > 0 {
		alts = append(alts, `(?:^|[^\w.$])(?:`+strings.Join(names, "|")+`)\(`)
	}
	return regexp.MustCompile(strings.Join(alts, "|"))
}

// writeItems are the raw writes of a project that declares a safe write
// helper, outside the helper's own files and the configured helper paths,
// and one item per file that declares itself a helper; no raw-write items
// when no helper is declared (the checklist still asks for one).
func writeItems(files []string, entries map[string]*fileEntry, helpers []string) []Item {
	declared := len(helpers) > 0
	var out []Item
	for _, f := range files {
		h := entries[f].Helper
		if h == nil {
			continue
		}
		text := "declares " + f + " a safe write helper: " + h.Reason
		if h.Reason == "" {
			text = "declares nothing without a reason: `" + SafeHelperMark + " <why this file may write raw>`"
		}
		declared = declared || h.Reason != ""
		out = append(out, Item{Kind: KindSafeHelper, Key: string(KindSafeHelper) + "\x00" + f, File: f, Line: h.Line, Lines: 1, Text: text})
	}
	if !declared {
		return out
	}
	for _, f := range files {
		e := entries[f]
		if e.Helper != nil && e.Helper.Reason != "" || underAny(f, helpers) {
			continue
		}
		for _, it := range e.Writes {
			it.Text += "; use " + helperNames(helpers, files, entries)
			out = append(out, it)
		}
	}
	return out
}

func underAny(f string, paths []string) bool {
	for _, p := range paths {
		p = strings.TrimSuffix(p, "/")
		if p != "" && (f == p || strings.HasPrefix(f, p+"/")) {
			return true
		}
	}
	return false
}

// helperNames names the safe write helpers for a message: the configured
// ones, else the files that declare themselves helpers.
func helperNames(helpers, files []string, entries map[string]*fileEntry) string {
	if len(helpers) > 0 {
		return strings.Join(helpers, " or ")
	}
	var marked []string
	for _, f := range files {
		if h := entries[f].Helper; h != nil && h.Reason != "" && len(marked) < 3 {
			marked = append(marked, f)
		}
	}
	return "the safe write helper (" + strings.Join(marked, ", ") + ")"
}
