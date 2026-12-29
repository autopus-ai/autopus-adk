package verifygate

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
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
		// Correlate the uncaught loader error and the failing child, never
		// interpreting a test's console output as a loader diagnostic.
		module := func(js string) string {
			return "data:text/javascript;base64," + base64.StdEncoding.EncodeToString([]byte(js))
		}
		argv = append(argv, "--import="+module(nodeLoadMonitor), "--test-reporter="+module(nodeReporter))
	}
	for _, file := range n.files {
		argv = append(argv, "./"+file)
	}
	return Step{Name: "node --test", Dir: n.dir, Argv: argv}
}

// Node reports an ESM link failure only as a file wrapper exiting 1.
// Observe the actual exception without catching it. Accept only a direct
// named import from a local module and Node's own instantiation frame.
// Unrecognized Node stack formats stay unverified.
const nodeLoadMonitor = `import {pathToFileURL} from 'node:url'
import {readFileSync} from 'node:fs'
const token=process.env.AUTOPUS_NODE_REPLAY_TOKEN;
delete process.env.AUTOPUS_NODE_REPLAY_TOKEN;
process.once('uncaughtExceptionMonitor', e => {
 if (!token || !(e instanceof SyntaxError) || !process.argv[1] || typeof e.stack !== 'string') return;
 const binding=/^The requested module '\.{1,2}\/[^'\r\n]+' does not provide an export named '(?!default')([\w$]+)'$/.exec(e.message);
 const [location,source,caret,diagnostic,frame] = e.stack.split('\n',5);
 const entry = pathToFileURL(process.argv[1]).href+':';
 if (!binding || !location.startsWith(entry) || diagnostic !== 'SyntaxError: '+e.message ||
     !/^    at (?:ModuleJob\._instantiate|#asyncInstantiate) \(node:internal\/modules\/esm\/module_job:\d+:\d+\)$/.test(frame)) return;
 const line = Number(location.slice(entry.length));
 const column = caret.indexOf('^');
 let text;
 try { text=readFileSync(process.argv[1],'utf8'); } catch { return; }
 if (column>=0 && source.startsWith(binding[1],column) && text.split(/\r?\n/)[line-1]===source) {
   process.stderr.write(token+'\n');
 }
})`

// Use structured runner events. Console strings and plain exit 1 never
// count as assertions. A suite wrapper cannot substitute for a test.
const nodeReporter = `import path from 'node:path'
export default async function* report(events) {
 const token=process.env.AUTOPUS_NODE_REPLAY_TOKEN;
 const imports = new Set();
 for await (const {type,data:d} of events) {
  if (type === 'test:stderr' && d.file && token && d.message === token+'\n') imports.add(path.resolve(d.file));
  if (type !== 'test:pass' && type !== 'test:fail') continue;
  const error=d.details?.error;
  // A suite aggregates child events, so count only its leaf tests.
  if (d.details?.type==='suite' && !d.skip && !d.todo &&
      (type==='test:pass' || error?.failureType==='subtestsFailed')) continue;
  const empty=!d.file || (!d.entryFile && d.name===path.relative(process.cwd(),d.file));
  const missing=empty && type==='test:fail' && error?.failureType==='testCodeFailure' &&
    error.exitCode===1 && imports.delete(d.file);
  const status=missing ? 'missing export'
    : empty || d.todo || d.details?.type !== 'test' ? 'incomplete'
    : d.skip ? (type==='test:pass' ? 'skip' : 'error')
    : type === 'test:pass' ? 'passed'
    : error?.failureType === 'testCodeFailure' && error.cause?.code === 'ERR_ASSERTION' ? 'assertion' : 'error';
  yield JSON.stringify({file:d.file,status})+'\n';
 }
}`

// A gap can be reviewed only after accounting for the entire run. The
// caller must still treat it as unavailable without explicit evidence.
func (n nativeTests) replayEvidence(ctx context.Context, budget time.Duration) (RedVerdict, string, bool) {
	env := append(os.Environ(), "AUTOPUS_NODE_REPLAY_TOKEN="+rand.Text())
	run, err := RunCaptured(ctx, n.step(true), env, budget)
	if err != nil || run.TimedOut {
		return RedUnavailable, "unverified: node:test unavailable", false
	}
	real, err := filepath.EvalSymlinks(n.dir)
	if err != nil {
		return RedUnavailable, "unverified: node:test root unavailable", false
	}
	expected := map[string]bool{}
	for _, file := range n.files {
		expected[filepath.Join(real, file)] = false
	}
	passed, failed, missing := 0, 0, 0
	var gaps []string
	for _, line := range bytes.Split(bytes.TrimSpace(run.Output), []byte("\n")) {
		var row struct{ File, Status string }
		if json.Unmarshal(line, &row) != nil {
			return RedUnavailable, "unverified: invalid node:test output", false
		}
		if _, ok := expected[row.File]; !ok {
			return RedUnavailable, "unverified: unexpected node:test file", false
		}
		first := !expected[row.File]
		expected[row.File] = true
		switch row.Status {
		case "passed":
			passed++
		case "assertion":
			failed++
		case "missing export", "skip":
			kind := row.Status
			if kind == "missing export" {
				if !first {
					return RedUnavailable, "unverified: unexpected node:test loader error", false
				}
				missing++
				kind = "load error: missing export"
			}
			reason := fmt.Sprintf("%s in %+.128q", kind, filepath.Base(row.File))
			if len(gaps) < 4 && !slices.Contains(gaps, reason) {
				gaps = append(gaps, reason)
			}
		default:
			return RedUnavailable, "unverified: node:test setup, runtime or incomplete test", false
		}
	}
	for _, ran := range expected {
		if !ran {
			return RedUnavailable, "unverified: node:test file missing", false
		}
	}
	detail := fmt.Sprintf("node:test on HEAD: %d passed, %d assertion failures", passed, failed)
	if (failed+missing > 0 && run.Exit != 1) || (failed+missing == 0 && run.Exit != 0) {
		return RedUnavailable, "unverified: node:test exit disagrees with assertions", false
	}
	if len(gaps) > 0 {
		return RedUnavailable, detail + "; unverified: " + strings.Join(gaps, ", "), true
	}
	if failed > 0 {
		return RedProven, detail, false
	}
	return RedPassesBefore, detail, false
}
