package projctx

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var testEnvRead = regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\("([A-Za-z_][A-Za-z0-9_]*)"\)`)

// skipNear is a skip call within a few lines of the read: the test skips
// without the variable rather than failing.
var skipNear = regexp.MustCompile(`\.Skip(?:f|Now)?\(`)

// TestEnvRead is one place test code reads an environment variable.
type TestEnvRead struct {
	Name  string
	Loc   Loc
	Skips bool
}

// testEnvReads finds the environment variables test code reads.
func (r *Repo) testEnvReads() []TestEnvRead {
	var out []TestEnvRead
	for _, m := range r.Grep(r.TestFiles(), testEnvRead) {
		text, _ := r.Read(m.Loc.File)
		lines := strings.Split(text, "\n")
		lo, hi := max(0, m.Loc.Line-1), min(len(lines), m.Loc.Line+5)
		out = append(out, TestEnvRead{Name: m.Groups[1], Loc: m.Loc, Skips: skipNear.MatchString(strings.Join(lines[lo:hi], "\n"))})
	}
	return out
}

// SkipEnvNames are the variables test code skips without, with the
// packages that do, for probe.
func SkipEnvNames(root string) map[string][]string {
	out := map[string][]string{}
	for _, rd := range LoadRepo(root).testEnvReads() {
		if !rd.Skips {
			continue
		}
		if p := pkgDir(rd.Loc.File); !slices.Contains(out[rd.Name], p) {
			out[rd.Name] = append(out[rd.Name], p)
		}
	}
	return out
}

// detectTestEnv finds variables CI sets that test code reads: without them
// locally those tests skip or behave differently.
func detectTestEnv(r *Repo) []Fact {
	set := map[string]EnvSet{}
	for _, e := range r.CI.Env {
		if _, ok := set[e.Name]; !ok {
			set[e.Name] = e
		}
	}
	reads := map[string][]TestEnvRead{}
	for _, rd := range r.testEnvReads() {
		if _, ok := set[rd.Name]; ok {
			reads[rd.Name] = append(reads[rd.Name], rd)
		}
	}
	names := make([]string, 0, len(reads))
	for n := range reads {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []Fact
	for _, name := range names {
		rds, ci := reads[name], set[name]
		var pkgs []string
		skips := false
		for _, rd := range rds {
			if p := pkgDir(rd.Loc.File); !slices.Contains(pkgs, p) {
				pkgs = append(pkgs, p)
			}
			skips = skips || rd.Skips
		}
		effect := "behave differently"
		if skips {
			effect = "skip (and `go test` still prints ok)"
		}
		claim := fmt.Sprintf("Tests in %s read %s, which CI sets; without it locally they %s.", strings.Join(limit(pkgs, 3), ", "), name, effect)
		ev := []string{rds[0].Loc.String(), ci.Loc.String()}
		if svc := r.jobServices(ci.Job); len(svc) > 0 {
			claim += " The CI job also starts " + strings.Join(svc, ", ") + " for them."
		}
		out = append(out, Fact{ID: Slug("ci-test-env", name), Claim: claim, Evidence: ev})
	}
	return out
}

// jobServices names the service containers a job starts.
func (r *Repo) jobServices(job string) []string {
	var out []string
	for _, s := range r.CI.Services {
		if job != "" && s.Job == job {
			out = append(out, strings.TrimSpace(s.Name+" ("+s.Image+")"))
		}
	}
	return out
}
