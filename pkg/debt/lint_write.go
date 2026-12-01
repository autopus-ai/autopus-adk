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

// SafeHelperMark declares a safe write helper: a comment carrying it marks
// its file as the helper's implementation, where raw writes belong.
const SafeHelperMark = "autopus:safe-write-helper"

var allowWrite = regexp.MustCompile(`autopus:allow\s+unsafe-write\s+\S`)

// allowed reports a line, or the line above it, whose comment allows a raw
// write with a reason.
func allowed(file string, lines []string, i int, opens []string) bool {
	for _, j := range []int{i, i - 1} {
		if j < 0 {
			continue
		}
		if loc := allowWrite.FindStringIndex(lines[j]); loc != nil && inComment(file, lines[j], loc[0], opens) {
			return true
		}
	}
	return false
}

// rawWrites are the raw file-writing calls of each language.
var rawWrites = map[string]*regexp.Regexp{
	"go": regexp.MustCompile(`\b(?:os\.(?:WriteFile|Create|Rename|Remove|RemoveAll|Truncate)|ioutil\.WriteFile)\(`),
	"js": regexp.MustCompile(`\b(?:fs|fsp|fsPromises|promises)\.(?:writeFile|writeFileSync|appendFile|appendFileSync|rm|rmSync|rmdir|rmdirSync|unlink|unlinkSync|rename|renameSync|createWriteStream|truncate|truncateSync)\(`),
	"py": regexp.MustCompile(`\bopen\([^)]*,\s*(?:mode\s*=\s*)?['"][^'"]*[wax+]|\bshutil\.(?:rmtree|move)\(|\bos\.(?:remove|unlink|rename|replace|rmdir|removedirs)\(|\.(?:write_text|write_bytes|unlink|rmdir)\(`),
	"rs": regexp.MustCompile(`\bfs::(?:write|remove_file|remove_dir|remove_dir_all|rename)\(|\bFile::create\(|\bOpenOptions::new\(\)`),
}

// goOpenWrite is os.OpenFile with a flag that writes.
var goOpenWrite = regexp.MustCompile(`\bos\.OpenFile\(`)
var goWriteFlag = regexp.MustCompile(`O_WRONLY|O_RDWR|O_CREATE|O_APPEND|O_TRUNC`)

// jsNamed is a named import of a writing function from node's fs modules.
var jsNamed = regexp.MustCompile(`import\s*\{([^}]*)\}\s*from\s*['"](?:node:)?fs(?:/promises)?['"]`)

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

// unsafeWrites are a product file's raw writes, without the ones a comment
// allows. helper reports a file that declares itself a safe write helper.
func unsafeWrites(file string, lines []string) (items []Item, helper bool) {
	lang := writeLang(file)
	if lang == "" {
		return nil, false
	}
	re := rawWrites[lang]
	var named *regexp.Regexp
	if lang == "js" {
		named = jsNamedCalls(lines)
	}
	opens := openers(file)
	for i, l := range lines {
		if at := strings.Index(l, SafeHelperMark); at >= 0 && inComment(file, l, at, opens) {
			helper = true
		}
		code := codePart(l, opens)
		if code == "" || named == nil && !mayWrite(code) {
			continue
		}
		hit := re.FindStringIndex(code)
		if hit == nil && named != nil {
			hit = named.FindStringIndex(code)
		}
		if hit == nil && lang == "go" {
			if m := goOpenWrite.FindStringIndex(code); m != nil && goWriteFlag.MatchString(strings.Join(lines[i:min(i+3, len(lines))], " ")) {
				hit = m
			}
		}
		if hit == nil || inString(code[:hit[0]]) {
			continue
		}
		if allowed(file, lines, i, opens) {
			continue
		}
		norm := strings.Join(strings.Fields(code), " ")
		items = append(items, Item{Kind: KindUnsafeWrite, Key: string(KindUnsafeWrite) + "\x00" + file + "\x00" + digest(norm),
			File: file, Line: i + 1, Lines: 1, Text: truncate(strings.TrimSpace(code[hit[0]:]), 60)})
	}
	return items, helper
}

// mayWrite is a cheap test before the patterns run.
func mayWrite(code string) bool {
	return containsAny(code, "os.", "ioutil.", "fs", "open(", "shutil.", ".write_", ".unlink(", ".rmdir(", "File::", "OpenOptions",
		"writeFile", "appendFile", "unlink", "rename", "rmSync", "rm(", "createWriteStream", "truncate")
}

// jsNamedCalls matches calls of the writing functions a file imports by name
// from node's fs modules.
func jsNamedCalls(lines []string) *regexp.Regexp {
	var names []string
	for _, l := range lines {
		m := jsNamed.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		for _, part := range strings.Split(m[1], ",") {
			f := strings.Fields(part)
			if len(f) == 0 {
				continue
			}
			local := f[len(f)-1]
			if writingFS[f[0]] && isIdent(local) {
				names = append(names, regexp.QuoteMeta(local))
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	return regexp.MustCompile(`(?:^|[^\w.$])(?:` + strings.Join(names, "|") + `)\(`)
}

var writingFS = map[string]bool{"writeFile": true, "writeFileSync": true, "appendFile": true, "appendFileSync": true, "rm": true,
	"rmSync": true, "rmdir": true, "rmdirSync": true, "unlink": true, "unlinkSync": true, "rename": true, "renameSync": true,
	"createWriteStream": true, "truncate": true, "truncateSync": true}

// writeItems are the raw writes of a project that declares a safe write
// helper, outside the helper's own files and the configured helper paths;
// nothing when no helper is declared (the checklist still asks for one).
func writeItems(files []string, entries map[string]*fileEntry, helpers []string) []Item {
	declared := len(helpers) > 0
	for _, f := range files {
		declared = declared || entries[f].SafeHelper
	}
	if !declared {
		return nil
	}
	var out []Item
	for _, f := range files {
		e := entries[f]
		if e.SafeHelper || underAny(f, helpers) {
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
		if entries[f].SafeHelper && len(marked) < 3 {
			marked = append(marked, f)
		}
	}
	return "the safe write helper (" + strings.Join(marked, ", ") + ")"
}
