package projctx

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// flagUse gathers the CI invocations that pass one flag value.
type flagUse struct {
	value string
	at    []string
}

// detectGoTestFlags compares the flags CI passes to `go test` with what
// the local verification passes: build tags, -race, -timeout, -p, -short
// and -run/-skip splits.
func detectGoTestFlags(r *Repo) []Fact {
	runs := goTestRuns(r.cmds)
	if len(runs) == 0 {
		return nil
	}
	_, local := localGoTest(r)
	localCmd := "`auto verify` (`go test -json <changed packages>`)"
	uses := map[string]*flagUse{}
	add := func(key, value string, c Command) {
		u := uses[key]
		if u == nil {
			u = &flagUse{value: value}
			uses[key] = u
		}
		if ev := c.Evidence(); len(u.at) < 3 && !slices.Contains(u.at, ev) {
			u.at = append(u.at, ev)
		}
	}
	for _, run := range runs {
		for flag, val := range run.Flags {
			switch flag {
			case "tags":
				for _, tag := range strings.FieldsFunc(val, func(c rune) bool { return c == ',' || c == ' ' }) {
					if !strings.Contains(local["tags"], tag) {
						add("tags:"+tag, tag, run.Cmd)
					}
				}
			case "race", "short":
				if val == "true" && local[flag] == "" {
					add(flag, val, run.Cmd)
				}
			case "timeout":
				if d, err := time.ParseDuration(val); err == nil && d > goDefaultTimeout && local["timeout"] == "" {
					add("timeout", val, run.Cmd)
					if old, _ := time.ParseDuration(uses["timeout"].value); d > old {
						uses["timeout"].value = val // the claim names the longest
					}
				}
			case "p":
				add("p:"+val, val, run.Cmd)
			case "run", "skip":
				add("split", "-"+flag+" "+val, run.Cmd)
			}
		}
	}
	keys := make([]string, 0, len(uses))
	for k := range uses {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []Fact
	for _, k := range keys {
		u := uses[k]
		if f, ok := goTestFact(r, k, u, localCmd); ok {
			out = append(out, f)
		}
	}
	return out
}

func goTestFact(r *Repo, key string, u *flagUse, localCmd string) (Fact, bool) {
	kind, _, _ := strings.Cut(key, ":")
	f := Fact{ID: Slug("ci-go-test", key), Evidence: u.at}
	switch kind {
	case "tags":
		files := r.filesWithTag(u.value)
		if len(files) == 0 {
			return f, false // the tag selects nothing
		}
		f.Claim = fmt.Sprintf("CI runs `go test -tags %s`; %s passes no such tag, so the %d file(s) built only with it (%s) run only in CI — "+
			"run `go test -tags %s` on their packages when you change them.", u.value, localCmd, len(files), pkgList(files), u.value)
		f.Evidence = append(f.Evidence, files[0].Loc.String())
	case "race":
		f.Claim = fmt.Sprintf("CI runs `go test -race`; %s does not, so a data race fails only in CI — add -race when you touch concurrent code.", localCmd)
	case "short":
		n := len(r.Grep(r.TestFiles(), regexp.MustCompile(`testing\.Short\(\)`)))
		f.Claim = fmt.Sprintf("CI runs `go test -short`, so the %d test(s) guarded by testing.Short() are skipped in CI and only run locally.", n)
	case "timeout":
		f.Claim = fmt.Sprintf("CI gives `go test -timeout %s`; a local run without -timeout stops each test binary at go's 10m default, "+
			"so a package that needs longer fails locally with a timeout that CI never shows — pass -timeout %s.", u.value, u.value)
	case "p":
		f.Claim = fmt.Sprintf("CI runs some tests with `go test -p %s` (at most %s package(s) at a time); those tests are not meant to run "+
			"in parallel with other packages — run them the same way.", u.value, u.value)
	case "split":
		if len(u.at) < 2 {
			return f, false // one filtered run is not a split
		}
		f.ID = "ci-go-test-split"
		f.Claim = "CI splits Go tests by name with -run/-skip across separate runs; a test named outside every pattern runs in none of them, " +
			"and moving a test may move it to another run."
	default:
		return f, false
	}
	return f, true
}

// pkgList names the packages of matches, at most three.
func pkgList(ms []LineMatch) string {
	var pkgs []string
	for _, m := range ms {
		if p := pkgDir(m.Loc.File); !slices.Contains(pkgs, p) {
			pkgs = append(pkgs, p)
		}
	}
	return strings.Join(limit(pkgs, 3), ", ")
}
