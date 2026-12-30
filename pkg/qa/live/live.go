package live

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/qa/acceptance"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/qa/intent"
	"github.com/insajin/autopus-adk/pkg/qa/loop"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"
	"gopkg.in/yaml.v3"
)

const root = ".autopus/qa/runs"

type Options struct {
	ProjectDir, SpecID, URL, Replay string
	Agent                           agentexec.Target
	Timeout                         time.Duration
	MaxSteps, MaxIterations         int
	CheckOnly                       bool
	Runner                          agentexec.AgentRunner
}

type Report struct {
	CriteriaDigest string       `json:"criteria_sha256"`
	RunID          string       `json:"run_id"`
	Spec           string       `json:"spec"`
	Total          int          `json:"total"`
	Passed         int          `json:"passed"`
	Cases          []FlowResult `json:"cases"`
	Loop           *loop.Report `json:"loop,omitempty"`
	Path           string       `json:"report_path"`
}

type FlowResult struct {
	Digest         string `json:"scenario_sha256"`
	ID             string `json:"id"`
	AC             string `json:"ac"`
	Title          string `json:"title"`
	File           string `json:"scenario"`
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	Steps          int    `json:"executed_steps"`
	ConsoleErrors  int    `json:"console_errors"`
	FailedRequests int    `json:"failed_requests"`
}

var runID = regexp.MustCompile(`^live-[0-9a-f]{16}$`)

// Run generates one isolated flow per criterion and independently replays it.
func Run(ctx context.Context, o Options) (Report, error) {
	var r Report
	origin, startPath, err := Target(o.URL)
	if err != nil {
		return r, err
	}
	if o.MaxSteps == 0 {
		o.MaxSteps = 12
	}
	if o.MaxSteps < 1 || o.MaxSteps > 50 {
		return r, errors.New("browser steps must be 1..50")
	}
	if o.Replay != "" && !runID.MatchString(o.Replay) {
		return r, errors.New("invalid browser replay run id")
	}
	criteria, problems, err := acceptance.ParseSpec(o.ProjectDir, o.SpecID)
	if err != nil {
		return r, err
	}
	if len(criteria) == 0 || len(problems) > 0 {
		return r, fmt.Errorf("need complete acceptance criteria, found %d with %d problems", len(criteria), len(problems))
	}
	questions, err := intent.LoadQuestions(o.ProjectDir, o.SpecID)
	if err != nil {
		return r, err
	}
	answers := intent.Readings(questions)
	if o.Runner == nil {
		o.Runner = agentexec.NewRunner()
	}
	nonce := [8]byte{}
	_, _ = rand.Read(nonce[:])
	r.RunID = fmt.Sprintf("live-%x", nonce)
	r.Spec = o.SpecID
	r.Total = len(criteria)
	r.Path = path.Join(root, r.RunID, "report.json")
	inputs, err := json.Marshal([]any{criteria, questions})
	if err != nil {
		return r, err
	}
	r.CriteriaDigest = fmt.Sprintf("%x", sha256.Sum256(inputs))
	var prior Report
	if o.Replay != "" {
		data, err := o.readReplay("report.json")
		if err != nil {
			return r, err
		}
		if json.Unmarshal(data, &prior) != nil || prior.RunID != o.Replay || prior.Spec != r.Spec || prior.Total != r.Total || len(prior.Cases) != r.Total || prior.CriteriaDigest != r.CriteriaDigest {
			return r, errors.New("replay criteria changed or incomplete report")
		}
	}
	var flows []scenario.Scenario
	for i, c := range criteria {
		key, _ := json.Marshal([]any{c, answers})
		digest := sha256.Sum256(key)
		id := fmt.Sprintf("flow-%d-%x", i+1, digest[:8])
		sc := template(o.SpecID, id, origin, startPath, c)
		item := FlowResult{ID: id, Title: c.Title, AC: c.ID, Status: "blocked", File: path.Join(root, r.RunID, id+".yaml")}
		var expected FlowResult
		if o.Replay != "" {
			expected = prior.Cases[i]
		}
		err = o.prepare(ctx, &sc, c, answers, &item, expected)
		if err != nil {
			item.Reason = err.Error()
			r.Cases = append(r.Cases, item)
			err = fmt.Errorf("%s scenario generation: %w", c.ID, err)
			break
		}
		r.Cases = append(r.Cases, item)
		flows = append(flows, sc)
	}
	if err == nil {
		err = o.execute(ctx, &r, flows)
	}
	data, marshalErr := json.MarshalIndent(r, "", "  ")
	if marshalErr != nil {
		return r, marshalErr
	}
	return r, errors.Join(err, checklist.CreateFile(o.ProjectDir, r.Path, data))
}

func (o Options) readReplay(file string) ([]byte, error) {
	name, err := adapter.SafeWorkspacePath(o.ProjectDir, path.Join(root, o.Replay, file))
	if err != nil {
		return nil, err
	}
	return os.ReadFile(name)
}

func (o Options) prepare(ctx context.Context, sc *scenario.Scenario, c acceptance.Criterion, answers []string, item *FlowResult, expected FlowResult) error {
	if o.Replay == "" {
		if err := o.explore(ctx, sc, c, answers); err != nil {
			return err
		}
	} else {
		raw, err := o.readReplay(sc.ID + ".yaml")
		if err != nil {
			return err
		}
		if expected.ID != item.ID || expected.AC != item.AC || expected.Digest != fmt.Sprintf("%x", sha256.Sum256(raw)) {
			return errors.New("replay scenario changed or out of order")
		}
		saved, err := scenario.ParseBytes(sc.ID+".yaml", raw)
		if err != nil {
			return err
		}
		if saved.ID != sc.ID || saved.Spec != sc.Spec || saved.IntentSource != scenario.IntentAcceptance || len(saved.Screens) != 1 || saved.Screens[0].Path != sc.Screens[0].Path || !saved.IsV2() {
			return errors.New("replay does not match the requested flow")
		}
		steps := saved.Screens[0].Steps
		for _, step := range steps {
			if step.Fill != nil && step.Fill.ValueEnv != "" || step.Confirm != "" || step.Action() == "" && step.Ac != c.ID {
				return errors.New("unsupported replay step")
			}
		}
		if steps[len(steps)-1].Action() != "" {
			return errors.New("missing final assertion")
		}
		sc.Screens[0].Steps = steps
	}
	body, err := yaml.Marshal(sc)
	if err != nil {
		return err
	}
	item.Digest = fmt.Sprintf("%x", sha256.Sum256(body))
	return checklist.CreateFile(o.ProjectDir, item.File, body)
}
