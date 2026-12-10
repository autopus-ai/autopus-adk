package debt

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A call that is an operand of a SQL string concatenation, or an argument
// after a raw string that spans lines, is a call. A name that appears only
// inside the raw string's text is not (positive control): it is still
// reported.
func TestOrphans_CallsBesideMultilineRawStrings(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "store/runs.go", "package store\n\n"+
		"func finishRun() string {\n\treturn `\n\t\tUPDATE runs\n"+
		"\t\tSET status = $5, `+terminalSet(\"run.\", \"$6\")+`\n"+
		"\t\tWHERE deadSQLFragment = 1`\n}\n\n"+
		"func listHolds(db DB, ws string) {\n\tdb.Query(`SELECT id\n\t\tFROM holds WHERE reason = ANY($2)\n"+
		"\t)`, ws, approvalHolds())\n}\n\n"+
		"func terminalSet(ref, p string) string { return ref + p }\n\n"+
		"func approvalHolds() []string { return nil }\n\n"+
		"func deadSQLFragment() string { return \"\" }\n\n"+
		"type DB interface{ Query(string, ...any) }\n\n"+
		"func init() { _ = finishRun(); listHolds(nil, \"\") }\n")
	write(t, root, "web/src/sql.ts", "export function rowSql(id: string) {\n  return `SELECT ${columnList()}\n"+
		"    FROM rows WHERE deadTemplateWord = ${id}`\n}\n\nexport function columnList() { return 'id' }\n\n"+
		"export function deadTemplateWord() {}\n\nexport function usedAfterRegex() {}\n\n"+
		"export function strip(s: string) {\n  return s.replace(/`/g, \"\").replace(/[/`]/g, '').replace(/`/g, '')\n}\n\n"+
		"usedAfterRegex(); strip(columnList())\n")
	write(t, root, "web/src/page.ts", "import { rowSql } from './sql'\n\nrowSql('1')\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		got = append(got, strings.SplitN(it.Text, ":", 2)[0])
	}
	assert.ElementsMatch(t, []string{"uncalled-code deadSQLFragment", "uncalled-code deadTemplateWord"}, got)
}
