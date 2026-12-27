package redproof

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type outcome struct {
	action                                 string // pass, fail, skip, or "" when the test did not end
	build, timedOut, crashed, unsuccessful bool
	lines                                  []string
}

func (o outcome) says(phrase string) bool {
	return slices.ContainsFunc(o.lines, func(l string) bool { return strings.Contains(l, phrase) })
}

func (o Options) run(ctx context.Context, overlay string) (outcome, error) {
	var parts []string
	for _, p := range strings.Split(o.Test, "/") {
		parts = append(parts, "^"+regexp.QuoteMeta(p)+"$")
	}
	argv := []string{"go", "test", "-json", "-count=1", "-vet=off", "-run", strings.Join(parts, "/")}
	if o.Tags != "" {
		argv = append(argv, "-tags", o.Tags)
	}
	if overlay != "" {
		argv = append(argv, "-overlay", overlay)
	}
	step := verifygate.Step{Name: "go test", Argv: append(argv, o.Package), Dir: o.Dir}
	res, err := verifygate.RunCaptured(ctx, step, nil, o.Timeout)
	if err != nil {
		return outcome{}, err
	}
	return o.read(res), nil
}

// read keeps the result and the output of the named test and its subtests.
// A panic is printed under the test go was running, so it is kept too.
func (o Options) read(res verifygate.Captured) outcome {
	out := outcome{timedOut: res.TimedOut, unsuccessful: res.Exit != 0}
	var rest []string
	ended := false
	sc := bufio.NewScanner(bytes.NewReader(res.Output))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var ev struct{ Action, Test, Output string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			rest = append(rest, sc.Text())
			continue
		}
		ended = ended || ev.Test != ""
		if ev.Action == "build-fail" {
			out.build = true
		}
		text := strings.TrimRight(ev.Output, "\n")
		if ev.Test != o.Test && !strings.HasPrefix(ev.Test, o.Test+"/") {
			if text != "" && ev.Test == "" {
				rest = append(rest, text)
			}
			continue
		}
		if strings.HasPrefix(text, "panic:") || strings.HasPrefix(text, "fatal error:") {
			out.crashed = true
		}
		if trimmed := strings.TrimSpace(text); trimmed != "" && !strings.HasPrefix(trimmed, "--- ") && !strings.HasPrefix(trimmed, "=== ") {
			out.lines = append(out.lines, trimmed)
		}
	}
	for key, test := range verifygate.GoTestOutcomes(res.Output) {
		if strings.HasSuffix(key, "."+o.Test) {
			out.action = test.Action
		}
	}
	if !ended && res.Exit != 0 && (bytes.Contains(res.Output, []byte("[build failed]")) || bytes.Contains(res.Output, []byte("[setup failed]"))) {
		out.build = true
	}
	if out.build || out.action == "" {
		out.lines = append(out.lines, rest...)
	}
	return out
}
