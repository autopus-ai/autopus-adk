package testgate

import (
	"path/filepath"
	"slices"
	"strings"
)

var cargoValued = []string{"--manifest-path", "--features", "-F", "--target", "--profile", "-j", "--jobs", "--color",
	"--message-format", "--target-dir", "--config", "-Z", "-p", "--package", "--test", "--bin", "--example", "--bench",
	"--exclude", "-E", "--filter-expr", "-P", "--partition", "--test-threads", "--retries"}

func (w *walker) cargoRun(args []string) {
	r := Run{Tool: "cargo", Match: display(append([]string{"cargo"}, args...)...), Dir: w.dir}
	sub, afterDashes := "", false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			afterDashes = true
			continue
		}
		if !strings.HasPrefix(a, "-") {
			switch {
			case strings.HasPrefix(a, "+") && sub == "":
			case sub == "" || (sub == "nextest" && a == "run" && !afterDashes):
				if sub += a; sub == "nextestrun" {
					r.Variant = append(r.Variant, "nextest")
				}
			default:
				r.Filtered = true
			}
			continue
		}
		name, value, used := option(a, at(args, i+1), cargoValued)
		if used {
			i++
		}
		switch name {
		case "--manifest-path":
			if path := w.path(value); path != "" {
				r.Dir = filepath.Dir(path)
			} else {
				r.Dir = ""
			}
		case "--no-run", "-h", "--help":
			return
		case "-p", "--package", "--test", "--bin", "--example", "--bench", "--doc", "--bins", "--examples", "--benches",
			"--exclude", "-E", "--filter-expr", "--ignored", "--include-ignored", "--skip", "--exact", "--list":
			r.Filtered = true
		case "--lib":
			r.LibOnly = true
		case "--features", "-F", "--all-features", "--no-default-features", "--release", "--profile", "--target", "--workspace", "--all":
			r.Variant = append(r.Variant, name+"="+value)
		}
	}
	if sub == "test" || sub == "t" || sub == "nextestrun" {
		w.add(r)
	}
}

var pytestValued = []string{"-k", "-m", "-n", "-c", "-p", "-o", "--maxfail", "--tb", "--durations", "--rootdir",
	"--deselect", "--ignore", "--junitxml", "--cov-report", "--color"}

func (w *walker) pytestRun(args []string) {
	r := Run{Tool: "pytest", Match: display(append([]string{"pytest"}, args...)...), Dir: w.dir}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			if !slices.Contains([]string{".", "test", "tests", "./tests", "tests/", "./tests/"}, a) {
				r.Filtered = true
			}
			continue
		}
		name, value, used := option(a, at(args, i+1), pytestValued)
		if used {
			i++
		}
		switch name {
		case "--collect-only", "--co", "-h", "--help", "--version", "-V":
			return
		case "-k", "-m", "--lf", "--last-failed", "--deselect", "--ignore", "--sw", "--stepwise":
			r.Filtered = true
		case "-c":
			r.Variant = append(r.Variant, "-c="+value)
		case "--junitxml", "--cov":
			r.Special = true
		}
	}
	w.add(r)
}
