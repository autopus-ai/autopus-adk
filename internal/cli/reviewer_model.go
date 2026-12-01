package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/insajin/autopus-adk/internal/cli/tui"
	"github.com/insajin/autopus-adk/pkg/config"
)

// A reviewer's model can come from three places that drift apart: the
// reviewer agent definition each platform generated, the review providers
// of orchestra, and the quality preset the definitions should follow. The
// lines below show each as written, and flag a Claude reviewer definition
// whose model is not the preset's.

// reviewerModel is one reviewer's model as configured.
type reviewerModel struct {
	Where    string `json:"where"`
	Model    string `json:"model"`
	Effort   string `json:"effort,omitempty"`
	Expected string `json:"expected,omitempty"`
	Mismatch bool   `json:"mismatch,omitempty"`
}

// maxAgentFileBytes bounds one agent definition read.
const maxAgentFileBytes = 256 << 10

var (
	mdModelLine     = regexp.MustCompile(`(?m)^model:\s*["']?([^"'\s]+)`)
	mdEffortLine    = regexp.MustCompile(`(?m)^effort:\s*["']?([^"'\s]+)`)
	tomlModelLine   = regexp.MustCompile(`(?m)^model\s*=\s*"([^"]+)"`)
	tomlEffortLine  = regexp.MustCompile(`(?m)^model_reasoning_effort\s*=\s*"([^"]+)"`)
	claudeReviewers = filepath.Join(".claude", "agents", "autopus", "reviewer.md")
	codexReviewers  = filepath.Join(".codex", "agents", "reviewer.toml")
)

// readSmallRegular reads a regular file of bounded size, refusing a link.
func readSmallRegular(path string) (string, bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxAgentFileBytes {
		return "", false
	}
	data, err := os.ReadFile(path)
	return string(data), err == nil
}

func firstGroup(re *regexp.Regexp, text string) string {
	if m := re.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// claudeReviewerModel is the Claude reviewer definition's model and effort.
func claudeReviewerModel(dir string) (model, effort string, ok bool) {
	text, ok := readSmallRegular(filepath.Join(dir, claudeReviewers))
	if !ok {
		return "", "", false
	}
	head, _, _ := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---")
	return firstGroup(mdModelLine, head), firstGroup(mdEffortLine, head), true
}

// modelID spells a Claude tier alias (opus, fable) as its model id, so a
// definition and a preset compare by what actually runs.
func modelID(model string) string {
	if tier, ok := config.NormalizeQualityTier(model); ok {
		return config.ClaudeModelForTier(tier)
	}
	return model
}

// reviewerModels lists each reviewer the project configures.
func reviewerModels(dir string, cfg *config.HarnessConfig) []reviewerModel {
	var out []reviewerModel
	if model, effort, ok := claudeReviewerModel(dir); ok {
		r := reviewerModel{Where: "claude-code " + filepath.ToSlash(claudeReviewers), Model: model, Effort: effort}
		if cfg != nil {
			wantModel, wantEffort := cfg.Quality.ClaudeReviewerProfile()
			r.Expected = strings.TrimSpace(wantModel + " " + wantEffort)
			r.Mismatch = wantModel != "" && modelID(model) != modelID(wantModel) || wantEffort != "" && effort != "" && effort != wantEffort
		}
		out = append(out, r)
	}
	if text, ok := readSmallRegular(filepath.Join(dir, codexReviewers)); ok {
		out = append(out, reviewerModel{Where: "codex " + filepath.ToSlash(codexReviewers),
			Model: firstGroup(tomlModelLine, text), Effort: firstGroup(tomlEffortLine, text)})
	}
	if cfg != nil {
		names := make([]string, 0, len(cfg.Orchestra.Providers))
		for name := range cfg.Orchestra.Providers {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			e := cfg.Orchestra.Providers[name]
			model := e.Model
			if v := argAfter(e.Args, "--model", "-m"); v != "" {
				model = v
			}
			if model == "" {
				model = "(the CLI's default)"
			}
			out = append(out, reviewerModel{Where: "orchestra provider " + name, Model: model, Effort: argAfter(e.Args, "--effort")})
		}
	}
	return out
}

// argAfter is the value after the first of flags in args.
func argAfter(args []string, flags ...string) string {
	for i, a := range args {
		for _, f := range flags {
			if a == f && i+1 < len(args) {
				return args[i+1]
			}
			if v, ok := strings.CutPrefix(a, f+"="); ok {
				return v
			}
		}
	}
	return ""
}

func (r reviewerModel) line() string {
	s := r.Where + ": " + r.Model
	if r.Effort != "" {
		s += " (" + r.Effort + ")"
	}
	if r.Mismatch {
		s += fmt.Sprintf(" — differs from the quality preset's reviewer, %s; run `auto update` to regenerate it", r.Expected)
	}
	return terminalSafe(s)
}

// renderReviewerModelsText is doctor's Reviewer section.
func renderReviewerModelsText(out io.Writer, dir string, cfg *config.HarnessConfig) {
	models := reviewerModels(dir, cfg)
	if len(models) == 0 {
		return
	}
	tui.SectionHeader(out, "Reviewer")
	for _, r := range models {
		if r.Mismatch {
			tui.Warn(out, r.line())
		} else {
			tui.OK(out, r.line())
		}
	}
}

// collectReviewerModelChecks adds the same lines to doctor's JSON report.
func (r *doctorJSONReport) collectReviewerModelChecks(dir string, cfg *config.HarnessConfig) {
	for _, m := range reviewerModels(dir, cfg) {
		status, severity := "pass", "info"
		if m.Mismatch {
			status, severity = "warn", "warning"
		}
		r.checks = append(r.checks, jsonCheck{ID: "doctor.reviewer.model", Severity: severity, Status: status, Detail: m.line()})
	}
}

// reviewerRunsOn is the Stop hook's note of the model the Claude reviewer
// agent is set to run on, "" when the project has no such definition.
func reviewerRunsOn(dir string) string {
	model, effort, ok := claudeReviewerModel(dir)
	if !ok || model == "" {
		return ""
	}
	if effort != "" {
		return " (the reviewer agent is set to run on " + model + ", effort " + effort + ")"
	}
	return " (the reviewer agent is set to run on " + model + ")"
}
