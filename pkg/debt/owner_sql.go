package debt

import (
	"regexp"
	"slices"
	"strings"
)

// sqlToken splits a statement: comments, strings, quoted names, words (a
// format verb or placeholder stands for a name) and single characters.
var sqlToken = regexp.MustCompile(`(?s)--[^\n]*|/\*.*?\*/|'(?:[^']|'')*'|"(?:[^"]|"")*"|%[sqv]|%\[\d+\][sqv]|[$:@]?\w+|\S`)

func sqlTokens(sql string) []string {
	var out []string
	for _, t := range sqlToken.FindAllString(sql, -1) {
		switch {
		case strings.HasPrefix(t, "--"), strings.HasPrefix(t, "/*"):
			continue
		case t[0] == '\'':
			t = "''"
		case t[0] == '"' && len(t) > 1:
			t = strings.ReplaceAll(t[1:len(t)-1], `""`, `"`)
		}
		out = append(out, t)
	}
	return out
}

// updatedColumns are the declared table.column names that an UPDATE, or an
// INSERT's DO UPDATE, assigns anywhere in the text: in a later statement or
// a WITH query too.
func updatedColumns(sql string, columns []string) []string {
	if len(columns) == 0 {
		return nil
	}
	t := sqlTokens(sql)
	is := func(i int, word string) bool { return i >= 0 && i < len(t) && strings.EqualFold(t[i], word) }
	name := func(i int) (table string, next int) { // schema.table; a missing schema is a value joined in
		for i < len(t) {
			if t[i] == "." {
				i++
				continue
			}
			table = t[i]
			if i++; i >= len(t) || t[i] != "." {
				break
			}
		}
		return table, i
	}
	var out []string
	found := func(table string, set int) {
		for _, column := range assigned(t, set) {
			for _, c := range columns {
				want, col, _ := strings.Cut(c, ".")
				if strings.EqualFold(want, table) && strings.EqualFold(col, column) && !slices.Contains(out, c) {
					out = append(out, c)
				}
			}
		}
	}
	inserted := ""
	for i := range t {
		switch {
		case is(i, "into") && is(i-1, "insert"):
			inserted, _ = name(i + 1)
		case is(i, "update") && is(i-1, "do") && is(i+1, "set"):
			found(inserted, i+2)
		case is(i, "update"):
			at := i + 1
			if is(at, "only") {
				at++
			}
			table, next := name(at)
			for k := next; k < min(next+3, len(t)); k++ { // * AS alias
				if is(k, "set") {
					found(table, k+1)
					break
				}
			}
		}
	}
	return out
}

// assigned are the targets of the SET list that starts at from.
func assigned(t []string, from int) []string {
	var out []string
	depth, target := 0, true
	for i := from; i < len(t); i++ {
		word := strings.ToLower(t[i])
		switch {
		case word == ")" && depth == 0, word == ";",
			depth == 0 && (word == "where" || word == "returning"),
			depth == 0 && word == "from" && strings.ToLower(t[i-1]) != "distinct":
			return out
		case target && word == "(": // (a, b) = …
			for i++; i < len(t) && t[i] != ")"; i++ {
				if t[i] != "," {
					out = append(out, t[i])
				}
			}
			target = false
		case target:
			for i+2 < len(t) && t[i+1] == "." { // alias.column
				i += 2
			}
			out = append(out, t[i])
			target = false
		case word == "(":
			depth++
		case word == ")":
			depth--
		case word == "," && depth == 0:
			target = true
		}
	}
	return out
}
