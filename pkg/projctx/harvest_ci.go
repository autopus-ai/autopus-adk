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
	DefaultCIRuns = 40
	maxFailedLogs = 20
	ciListTimeout = 30 * time.Second
	ciLogTimeout  = 60 * time.Second
	ciLogBytes    = 2 << 20
)

// CIHarvest is what a CI harvest read and proposed.
type CIHarvest struct {
	Available bool         `json:"available"`
	Note      string       `json:"note,omitempty"`
	Runs      int          `json:"runs"`
	Failed    int          `json:"failed"`
	Proposed  RecordResult `json:"proposed"`
}

type ghRun struct {
	ID           int64  `json:"databaseId"`
	HeadSha      string `json:"headSha"`
	HeadBranch   string `json:"headBranch"`
	WorkflowID   int64  `json:"workflowDatabaseId"`
	Event        string `json:"event"`
	WorkflowName string `json:"workflowName"`
	CreatedAt    string `json:"createdAt"`
	Conclusion   string `json:"conclusion"`
	// Attempt is the run's latest attempt: above 1, the run was rerun.
	Attempt int `json:"attempt"`
}

// listRuns reads the repository's recent CI runs through gh, oldest first.
func listRuns(ctx context.Context, gh GH, limit int) ([]ghRun, error) {
	lctx, cancel := context.WithTimeout(ctx, ciListTimeout)
	defer cancel()
	const fields = "databaseId,headSha,headBranch,workflowName,createdAt,conclusion"
	out, err := gh(lctx, "run", "list", "--limit", strconv.Itoa(limit), "--json", fields+",workflowDatabaseId,event,attempt")
	if err != nil && lctx.Err() == nil {
		// gh before 2.50 has no attempt field and rejects the whole query;
		// without it every run reads as its first attempt.
		out, err = gh(lctx, "run", "list", "--limit", strconv.Itoa(limit), "--json", fields)
	}
	var runs []ghRun
	if err == nil {
		err = json.Unmarshal(out, &runs)
	}
	if err != nil {
		return nil, err
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].CreatedAt < runs[j].CreatedAt })
	return runs, nil
}

// A display name can be reused or renamed. Only legacy clients omit IDs.
func (r ghRun) sameWorkflow(other ghRun) bool {
	if r.Event != other.Event {
		return false
	}
	if r.WorkflowID != 0 || other.WorkflowID != 0 {
		return r.WorkflowID == other.WorkflowID
	}
	return r.WorkflowName != "" && r.WorkflowName == other.WorkflowName
}

func (r ghRun) ref() string {
	return fmt.Sprintf("ci run %d (%s, %s, %s) %s %s", r.ID, short(r.HeadSha), r.WorkflowName, r.HeadBranch, r.CreatedAt, r.Conclusion)
}

// cause is one failure signature and the runs that failed with it.
type cause struct {
	sig  signature
	runs []ghRun
}

// HarvestCI reads this repository's recent CI runs through gh and proposes
// the failures the evidence shows are not a change's own: a signature that
// failed and passed on the same commit (flaky), or failed on several
// branches with passing runs of the workflow in between (intermittent). A
// branch failing the same way again is that branch's failure, not a fact.
// Without gh, or offline, it says so and proposes nothing. It only reads.
func (s Store) HarvestCI(ctx context.Context, gh GH, limit int, p HarvestParams) CIHarvest {
	if limit <= 0 {
		limit = DefaultCIRuns
	}
	res := CIHarvest{Proposed: RecordResult{Recorded: []Fact{}}}
	runs, err := listRuns(ctx, gh, limit)
	if err != nil {
		res.Note = "gh로 CI 실행 목록을 읽지 못해 CI 실패를 수확하지 않았습니다 (gh 설치·로그인·네트워크를 확인하세요): " + oneLine(err.Error())
		return res
	}
	res.Available, res.Runs = true, len(runs)
	causes := map[signature]*cause{}
	for _, run := range runs {
		if run.Conclusion != "failure" || res.Failed >= maxFailedLogs {
			continue
		}
		res.Failed++
		log, err := failedLog(ctx, gh, run, 0)
		if err != nil {
			continue
		}
		for _, sig := range logSignatures(log) {
			if causes[sig] == nil {
				causes[sig] = &cause{sig: sig}
			}
			causes[sig].runs = append(causes[sig].runs, run)
		}
	}
	var facts []Fact
	for _, c := range causes {
		if f, ok := ciFact(c, runs, p.Now); ok {
			facts = append(facts, f)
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

// passedBetween finds a passing run of the workflow on the same commit as a
// failure (sameCommit), or else one between the first and last failure
// when they span branches.
func passedBetween(c *cause, runs []ghRun) (pass ghRun, sameCommit, ok bool) {
	for _, f := range c.runs {
		for _, r := range runs {
			if r.Conclusion == "success" && r.sameWorkflow(f) && r.HeadSha == f.HeadSha {
				return r, true, true
			}
		}
	}
	branches := map[string]bool{}
	for _, f := range c.runs {
		branches[f.HeadBranch] = true
	}
	if len(branches) < 2 {
		return ghRun{}, false, false
	}
	first, last := c.runs[0].CreatedAt, c.runs[len(c.runs)-1].CreatedAt
	for _, r := range runs {
		if r.Conclusion == "success" && r.sameWorkflow(c.runs[0]) && r.CreatedAt > first && r.CreatedAt < last {
			return r, false, true
		}
	}
	return ghRun{}, false, false
}

func short(sha string) string { return sha[:min(len(sha), 7)] }

// ciFact phrases a cause from what its evidence shows, or nothing when the
// evidence does not show it outside a change.
func ciFact(c *cause, runs []ghRun, now time.Time) (Fact, bool) {
	pass, same, ok := passedBetween(c, runs)
	if !ok {
		return Fact{}, false
	}
	var ev []string
	for _, r := range c.runs[:min(len(c.runs), 3)] {
		ev = append(ev, "failed: "+r.ref())
	}
	ev = append(ev, "passed: "+pass.ref())
	what := map[string]string{"test": "The test " + c.sig.name, "timeout": "The CI job " + strconv.Quote(c.sig.name) + " (its time limit)",
		"step": "The CI step " + strconv.Quote(c.sig.name)}[c.sig.kind]
	claim := what + " failed and then passed on the same commit in CI: it is flaky, so a failure there alone is not evidence against your change."
	if !same {
		claim = what + " failed in CI on several branches with passing runs of the workflow in between: an intermittent failure; " +
			"check whether it fails on the base branch too before taking it as caused by your change."
	}
	return Fact{ID: Slug("ci-failure-"+c.sig.kind, c.sig.name), Claim: claim, Evidence: ev, ObservedAt: now}, true
}

type signature struct{ kind, name string }

var (
	failedTest = regexp.MustCompile(`--- FAIL: (Test[A-Za-z0-9_]*)`)
	testTimer  = regexp.MustCompile(`panic: test timed out after`)
	jobTimeout = regexp.MustCompile(`exceeded the maximum execution time`)
	stepFailed = regexp.MustCompile(`##\[error\]Process completed with exit code`)
	errorLine  = regexp.MustCompile(`##\[error\](.*)`)
)

// logSignatures are the causes one failed run's log shows. A log line is
// "<job>\t<step>\t<timestamp> <text>". A failed step is keyed on its name
// and the error it printed last before failing, numbers normalised, so two
// different findings of one lint step are two causes.
func logSignatures(log string) []signature {
	var out []signature
	add := func(s signature) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	errs, plain := map[string]string{}, map[string]string{}
	tests := false
	for _, line := range strings.Split(log, "\n") {
		job, step, text := line, "", line
		if parts := strings.SplitN(line, "\t", 3); len(parts) == 3 {
			job, step, text = parts[0], parts[1], parts[2]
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
			msg := errs[job+step]
			if msg == "" {
				msg = plain[job+step]
			}
			add(signature{"step", job + " / " + step + ": " + numbers.ReplaceAllString(msg, "N")})
		case errorLine.MatchString(text):
			errs[job+step] = strings.TrimSpace(errorLine.FindStringSubmatch(text)[1])
		case strings.TrimSpace(text) != "":
			plain[job+step] = strings.TrimSpace(text)
		}
	}
	if tests { // a failing test explains its step
		out = slices.DeleteFunc(out, func(s signature) bool { return s.kind == "step" })
	}
	return out
}
