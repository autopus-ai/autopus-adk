package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
)

// errQualityNeedsTerminal is the error `auto quality` without arguments has
// always returned for a process stdin that is not a terminal.
var errQualityNeedsTerminal = errors.New(
	"interactive quality selection requires a TTY; use an explicit quality or profile command")

// runQualityComposeEntry runs `auto quality legacy`
// (SPEC-MODELUX-001 REQ-MUX-16). The composition step comes first: the
// table drawn from one Codex catalog probe, the GAP 1 status, and one
// question that also takes `t` and the existing target names, which the
// router hands to the target menu and the per-tool, OMP, and global editors
// unchanged. An edit that rebinds the composition first asks whether each
// provider override follows it (REQ-MUX-20), so the preview already shows the
// answer. A confirmed change with --apply regenerates the harness with the
// snapshot the table read, so the generated agents equal the approved
// preview (REQ-MUX-19). A refused or failed write returns its error and
// applies nothing. Without a terminal the error comes after the review hint
// on stderr, since the review tab is out of reach too.
func runQualityComposeEntry(
	cmd *cobra.Command,
	dir string,
	cfg *config.HarnessConfig,
	apply bool,
	deps ompPlatformDependencies,
) error {
	if !qualityComposeInteractive(cmd) {
		if hint := reviewHint(cfg, composeLanguage()); hint != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), hint)
		}
		return errQualityNeedsTerminal
	}
	sources, err := loadComposeAgentSources()
	if err != nil {
		return err
	}
	router := qualityComposeRouter{cmd: cmd, dir: dir, cfg: cfg, apply: apply, deps: deps}
	session := newComposeSession(dir, cfg, sources, composeLanguage(), composeSessionFile, router)
	if composeFormsProbe(cmd) {
		return runQualityComposeForms(cmd, dir, cfg, apply, deps, session)
	}
	result, err := withComposeOverrideQuestion(cmd, session).run(cmd)
	if err != nil || result.Outcome != composeDriverApplied || !apply {
		return err
	}
	return applyQualityHarnessWith(cmd, dir, cfg, "auto quality "+cfg.Quality.Default+" --apply", result.Snapshot)
}

// runQualityComposeForms is `auto quality`'s form flow (SPEC-MODELUX-002):
// its menu adds 기본 프리셋 고르기, and its OMP tab runs on deps. A confirmed
// change with --apply regenerates the harness with the snapshot every table
// of the run read. Ctrl+C ends the command without an error and without
// --apply; an OMP write the run could not read back returns its error, also
// without --apply (REQ-MUX2-11, REQ-MUX2-14).
func runQualityComposeForms(
	cmd *cobra.Command,
	dir string,
	cfg *config.HarnessConfig,
	apply bool,
	deps ompPlatformDependencies,
	session composeDriverSession,
) error {
	result, err := session.runForms(cmd, composeFormOptions{Presets: true, OMP: &composeOMPTab{deps: deps}})
	if errors.Is(err, errComposeInterrupted) {
		return nil
	}
	if err != nil || result.Outcome != composeDriverApplied || !apply {
		return err
	}
	return applyQualityHarnessWith(cmd, dir, cfg, "auto quality "+cfg.Quality.Default+" --apply", result.Snapshot)
}

// qualityComposeInteractive is the input check `auto quality` has always
// made: only the process's own stdin can fail it, when the TTY probe says it
// is not a terminal; any other reader set on the command is a scripted
// session. CI does not decide anything here (REQ-MUX-16).
func qualityComposeInteractive(cmd *cobra.Command) bool {
	file, ok := cmd.InOrStdin().(*os.File)
	return !ok || file != os.Stdin || composeTTYProbe()
}

// Showing inherited session models needs no account catalog or CLI probe.
func writeQualityAgentTable(cmd *cobra.Command, cfg *config.HarnessConfig) error {
	sources, err := loadComposeAgentSources()
	if err != nil {
		return err
	}
	table := buildComposeTable(cfg, driftGenerationSnapshot{}, sources)
	return writeComposeTableLayout(cmd.OutOrStdout(), table.roleLayout(composeLanguage(), nil, false))
}

// Use the scoped commands' writer for both the interactive and CLI paths.
// Enter, EOF or declining the final prompt leaves the file untouched.
func runScopedReviewMenu(cmd *cobra.Command, dir string, cfg *config.HarnessConfig, apply bool) error {
	out := cmd.OutOrStdout()
	ko := composeLanguage() == "ko"
	text := func(korean, english string) string {
		if ko {
			return korean
		}
		return english
	}
	input := bufio.NewScanner(cmd.InOrStdin())
	ask := func(prompt string) string {
		fmt.Fprint(out, prompt)
		if !input.Scan() {
			return ""
		}
		return strings.TrimSpace(input.Text())
	}
	fmt.Fprintln(out, text("기본적으로 각 도구의 사용자 설정을 따릅니다. 리뷰만 별도로 지정할 수 있습니다.", "Roles use your tool settings by default. Only reviews support a separate model."))
	if err := writeQualityAgentTable(cmd, cfg); err != nil {
		return err
	}
	scope := ask(text("Enter 유지 · 1) 코드 리뷰 (code) · 2) SPEC 리뷰 (spec) > ", "Enter to keep · 1) Code review (code) · 2) SPEC review (spec) > "))
	providers := "claude, codex"
	switch scope {
	case "":
		return input.Err()
	case "1", "code":
		scope = "code"
	case "2", "spec":
		if err := qualityReviewNoApply(&apply); err != nil {
			return err
		}
		scope = "spec"
		providers += ", gemini"
	default:
		return fmt.Errorf("expected code or spec")
	}
	provider := ask(text("도구", "Tool") + " (" + providers + ") > ")
	if provider == "" {
		return input.Err()
	}
	if provider != "codex" && provider != "claude" && !(scope == "spec" && provider == "gemini") {
		return fmt.Errorf("choose one of %s", providers)
	}
	model := ask(text("모델 ID (inherit로 사용자 설정 복원) > ", "Model ID (inherit to restore tool settings) > "))
	if model == "" {
		return input.Err()
	}
	if err := setScopedReviewModel(dir, scope, provider, model, true); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s / %s → %s\n", scope, provider, terminalSafe(model))
	switch strings.ToLower(ask(text("저장할까요? [y/N] ", "Save? [y/N] "))) {
	case "y", "yes":
	default:
		return input.Err()
	}
	if err := setScopedReviewModel(dir, scope, provider, model, false); err != nil {
		return err
	}
	fmt.Fprintln(out, text("리뷰 설정을 저장했습니다.", "Review settings saved."))
	if scope == "code" {
		if apply {
			return applyScopedCodeReview(cmd, dir, provider)
		}
		fmt.Fprintln(out, text("적용하려면 auto update --local을 실행하고 새 세션을 시작하세요.", "Run auto update --local and start a new session."))
	}
	return nil
}
