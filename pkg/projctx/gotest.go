package projctx

import (
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// GoTestRun is one `go test` invocation and the flags that change which
// tests run or how.
type GoTestRun struct {
	Cmd   Command
	Flags map[string]string // -tags, -race, -p, -timeout, -run, -skip, -short
}

var goTestFlags = map[string]bool{"tags": true, "race": true, "p": true, "timeout": true, "run": true, "skip": true, "short": true, "list": true}

// boolFlags take no value.
var boolFlags = map[string]bool{"race": true, "short": true}

// goTestRuns finds `go test` (and `gotestsum -- …`) invocations in the
// commands.
func goTestRuns(cmds []Command) []GoTestRun {
	var out []GoTestRun
	for _, c := range cmds {
		words := shellWords(c.Text)
		for i := 0; i < len(words); i++ {
			var args []string
			switch {
			case words[i] == "go" && i+1 < len(words) && words[i+1] == "test":
				args = words[i+2:]
			case filepath.Base(words[i]) == "gotestsum":
				for j := i + 1; j < len(words) && !isOperator(words[j]); j++ {
					if words[j] == "--" {
						args = words[j+1:]
						break
					}
				}
				if args == nil {
					continue
				}
			default:
				continue
			}
			flags := parseGoTestFlags(args)
			if _, listing := flags["list"]; listing {
				continue // -list names tests, it runs none
			}
			out = append(out, GoTestRun{Cmd: c, Flags: flags})
		}
	}
	return out
}

func parseGoTestFlags(args []string) map[string]string {
	flags := map[string]string{}
	for i := 0; i < len(args) && !isOperator(args[i]); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "--" {
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		name = strings.TrimPrefix(name, "test.")
		if !goTestFlags[name] {
			continue
		}
		switch {
		case boolFlags[name]:
			if !hasVal {
				val = "true"
			}
		case !hasVal && i+1 < len(args) && !isOperator(args[i+1]):
			i++
			val = args[i]
		}
		flags[name] = val
	}
	return flags
}

// localFlags are what the local verification passes to `go test`, read
// from the plan `auto verify` runs for a change to every source file.
func (r *Repo) localFlags() map[string]string {
	for _, step := range r.localPlan() {
		if step.GoTestJSON && !step.CoveredLater {
			return parseGoTestFlags(step.Argv[2:])
		}
	}
	return map[string]string{}
}

// localPlan is verifygate's plan for a change to one file of each kind the
// repository has, computed once.
func (r *Repo) localPlan() []verifygate.Step {
	if r.plan == nil {
		r.plan = verifygate.Plan(r.Root, r.Sample)
		if r.plan == nil {
			r.plan = []verifygate.Step{}
		}
	}
	return r.plan
}

// goDefaultTimeout is `go test`'s own per-binary timeout.
const goDefaultTimeout = 10 * time.Minute

var buildLine = regexp.MustCompile(`^//go:build\s+(.+)$`)

// filesWithTag are the Go files whose build constraint names tag.
func (r *Repo) filesWithTag(tag string) []LineMatch {
	word := regexp.MustCompile(`(^|[^\w.])` + regexp.QuoteMeta(tag) + `($|[^\w.])`)
	var out []LineMatch
	for _, m := range r.Grep(r.GoFiles, buildLine) {
		if word.MatchString(m.Groups[1]) && !strings.Contains(m.Groups[1], "!"+tag) {
			out = append(out, m)
		}
	}
	return out
}
