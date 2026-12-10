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

// A template nested inside a template's ${...} (two levels deep, or across
// lines), and a JSX closing tag before a template, keep the scan in step:
// the code after them is code. Each file's dead* name, mentioned only in
// a string, is still reported (positive control).
func TestOrphans_NestedTemplatesAndJSX(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "web/src/rows.mjs", "export function deadTool() {}\nexport function q(v) { return v }\n"+
		"export function rows(work) {\n  return [\n    [\"a\", `sh -c ${q(`cd ${q(`${work}/lib`)} && commit`)}`, \"ok\"],\n  ]\n}\n"+
		"export function rowsHelper() { return 1 }\nexport const rowsUsage = `run deadTool() by hand`\n"+
		"export function rowsMain() { return rowsHelper() + rows(\"w\").length + rowsUsage.length }\nrowsMain()\n")
	write(t, root, "web/src/card.mjs", "export function deadStyle() {}\nexport function card(p) {\n  return `\n    color: red;\n"+
		"    ${p.on ? `\n      border: 1px;\n    ` : ''}\n  `\n}\nexport function cardHelper() { return 1 }\n"+
		"export const cardUsage = `see deadStyle`\nexport function cardMain() { return cardHelper() + card({}).length + cardUsage.length }\ncardMain()\n")
	write(t, root, "web/src/pager.tsx", "export function deadLabel() {}\nexport function Pager({ n, total }: P) {\n"+
		"  return <p><span>{n}</span><span>{`${n}/${total}`}</span></p>\n}\nexport function pagerHelper() { return 1 }\n"+
		"export const pagerUsage = `see deadLabel`\nexport function pagerMain() { return pagerHelper() + pagerUsage.length + String(Pager) }\npagerMain()\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		got = append(got, strings.SplitN(it.Text, ":", 2)[0])
	}
	assert.ElementsMatch(t, []string{"uncalled-code deadTool", "uncalled-code deadStyle", "uncalled-code deadLabel"}, got)
}

// The scan state after a line that nests templates three deep is back in
// code, and the identifiers it reports are the interpolations' code only.
func TestIdentifiers_NestedTemplateState(t *testing.T) {
	st := scanState{tmpl: true}
	var ids []string
	identifiers("  [\"a\", `sh -c ${q(`cd ${q(`${work}/lib`)} && commit`)}`, ok],", &st, func(id string) { ids = append(ids, id) })
	assert.Equal(t, []string{"q", "q", "work", "ok"}, ids)
	assert.False(t, st.raw)
	assert.Empty(t, st.interp)
}
