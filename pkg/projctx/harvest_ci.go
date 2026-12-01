package projctx

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// GH runs the GitHub CLI with args and returns its standard output. Only
// read commands are run: `gh run list` and `gh run view --log-failed`.
type GH func(ctx context.Context, args ...string) ([]byte, error)

// CI harvest bounds.
const (
	DefaultCIRuns = 20
	ciListTimeout = 30 * time.Second
	ciLogTimeout  = 60 * time.Second
	ciLogBytes    = 2 << 20
	// minCICommits is how many different commits a cause must fail on.
	minCICommits = 2
)

// CIHarvest is what a CI harvest read and proposed.
type CIHarvest struct {
	Available bool         `json:"available"`
	Note      string       `json:"note,omitempty"`
	Runs      int          `json:"runs"`
	Proposed  RecordResult `json:"proposed"`
}

type ghRun struct {
	ID           int64  `json:"databaseId"`
	HeadSha      string `json:"headSha"`
	HeadBranch   string `json:"headBranch"`
	WorkflowName string `json:"workflowName"`
	CreatedAt    string `json:"createdAt"`
}

var (
	failedTest = regexp.MustCompile(`--- FAIL: (Test[A-Za-z0-9_]*)`)
	testTimer  = regexp.MustCompile(`panic: test timed out after`)
	jobTimeout = regexp.MustCompile(`exceeded the maximum execution time|has exceeded the maximum execution time`)
	stepFailed = regexp.MustCompile(`##\[error\]Process completed with exit code`)
)

// failure is one recurring cause across runs.
type failure struct {
	kind, name string
	commits    map[string]bool
	runs       []string
}

// HarvestCI reads this repository's failed CI runs through gh and proposes
// the causes that failed on at least two different commits: a flaky test, a
// job that times out, a step that keeps failing. Without gh, or offline, it
// says so and proposes nothing. It reads; it never sends anything.
func (s Store) HarvestCI(ctx context.Context, gh GH, limit int, p HarvestParams) CIHarvest {
	if limit <= 0 {
		limit = DefaultCIRuns
	}
	res := CIHarvest{Proposed: RecordResult{Recorded: []Fact{}}}
	lctx, cancel := context.WithTimeout(ctx, ciListTimeout)
	out, err := gh(lctx, "run", "list", "--status", "failure", "--limit", strconv.Itoa(limit),
		"--json", "databaseId,headSha,headBranch,workflowName,createdAt")
	cancel()
	var runs []ghRun
	if err == nil {
		err = json.Unmarshal(out, &runs)
	}
	if err != nil {
		res.Note = "gh로 CI 실행 목록을 읽지 못해 CI 실패를 수확하지 않았습니다 (gh 설치·로그인·네트워크를 확인하세요): " + oneLine(err.Error())
		return res
	}
	res.Available, res.Runs = true, len(runs)
	causes := map[string]*failure{}
	for _, run := range runs {
		vctx, cancel := context.WithTimeout(ctx, ciLogTimeout)
		log, err := gh(vctx, "run", "view", strconv.FormatInt(run.ID, 10), "--log-failed")
		cancel()
		if err != nil {
			continue
		}
		if len(log) > ciLogBytes {
			log = log[:ciLogBytes]
		}
		ref := fmt.Sprintf("ci run %d (%s, %s, %s) %s", run.ID, short(run.HeadSha), run.WorkflowName, run.HeadBranch, run.CreatedAt)
		for _, sig := range logSignatures(string(log)) {
			f := causes[sig.kind+"\x00"+sig.name]
			if f == nil {
				f = &failure{kind: sig.kind, name: sig.name, commits: map[string]bool{}}
				causes[sig.kind+"\x00"+sig.name] = f
			}
			f.commits[run.HeadSha] = true
			if len(f.runs) < 4 {
				f.runs = append(f.runs, ref)
			}
		}
	}
	var facts []Fact
	for _, f := range causes {
		if len(f.commits) >= minCICommits {
			facts = append(facts, ciFact(f, p.Now))
		}
	}
	sort.Slice(facts, func(i, j int) bool { return facts[i].ID < facts[j].ID })
	if len(facts) == 0 {
		return res
	}
	if p.DryRun {
		for _, f := range uniqueIDs(facts) {
			f.Source = SourceCI
			res.Proposed.Recorded = append(res.Proposed.Recorded, f.Labelled())
		}
		return res
	}
	rec, err := s.Record(uniqueIDs(facts), SourceCI, RecordParams{Local: p.Local, Now: p.Now})
	if err != nil {
		res.Note = "CI 실패 제안을 기록하지 못했습니다: " + err.Error()
		return res
	}
	res.Proposed = rec
	return res
}

func short(sha string) string { return sha[:min(len(sha), 7)] }

type signature struct{ kind, name string }

// logSignatures are the causes one failed run's log shows. A log line is
// "<job>\t<step>\t<timestamp> <text>".
func logSignatures(log string) []signature {
	seen := map[signature]bool{}
	var out []signature
	add := func(s signature) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	tests := false
	for _, line := range strings.Split(log, "\n") {
		job, step, text := line, "", line
		if parts := strings.SplitN(line, "\t", 3); len(parts) == 3 {
			job, step = parts[0], parts[1]
			text = parts[2]
			if _, after, ok := strings.Cut(text, " "); ok {
				text = after // drop the timestamp
			}
		}
		switch {
		case failedTest.MatchString(text):
			add(signature{"test", failedTest.FindStringSubmatch(text)[1]})
			tests = true
		case testTimer.MatchString(text), jobTimeout.MatchString(text):
			add(signature{"timeout", job})
		case stepFailed.MatchString(text) && step != "":
			add(signature{"step", job + " / " + step})
		}
	}
	if tests { // a failing test explains its step
		out = slices.DeleteFunc(out, func(s signature) bool { return s.kind == "step" })
	}
	return out
}

func ciFact(f *failure, now time.Time) Fact {
	sort.Strings(f.runs)
	switch f.kind {
	case "test":
		return Fact{ID: Slug("ci-failure-test", f.name), Evidence: f.runs, ObservedAt: now,
			Claim: fmt.Sprintf("CI failed in %s on several different commits: a recurring failure (flaky or bound to the runner), "+
				"so a failure there is not by itself evidence against your change.", f.name)}
	case "timeout":
		return Fact{ID: Slug("ci-failure-timeout", f.name), Evidence: f.runs, ObservedAt: now,
			Claim: fmt.Sprintf("The CI job %q timed out on several different commits: its time limit, not the change, ends those runs.", f.name)}
	}
	return Fact{ID: Slug("ci-failure-step", f.name), Evidence: f.runs, ObservedAt: now,
		Claim: fmt.Sprintf("The CI step %q failed on several different commits without a failing Go test: a recurring cause outside the tests.", f.name)}
}
