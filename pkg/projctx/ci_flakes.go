package projctx

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CIFlake is a Go test that failed in one CI attempt and passed on the same
// commit: in a later attempt of the same run (a rerun), or in another run
// of the same workflow on that commit.
type CIFlake struct {
	// Test is "pkg.TestX" when the log names the failing package, or the
	// bare "TestX" when it does not; a package whose test binary timed out
	// is the package alone (the test running then is not proven the cause).
	Test    string    `json:"test"`
	Seconds float64   `json:"seconds"`
	Commit  string    `json:"commit"`
	At      time.Time `json:"at"`
	// Key names the failed attempt ("<run id>/<attempt>"), so scanning it
	// again is the same observation.
	Key string `json:"key"`
	Ref string `json:"ref"`
}

// CIFlakeScan is what a scan of CI runs read and found.
type CIFlakeScan struct {
	Available bool      `json:"available"`
	Note      string    `json:"note,omitempty"`
	Runs      int       `json:"runs"`
	Checked   int       `json:"failed_attempts_read"`
	Flakes    []CIFlake `json:"flakes"`
}

// ScanCIFlakes reads this repository's recent CI runs through gh and
// returns the tests that failed in an attempt and passed on the same commit.
// A run rerun to success shows its earlier attempts' failures; a failed run
// shows them when a later run of its workflow passed on the same commit.
// Without gh, or offline, it says so and finds nothing. It only reads.
func ScanCIFlakes(ctx context.Context, gh GH, limit int) CIFlakeScan {
	if limit <= 0 {
		limit = DefaultCIRuns
	}
	res := CIFlakeScan{Flakes: []CIFlake{}}
	runs, err := listRuns(ctx, gh, limit)
	if err != nil {
		res.Note = "gh로 CI 실행 목록을 읽지 못해 CI 재실행을 확인하지 않았습니다 (gh 설치·로그인·네트워크를 확인하세요): " + oneLine(err.Error())
		return res
	}
	res.Available, res.Runs = true, len(runs)
	read := func(run ghRun, attempt int, passed string) {
		if res.Checked >= maxFailedLogs {
			return
		}
		res.Checked++
		args := []string{"run", "view", strconv.FormatInt(run.ID, 10)}
		if attempt > 0 {
			args = append(args, "--attempt", strconv.Itoa(attempt))
		}
		vctx, cancel := context.WithTimeout(ctx, ciLogTimeout)
		log, err := gh(vctx, append(args, "--log-failed")...)
		cancel()
		if err != nil {
			return
		}
		at, _ := time.Parse(time.RFC3339, run.CreatedAt)
		n := attempt
		if n == 0 {
			n = max(run.Attempt, 1) // the run's latest attempt, which failed
		}
		key := fmt.Sprintf("%d/%d", run.ID, n)
		ref := fmt.Sprintf("ci run %d attempt %d (%s, %s) failed; %s", run.ID, n, run.WorkflowName, run.HeadBranch, passed)
		for _, t := range failedGoTests(string(log[:min(len(log), ciLogBytes)])) {
			res.Flakes = append(res.Flakes, CIFlake{Test: t.id(), Seconds: t.seconds, Commit: run.HeadSha, At: at, Key: key, Ref: ref})
		}
	}
	for _, run := range runs {
		switch {
		case run.Conclusion == "success" && run.Attempt > 1:
			for a := 1; a < run.Attempt; a++ {
				read(run, a, fmt.Sprintf("attempt %d passed", run.Attempt))
			}
		case run.Conclusion == "failure":
			for _, r := range runs {
				if r.Conclusion == "success" && r.WorkflowName == run.WorkflowName && r.HeadSha == run.HeadSha && r.ID != run.ID {
					read(run, 0, fmt.Sprintf("ci run %d passed", r.ID))
					break
				}
			}
		}
	}
	return res
}

type ciTest struct {
	pkg, name string
	seconds   float64
}

func (t ciTest) id() string {
	if t.pkg == "" || t.name == "" {
		return t.pkg + t.name
	}
	return t.pkg + "." + t.name
}

var (
	// topFail is a top-level test's failure line; a subtest's has a slash.
	topFail = regexp.MustCompile(`^--- FAIL: (Test[^\s/]*) \(([0-9.]+)s\)`)
	pkgFail = regexp.MustCompile(`^FAIL\s+(\S+)\s+([0-9.]+)s`)
)

// failedGoTests are the top-level Go tests a failed CI log shows, each
// with the package of the "FAIL <pkg> <time>" line that follows it in the
// same job, and the packages whose test binary timed out ("panic: test
// timed out after"), with the package's time. A log line is
// "<job>\t<step>\t<timestamp> <text>".
func failedGoTests(log string) []ciTest {
	var out []ciTest
	pending := map[string][]int{} // per job: tests waiting for their package line
	timedOut := map[string]bool{} // per job: a test binary timed out
	for _, line := range strings.Split(log, "\n") {
		job, text := "", line
		if parts := strings.SplitN(line, "\t", 3); len(parts) == 3 {
			job, text = parts[0], parts[2]
			if _, after, ok := strings.Cut(text, " "); ok {
				text = after // drop the timestamp
			}
		}
		if testTimer.MatchString(text) {
			timedOut[job] = true
		} else if m := topFail.FindStringSubmatch(text); m != nil {
			secs, _ := strconv.ParseFloat(m[2], 64)
			pending[job] = append(pending[job], len(out))
			out = append(out, ciTest{name: m[1], seconds: secs})
		} else if m := pkgFail.FindStringSubmatch(text); m != nil {
			for _, i := range pending[job] {
				out[i].pkg = m[1]
			}
			if len(pending[job]) == 0 && timedOut[job] {
				secs, _ := strconv.ParseFloat(m[2], 64)
				out = append(out, ciTest{pkg: m[1], seconds: secs})
			}
			delete(pending, job)
			delete(timedOut, job)
		}
	}
	return out
}
