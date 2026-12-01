package debt

import (
	"regexp"
	"sort"
	"strings"
)

// tableOp is a table created, dropped or renamed by a file's SQL (a .sql
// migration, or SQL in a Go or TypeScript string), in file order.
type tableOp struct {
	Op        string // "create", "drop" or "rename"
	Name, To  string
	Line, End int
	Columns   []string // a created table's columns, sorted
	Types     []string // the column types that are not built in (an enum's name)
	States    bool     // its text names a pending state and a decided one
}

var (
	createTableRe = regexp.MustCompile(`(?i)\bCREATE\s+((?:GLOBAL\s+|LOCAL\s+)?TEMP(?:ORARY)?\s+)?(?:UNLOGGED\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([\w."]+)\s*\(`)
	// downMarker and upMarker open the down and up sections of a single-file
	// migration (goose, dbmate, sql-migrate): the down section undoes the
	// up one and is not the schema.
	downMarker    = regexp.MustCompile(`(?im)^\s*--\s*(?:\+goose\s+down|migrate:down|\+migrate\s+down)\b.*$`)
	upMarker      = regexp.MustCompile(`(?im)^\s*--\s*(?:\+goose\s+up|migrate:up|\+migrate\s+up)\b.*$`)
	dropTableRe   = regexp.MustCompile(`(?i)\bDROP\s+TABLE\s+(?:IF\s+EXISTS\s+)?([\w."]+(?:\s*,\s*[\w."]+)*)`)
	renameTableRe = regexp.MustCompile(`(?i)\bALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?(?:ONLY\s+)?([\w."]+)\s+RENAME\s+TO\s+([\w."]+)`)
	enumRe        = regexp.MustCompile(`(?is)\bCREATE\s+TYPE\s+([\w."]+)\s+AS\s+ENUM\s*\(([^)]*)\)`)
	pendingRe     = regexp.MustCompile(`(?i)'pending[a-z_]*'|"pending[a-z_]*"`)
	decidedRe     = regexp.MustCompile(`(?i)'(approved|rejected|denied|declined)'|"(approved|rejected|denied|declined)"`)
)

// sqlKeywords start a table body entry that is not a column.
var sqlKeywords = map[string]bool{"constraint": true, "primary": true, "unique": true, "foreign": true, "check": true,
	"exclude": true, "like": true, "index": true, "key": true, "period": true}

// builtinTypes are SQL column types; any other type a column names may be
// an enum.
var builtinTypes = map[string]bool{"text": true, "varchar": true, "character": true, "char": true, "uuid": true, "integer": true,
	"int": true, "int4": true, "int8": true, "bigint": true, "smallint": true, "serial": true, "bigserial": true, "boolean": true,
	"bool": true, "timestamptz": true, "timestamp": true, "date": true, "time": true, "interval": true, "jsonb": true, "json": true,
	"numeric": true, "decimal": true, "real": true, "double": true, "float": true, "bytea": true, "inet": true, "citext": true,
	"tsvector": true, "vector": true, "money": true, "blob": true, "datetime": true, "string": true}

func tableName(raw string) string {
	raw = strings.ReplaceAll(raw, `"`, "")
	if i := strings.LastIndex(raw, "."); i >= 0 {
		raw = raw[i+1:]
	}
	return strings.ToLower(raw)
}

// sqlOps are the table operations in a file's text and the enum types whose
// values name a pending and a decided state.
func sqlOps(text string) (ops []tableOp, approvalEnums []string) {
	enums := containsAny(text, "ENUM", "enum", "Enum")
	if !mentionsDDL(text) || !enums && !containsAny(text, "TABLE", "table", "Table") {
		return nil, nil
	}
	text = withoutDown(text)
	lineAt := newLineIndex(text)
	for _, m := range enumRe.FindAllStringSubmatch(text, -1) {
		if pendingRe.MatchString(m[2]) && decidedRe.MatchString(m[2]) {
			approvalEnums = append(approvalEnums, tableName(m[1]))
		}
	}
	for _, m := range createTableRe.FindAllStringSubmatchIndex(text, -1) {
		body, end := parenBody(text, m[1])
		if m[2] >= 0 {
			continue // a temporary table lives for one session: not the schema
		}
		op := tableOp{Op: "create", Name: tableName(text[m[4]:m[5]]), Line: lineAt(m[0]), End: lineAt(end)}
		cols, types := map[string]bool{}, map[string]bool{}
		for _, part := range splitTop(body) {
			f := strings.Fields(strings.ReplaceAll(part, `"`, ""))
			if len(f) == 0 || sqlKeywords[strings.ToLower(f[0])] || !isIdent(f[0]) {
				continue
			}
			cols[strings.ToLower(f[0])] = true
			if len(f) > 1 {
				ty := tableName(strings.TrimRight(strings.SplitN(f[1], "(", 2)[0], "[],"))
				if !builtinTypes[ty] {
					types[ty] = true
				}
			}
		}
		op.Columns, op.Types = sortedKeys(cols), sortedKeys(types)
		op.States = pendingRe.MatchString(body) && decidedRe.MatchString(body)
		ops = append(ops, op)
	}
	for _, m := range dropTableRe.FindAllStringSubmatchIndex(text, -1) {
		for _, n := range strings.Split(text[m[2]:m[3]], ",") {
			ops = append(ops, tableOp{Op: "drop", Name: tableName(strings.TrimSpace(n)), Line: lineAt(m[0])})
		}
	}
	for _, m := range renameTableRe.FindAllStringSubmatchIndex(text, -1) {
		ops = append(ops, tableOp{Op: "rename", Name: tableName(text[m[2]:m[3]]), To: tableName(text[m[4]:m[5]]), Line: lineAt(m[0])})
	}
	sort.SliceStable(ops, func(a, b int) bool { return ops[a].Line < ops[b].Line })
	return ops, approvalEnums
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// parenBody is the text from start to its matching close parenthesis
// (start is just past the open one), and where that is.
func parenBody(text string, start int) (string, int) {
	depth := 1
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return text[start:i], i
			}
		case '`':
			return text[start:i], i // a Go raw string ended first: malformed
		}
	}
	return text[start:], len(text) - 1
}

// splitTop splits a table body at its top-level commas.
func splitTop(body string) []string {
	var out []string
	depth, from := 0, 0
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, body[from:i])
				from = i + 1
			}
		}
	}
	return append(out, body[from:])
}

// newLineIndex maps a byte offset of text to its 1-based line.
func newLineIndex(text string) func(int) int {
	var starts []int
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i)
		}
	}
	return func(off int) int { return sort.SearchInts(starts, off) + 1 }
}

// liveTable is a table the migrations leave in place: where it was created,
// the name it was created with (its identity through renames), and the
// statement that last named it (a rename in a later migration).
type liveTable struct {
	File   string
	Origin string
	AtFile string
	AtLine int
	tableOp
}

// liveTables replays every file's table operations in path order (the order
// migrations run by their names) and returns the tables left.
func liveTables(files []string, entries map[string]*fileEntry) (map[string]liveTable, map[string]bool) {
	live := map[string]liveTable{}
	enums := map[string]bool{}
	for _, f := range files {
		e := entries[f]
		for _, n := range e.Enums {
			enums[n] = true
		}
		for _, op := range e.Tables {
			switch op.Op {
			case "create":
				if _, had := live[op.Name]; !had {
					live[op.Name] = liveTable{File: f, Origin: op.Name, AtFile: f, AtLine: op.Line, tableOp: op}
				}
			case "drop":
				delete(live, op.Name)
			case "rename":
				if t, had := live[op.Name]; had {
					delete(live, op.Name)
					t.Name, t.AtFile, t.AtLine = op.To, f, op.Line
					live[op.To] = t
				}
			}
		}
	}
	return live, enums
}

// withoutDown blanks the down sections of a single-file migration, keeping
// every newline so lines keep their numbers.
func withoutDown(text string) string {
	downs := downMarker.FindAllStringIndex(text, -1)
	if len(downs) == 0 {
		return text
	}
	b := []byte(text)
	for _, d := range downs {
		end := len(text)
		if u := upMarker.FindStringIndex(text[d[1]:]); u != nil {
			end = d[1] + u[0]
		}
		for i := d[1]; i < end; i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}

// mentionsDDL is a cheap test for text that may create, drop or rename a
// table or create a type, in either case, before any pattern runs.
func mentionsDDL(text string) bool {
	return containsAny(text, "CREATE", "create", "Create", "DROP", "drop", "ALTER", "alter")
}

func containsAny(text string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}
