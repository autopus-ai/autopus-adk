package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var fixSubject = regexp.MustCompile(`^(fix|review-fix)(\([^)]*\))?!?:`)

// Ask Git to parse trailers, so a mention in the body cannot clear a warning.
func warnFixPaths(ctx context.Context, out io.Writer, root, ref string) {
	span := "-1"
	if base, err := debtBase(ctx, root, ref); err == nil {
		span = base + "..HEAD"
	}
	log, err := reviewGit(ctx, root, "log", "--no-merges", "--format=%h%x00%s%x00%(trailers:key=Fix-Path,valueonly,separator=%x00)%x00%x00", span, "--")
	if err != nil {
		return
	}
	for _, record := range strings.Split(log, "\x00\x00\n") {
		fields := strings.Split(strings.TrimSpace(record), "\x00")
		if len(fields) < 2 || !fixSubject.MatchString(fields[1]) {
			continue
		}
		valid := false
		for _, row := range fields[2:] {
			parts := strings.Fields(row)
			if len(parts) >= 2 && (parts[1] == "fixed" || parts[1] == "verified" || (parts[1] == "excluded" && len(parts) > 2)) {
				valid = true
				continue
			}
			if len(parts) > 0 {
				valid = false
				break
			}
		}
		if !valid {
			fmt.Fprintf(out, "warning: %s missing Fix-Path evidence; add one trailer per entrypoint: Fix-Path: <name> fixed|verified|excluded <reason>\n", fields[0])
		}
	}
}

// Match the complete module path and declaration line printed by Go. A
// helper with the same name or a method on another receiver is not evidence.
func checkPathCoverage(ctx context.Context, out io.Writer, root, profile string, paths []string) error {
	if profile == "" && len(paths) == 0 {
		return nil
	}
	if profile == "" || len(paths) == 0 {
		return fmt.Errorf("use --coverprofile and --entrypoint together")
	}
	cmd := exec.CommandContext(ctx, "go", "tool", "cover", "-func="+profile)
	cmd.Dir = root
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go tool cover: %w", err)
	}
	hits := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 3 && f[0] == "total:" && f[1] == "(statements)" {
			fmt.Fprintf(out, "profile coverage: %s (diagnostic)\n", f[2])
		}
		if len(f) == 3 && strings.Contains(f[0], ".go:") {
			loc := strings.TrimSuffix(f[0], ":")
			if _, exists := hits[loc]; exists {
				hits[loc] = "ambiguous"
			} else {
				hits[loc] = f[2]
			}
		}
	}
	for _, p := range paths {
		switch hits[p] {
		case "":
			return fmt.Errorf("entrypoint %q absent from go tool cover -func output", p)
		case "ambiguous":
			return fmt.Errorf("ambiguous entrypoint %q: separate declarations onto different lines and regenerate coverage", p)
		case "0.0%", "0%":
			fmt.Fprintf(out, "warning: vacuous for the reported path: %s\n", p)
		default:
			fmt.Fprintf(out, "covered entrypoint: %s (%s)\n", p, hits[p])
		}
	}
	return nil
}

// A reviewer reproducer asserts the bug, so its expected transition is
// opposite to a permanent regression test. Ignore package-level failures.
func reproResult(name string) (string, string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var test, result string
	for {
		var e struct{ Action, Package, Test string }
		err := dec.Decode(&e)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", "", err
		}
		if e.Test == "" || strings.Contains(e.Test, "/") || (e.Action != "pass" && e.Action != "fail" && e.Action != "skip") {
			continue
		}
		if test != "" || e.Package == "" {
			return "", "", fmt.Errorf("%s: expected one isolated top-level test", name)
		}
		test, result = e.Package+"."+e.Test, e.Action
	}
	if test == "" {
		return "", "", fmt.Errorf("%s: no test result", name)
	}
	return test, result, nil
}

func checkReproFlip(out io.Writer, before, after string) error {
	if before == "" && after == "" {
		return nil
	}
	if before == "" || after == "" {
		return fmt.Errorf("use --repro-before and --repro-after together")
	}
	name, first, err := reproResult(before)
	if err != nil {
		return err
	}
	other, last, err := reproResult(after)
	if err != nil {
		return err
	}
	if name != other || first != "pass" || last != "fail" {
		return fmt.Errorf("review reproducer did not flip: %s %s -> %s %s", name, first, other, last)
	}
	fmt.Fprintf(out, "review reproducer %s flipped from pass to fail\n", name)
	return nil
}
