package projctx

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	sqlMockModules = []string{"github.com/pashagolub/pgxmock", "github.com/DATA-DOG/go-sqlmock"}
	sqlExpect      = regexp.MustCompile(`\.Expect(?:Query|Exec|Prepare)\(`)
	sqlEqualMatch  = regexp.MustCompile(`QueryMatcherEqual`)
)

// detectSQLMocks finds unit tests that pin SQL text with a mock driver:
// changing a query's text breaks them even when the SQL means the same.
func detectSQLMocks(r *Repo) []Fact {
	module := ""
	for _, m := range sqlMockModules {
		if strings.Contains(r.GoMod, m) {
			module = m
		}
	}
	if module == "" {
		return nil
	}
	hits := r.Grep(r.TestFiles(), sqlExpect)
	if len(hits) == 0 {
		return nil
	}
	var pkgs []string
	for _, h := range hits {
		if p := pkgDir(h.Loc.File); !slices.Contains(pkgs, p) {
			pkgs = append(pkgs, p)
		}
	}
	how := "as a regular expression"
	if len(r.Grep(r.TestFiles(), sqlEqualMatch)) > 0 {
		how = "literally"
	}
	return []Fact{{
		ID: "sql-mock-pins-text",
		Claim: fmt.Sprintf("Unit tests in %s match SQL text %s with %s; any change to a query's text breaks them even when "+
			"integration tests pass — run those packages' unit tests after every SQL change.", strings.Join(limit(pkgs, 4), ", "), how, module[strings.LastIndex(module, "/")+1:]),
		Evidence: []string{r.requiring(module), hits[0].Loc.String()},
	}}
}

var (
	goldenRef   = regexp.MustCompile(`(?i)golden`)
	updateFlag  = regexp.MustCompile(`flag\.Bool\("([A-Za-z0-9._-]*(?:update|golden|record|regen|write)[A-Za-z0-9._-]*)"`)
	updateEnv   = regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\("([A-Z0-9_]*(?:UPDATE|GOLDEN|RECORD|REGEN|WRITE)[A-Z0-9_]*)"\)`)
	templateRef = regexp.MustCompile(`(?i)templates?/|\.tmpl\b|text/template|html/template`)
	// envConst is a constant naming a record switch, read by a shared golden
	// helper as os.Getenv(<const>) rather than as a literal.
	envConst = regexp.MustCompile(`^\s*(?:const\s+)?([A-Za-z_]\w*)\s*=\s*"([A-Z0-9_]*(?:UPDATE|GOLDEN|RECORD|REGEN|WRITE)[A-Z0-9_]*)"`)
)

// goldenHelpers maps the import path of each non-test package that owns a
// golden record switch to that switch: tests importing it record with the
// helper's variable, whatever older per-test switch they also keep.
func (r *Repo) goldenHelpers() map[string]string {
	helpers := map[string]string{}
	for _, f := range r.GoFiles {
		if strings.HasSuffix(f, "_test.go") || len(r.Grep([]string{f}, goldenRef)) == 0 {
			continue
		}
		env := ""
		if m := r.Grep([]string{f}, updateEnv); len(m) > 0 {
			env = m[0].Groups[1]
		}
		for _, c := range r.Grep([]string{f}, envConst) {
			read := regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\(` + regexp.QuoteMeta(c.Groups[1]) + `\)`)
			if env == "" && len(r.Grep([]string{f}, read)) > 0 {
				env = c.Groups[2]
			}
		}
		if ip := r.importPath(path.Dir(f)); env != "" && ip != "" {
			helpers[ip] = env
		}
	}
	return helpers
}

// importPath is the Go import path of the package in dir, or "" when no
// module of the repository contains it.
func (r *Repo) importPath(dir string) string {
	best, depth := "", -1
	for modDir, mod := range r.Modules {
		rel, d := "", 0
		switch {
		case modDir == ".":
			rel = dir
		case dir == modDir:
			rel, d = ".", len(modDir)
		case strings.HasPrefix(dir, modDir+"/"):
			rel, d = strings.TrimPrefix(dir, modDir+"/"), len(modDir)
		default:
			continue
		}
		if d > depth {
			best, depth = path.Join(mod, rel), d
		}
	}
	return best
}

// detectGoldens finds golden-file tests with a re-record switch: a change
// to their inputs fails them until the goldens are re-recorded.
func detectGoldens(r *Repo) []Fact {
	byPkg := map[string][]string{}
	var order []string
	for _, f := range r.TestFiles() {
		p := pkgDir(f)
		if _, ok := byPkg[p]; !ok {
			order = append(order, p)
		}
		byPkg[p] = append(byPkg[p], f)
	}
	var out []Fact
	helpers := r.goldenHelpers()
	for _, p := range order {
		files := byPkg[p]
		golden := r.Grep(files, goldenRef)
		if len(golden) == 0 {
			continue
		}
		var sw string
		var at Loc
		tags := r.buildTags(golden[0].Loc.File)
		if env, m := r.importedHelper(files, helpers); env != "" {
			sw, at = env+"=1 go test"+tags+" "+p, m.Loc
		} else if m := r.Grep(files, updateEnv); len(m) > 0 {
			sw, at = m[0].Groups[1]+"=1 go test"+tags+" "+p, m[0].Loc
		} else if m := r.Grep(files, updateFlag); len(m) > 0 {
			sw, at = "go test"+tags+" "+p+" -"+m[0].Groups[1], m[0].Loc
		} else {
			continue
		}
		inputs := "their inputs"
		if len(r.Grep(files, templateRef)) > 0 {
			inputs = "the templates they render"
		}
		out = append(out, Fact{
			ID: Slug("golden", p),
			Claim: fmt.Sprintf("Golden tests in %s compare output with recorded files; changing %s fails them until you re-record with `%s` "+
				"and review the diff.", p, inputs, sw),
			Evidence: []string{golden[0].Loc.String(), at.String()},
		})
	}
	return out
}

// importedHelper is the record switch of the first golden helper the files
// import, with the import line; "" when they import none.
func (r *Repo) importedHelper(files []string, helpers map[string]string) (string, LineMatch) {
	for _, ip := range slices.Sorted(maps.Keys(helpers)) {
		if m := r.Grep(files, regexp.MustCompile(`"`+regexp.QuoteMeta(ip)+`"`)); len(m) > 0 {
			return helpers[ip], m[0]
		}
	}
	return "", LineMatch{}
}

var buildIdent = regexp.MustCompile(`(!?)([A-Za-z_][A-Za-z0-9_.]*)`)

// buildTags is " -tags a,b" for the tags a file's //go:build line requires,
// so a command naming its package builds it; "" when it has none.
func (r *Repo) buildTags(file string) string {
	ms := r.Grep([]string{file}, buildLine)
	if len(ms) == 0 {
		return ""
	}
	var tags []string
	for _, id := range buildIdent.FindAllStringSubmatch(ms[0].Groups[1], -1) {
		if id[1] == "" && !slices.Contains(tags, id[2]) {
			tags = append(tags, id[2])
		}
	}
	if len(tags) == 0 {
		return ""
	}
	return " -tags " + strings.Join(tags, ",")
}

// requiring is the file:line of the go.mod that requires module.
func (r *Repo) requiring(module string) string {
	var mods []string
	for dir := range r.Modules {
		mods = append(mods, path.Join(dir, "go.mod"))
	}
	slices.Sort(mods)
	if ms := r.Grep(mods, regexp.MustCompile(regexp.QuoteMeta(module))); len(ms) > 0 {
		return ms[0].Loc.String()
	}
	return "go.mod (" + module + ")"
}
