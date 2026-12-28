package verifygate

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// Some Vitest projects explicitly exclude their node:test suites. Only
// route files declared by a plain node --test command, never infer runner
// ownership from a file extension or ignore a missing Vitest result.
type nativeTests struct {
	dir          string
	flags, files []string
}

func (p nodeProject) nativeSuite(owner string, files []string) (nativeTests, []string) {
	script := p.packages[owner].Scripts["test:node-suites"]
	if script == "" || len(files) == 0 {
		return nativeTests{}, files
	}
	if _, ok := vitestCommand(p.packages[owner].Scripts["test"]); !ok {
		return nativeTests{}, files
	}
	tokens := diskgate.Lex(script)
	if len(tokens) < 3 || tokens[0].Text != "node" || strings.ContainsAny(script, "$#<>;|&\r\n\\\x60") {
		return nativeTests{}, files
	}
	suite := nativeTests{dir: filepath.Join(p.root, filepath.FromSlash(owner))}
	var patterns []string
	for _, token := range tokens[1:] {
		w := token.Text
		switch {
		case token.Op:
			return nativeTests{}, files
		case w == "--test" || w == "--experimental-test-module-mocks" || w == "--test-concurrency=1":
			suite.flags = append(suite.flags, w)
		case strings.HasPrefix(w, "-") || !filepath.IsLocal(w):
			return nativeTests{}, files
		default:
			patterns = append(patterns, strings.TrimPrefix(w, "./"))
		}
	}
	if !slices.Contains(suite.flags, "--test") {
		return nativeTests{}, files
	}
	var rest []string
	for _, f := range files {
		rel := strings.TrimPrefix(f, owner+"/")
		if slices.ContainsFunc(patterns, func(pattern string) bool { return checklist.MatchGlob(pattern, rel) }) {
			suite.files = append(suite.files, rel)
		} else {
			rest = append(rest, f)
		}
	}
	return suite, rest
}

func (n nativeTests) step(report bool) Step {
	argv := append([]string{"node"}, n.flags...)
	if report {
		argv = append(argv, "--test-reporter=data:text/javascript;base64,"+base64.StdEncoding.EncodeToString([]byte(nodeReporter)))
	}
	for _, file := range n.files {
		argv = append(argv, "./"+file)
	}
	return Step{Name: "node --test", Dir: n.dir, Argv: argv}
}

// Use structured runner events. Console strings and plain exit 1 never
// count as assertions. A suite wrapper cannot substitute for a test.
const nodeReporter = `import path from 'node:path'
export default async function* report(events) {
 for await (const {type,data:d} of events) {
  if (type !== 'test:pass' && type !== 'test:fail') continue;
  const error=d.details?.error;
  // A suite aggregates child events, so count only its leaf tests.
  if (d.details?.type==='suite' && !d.skip && !d.todo &&
      (type==='test:pass' || error?.failureType==='subtestsFailed')) continue;
  const empty=!d.file || (!d.entryFile && d.name===path.relative(process.cwd(),d.file));
  const status=empty || d.skip || d.todo || d.details?.type !== 'test' ? 'incomplete'
    : type === 'test:pass' ? 'passed'
    : error?.failureType === 'testCodeFailure' && error.cause?.code === 'ERR_ASSERTION' ? 'assertion' : 'error';
  yield JSON.stringify({file:d.file,status})+'\n';
 }
}`

func (n nativeTests) replay(ctx context.Context, budget time.Duration) (RedVerdict, string) {
	run, err := RunCaptured(ctx, n.step(true), nil, budget)
	if err != nil || run.TimedOut {
		return RedUnavailable, "unverified: node:test unavailable"
	}
	real, err := filepath.EvalSymlinks(n.dir)
	if err != nil {
		return RedUnavailable, "unverified: node:test root unavailable"
	}
	expected := map[string]bool{}
	for _, file := range n.files {
		expected[filepath.Join(real, file)] = false
	}
	passed, failed := 0, 0
	for _, line := range bytes.Split(bytes.TrimSpace(run.Output), []byte("\n")) {
		var row struct{ File, Status string }
		if json.Unmarshal(line, &row) != nil {
			return RedUnavailable, "unverified: invalid node:test output"
		}
		if _, ok := expected[row.File]; !ok {
			return RedUnavailable, "unverified: unexpected node:test file"
		}
		expected[row.File] = true
		switch row.Status {
		case "passed":
			passed++
		case "assertion":
			failed++
		default:
			return RedUnavailable, "unverified: node:test setup, runtime or skipped test"
		}
	}
	for _, ran := range expected {
		if !ran {
			return RedUnavailable, "unverified: node:test file missing"
		}
	}
	detail := fmt.Sprintf("node:test on HEAD: %d passed, %d assertion failures", passed, failed)
	if failed > 0 && run.Exit == 1 {
		return RedProven, detail
	}
	if passed > 0 && failed == 0 && run.Exit == 0 {
		return RedPassesBefore, detail
	}
	return RedUnavailable, "unverified: node:test exit disagrees with assertions"
}
