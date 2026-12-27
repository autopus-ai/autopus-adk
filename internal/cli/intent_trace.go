package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/qa/acceptance"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
	"github.com/spf13/cobra"
)

func newIntentCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "intent", Short: "Trace acceptance criteria to implementation, tests and current evidence"}
	cmd.AddCommand(
		newIntentAction("status"),
		newIntentAction("trace"),
		newIntentAction("verify"),
	)
	return cmd
}

func newIntentAction(name string) *cobra.Command {
	sub := &cobra.Command{Use: name + " [ID]", Args: cobra.MaximumNArgs(1), RunE: runIntentTrace}
	sub.Flags().String("project-dir", ".", "Project root")
	sub.Flags().Bool("json", false, "Print criteria and evidence as JSON")
	sub.Flags().String("ac", "", "Select one acceptance criterion")
	if name == "trace" {
		sub.Flags().StringSlice("source", nil, "Implementation files relative to the project")
		sub.Flags().StringSlice("test", nil, "Additional test files relative to the project")
		sub.Flags().String("evidence", "", "Attest a manual pass with a project-relative evidence file")
	}
	return sub
}

const (
	traceSchema = "autopus.intent-links.v1"
	traceFile   = "intent-links.json"
)

type intentLinks struct {
	Schema string                `json:"schema"`
	Links  map[string]intentLink `json:"links"`
}

type intentLink struct {
	Sources     []string  `json:"sources,omitempty"`
	Tests       []string  `json:"tests,omitempty"`
	Evidence    string    `json:"evidence,omitempty"`
	Attestation string    `json:"attestation,omitempty"`
	AttestedAt  time.Time `json:"attested_at,omitempty"`
}

type criterionTrace struct {
	Spec     string         `json:"spec"`
	AC       string         `json:"ac"`
	Title    string         `json:"title"`
	Sources  []string       `json:"sources"`
	Tests    []string       `json:"tests"`
	Evidence string         `json:"manual_evidence,omitempty"`
	Cases    []qaCaseResult `json:"cases"`
	Issues   []string       `json:"issues,omitempty"`
	Status   string         `json:"status"`
}

type intentReport struct {
	Verified bool             `json:"verified"`
	Criteria []criterionTrace `json:"criteria"`
}

func runIntentTrace(cmd *cobra.Command, args []string) error {
	flags := cmd.Flags()
	dir, _ := flags.GetString("project-dir")
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	ac, _ := flags.GetString("ac")
	jsonOut, _ := flags.GetBool("json")
	sources, _ := flags.GetStringSlice("source")
	tests, _ := flags.GetStringSlice("test")
	evidence, _ := flags.GetString("evidence")
	writing := len(sources) > 0 || len(tests) > 0 || evidence != ""
	if writing {
		if len(args) != 1 || ac == "" {
			return errors.New("recording links requires one intent ID and --ac")
		}
		lock, err := qaStateLock(cmd.Context(), root)
		if err != nil {
			return err
		}
		defer func() { _ = lock.Unlock() }()
	}
	scope, err := qaScope(cmd.Context(), root)
	if err != nil {
		return err
	}
	rows, err := intentCriteria(root, args, ac)
	if err != nil {
		return err
	}
	var run qaExecReport
	if err := readQAState(root, qaRunFile, qaRunSchema, &run); err != nil && !os.IsNotExist(err) {
		return err
	}
	links := intentLinks{Schema: traceSchema, Links: map[string]intentLink{}}
	if err := readQAState(root, traceFile, traceSchema, &links); err != nil && !os.IsNotExist(err) {
		return err
	}
	if links.Links == nil {
		return errors.New("invalid intent mappings")
	}
	cases, err := traceScenarios(root, scope, run)
	if err != nil {
		return err
	}
	if writing {
		key := args[0] + "/" + ac
		link := links.Links[key]
		if len(sources) > 0 {
			link.Sources = sources
		}
		if len(tests) > 0 {
			link.Tests = tests
		}
		link.Evidence = evidence
		link.Attestation = ""
		link.AttestedAt = time.Time{}
		hash, err := link.digest(root, scope)
		if err != nil {
			return err
		}
		if evidence != "" {
			if len(link.Sources) == 0 {
				return errors.New("link the implementation before recording evidence")
			}
			if err := validateManualRecord(root, evidence, args[0], ac); err != nil {
				return err
			}
			link.Attestation = hash
			link.AttestedAt = time.Now().UTC()
		}
		links.Links[key] = link
		if err := saveQAState(root, traceFile, links); err != nil {
			return err
		}
	}
	report := intentReport{Criteria: rows, Verified: true}
	for i := range report.Criteria {
		row := &report.Criteria[i]
		key := row.Spec + "/" + row.AC
		row.assess(root, scope, links.Links[key], cases[key])
		if row.Status != "passed" {
			report.Verified = false
		}
	}
	if jsonOut {
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return err
		}
	} else {
		report.print(cmd)
	}
	if cmd.Name() == "verify" && !report.Verified {
		return &qaExecExit{code: 1}
	}
	return nil
}

func intentCriteria(root string, ids []string, ac string) ([]criterionTrace, error) {
	if len(ids) == 0 {
		dir, err := adapter.SafeWorkspacePath(root, ".autopus/specs")
		if err != nil {
			return nil, err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(e.Name(), "INTENT-") {
				ids = append(ids, e.Name())
			}
		}
	}
	var rows []criterionTrace
	for _, id := range ids {
		if !testscenario.SafeRelPath(id) || filepath.Base(id) != id || strings.ContainsAny(id, "/\\") {
			return nil, errors.New("invalid intent identifier")
		}
		path, err := adapter.SafeWorkspacePath(root, acceptance.SpecPath("", id))
		if err != nil {
			return nil, err
		}
		criteria, problems, err := acceptance.Parse(path)
		if err != nil {
			return nil, err
		}
		if len(criteria) == 0 {
			return nil, fmt.Errorf("%s has no acceptance criteria", id)
		}
		for _, c := range criteria {
			if ac != "" && ac != c.ID {
				continue
			}
			row := criterionTrace{Spec: id, AC: c.ID, Title: c.Title}
			for _, p := range problems {
				if p.ID == c.ID {
					row.Issues = append(row.Issues, p.Code)
				}
			}
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return nil, errors.New("no matching acceptance criteria")
	}
	return rows, nil
}

func traceScenarios(root, scope string, run qaExecReport) (map[string][]qaCaseResult, error) {
	results := map[string]qaCaseResult{}
	for _, result := range run.Cases {
		results[result.key()] = result
	}
	byAC := map[string][]qaCaseResult{}
	files, err := testscenario.ActiveFiles(root)
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		doc, err := testscenario.LoadFile(filepath.Join(root, file))
		if err != nil {
			return nil, err
		}
		for _, c := range doc.Cases {
			row := qaCaseResult{File: file, ID: c.ID, Spec: doc.Spec, AC: c.Ac, Status: "manual"}
			if c.Automation.Type == testscenario.AutomationExec {
				row.Status = "unverified"
				if prev, ok := results[row.key()]; ok && prev.AC == c.Ac && prev.Spec == doc.Spec {
					row = prev
					if run.Scope != scope {
						row.Status = "stale"
					}
				}
			}
			key := doc.Spec + "/" + c.Ac
			byAC[key] = append(byAC[key], row)
		}
	}
	return byAC, nil
}

func (r intentReport) print(cmd *cobra.Command) {
	out := cmd.OutOrStdout()
	for _, c := range r.Criteria {
		fmt.Fprintf(out, "%s %s [%s] %s\n  sources=%v tests=%v evidence=%s\n", c.Spec, c.AC, c.Status, c.Title, c.Sources, c.Tests, c.Evidence)
		for _, test := range c.Cases {
			fmt.Fprintf(out, "  %s#%s %s", test.File, test.ID, test.Status)
			if !test.Finished.IsZero() {
				fmt.Fprintf(out, " %s", test.Finished.Format(time.RFC3339))
			}
			fmt.Fprintln(out)
		}
		for _, issue := range c.Issues {
			fmt.Fprintf(out, "  - %s\n", issue)
		}
	}
}
