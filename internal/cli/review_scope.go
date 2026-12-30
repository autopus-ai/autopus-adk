package cli

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
)

func newScopedReviewCmd(scope string, apply *bool) *cobra.Command {
	var preview bool
	cmd := &cobra.Command{
		Use:   scope + " <provider> <model|inherit>",
		Short: "Set only the " + scope + " reviewer model, or inherit tool settings",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if scope != "code" {
				if err := qualityReviewNoApply(apply); err != nil {
					return err
				}
			}
			dir, _, err := loadQualityConfig(cmd)
			if err != nil {
				return err
			}
			if err = setScopedReviewModel(dir, scope, args[0], args[1], preview); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s review (%s) = %s\n", scope, terminalSafe(args[0]), terminalSafe(args[1]))
			if preview {
				fmt.Fprintln(cmd.OutOrStdout(), "--dry-run: nothing written")
			} else if scope == "code" {
				if apply != nil && *apply {
					return applyScopedCodeReview(cmd, dir, args[0])
				}
				fmt.Fprintln(cmd.OutOrStdout(), "Run auto update --local and start a new session to reload the reviewer.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&preview, "dry-run", false, "Validate the choice without writing the project file")
	return cmd
}

// The same writer as the provider editor preserves comments, file modes,
// anchors and environment placeholders, and checks the whole document.
func setScopedReviewModel(dir, scope, provider, model string, dryRun bool) error {
	if (scope != "code" && scope != "spec") || model == "" {
		return errors.New("expected code or spec and a model ID or inherit")
	}
	path := filepath.Join(dir, "autopus.yaml")
	if err := validateQualityConfigPath(path); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cfg, err := config.ParseConfig(raw)
	if err != nil {
		return err
	}
	entry, found := cfg.Orchestra.Providers[provider]
	if !found || (provider != "codex" && provider != "claude" && (provider != "gemini" || scope == "code")) {
		return fmt.Errorf("unsupported %s review provider %q", scope, provider)
	}
	reset := model == "inherit"
	if reset {
		model = ""
		if scope == "spec" && entry.Backend == "" && (entry.ModelPolicy == "pinned" || reviewCLIValueOf(reviewArgsRowFor(entry.Binary), entry.Args) != (reviewCLIValue{})) {
			// An absent key would re-activate the shared provider pin.
			model = "inherit"
		}
		if scope == "code" && provider == "claude" {
			if legacy, _ := cfg.Quality.ClaudeAgentProfile(config.AgentReviewer, ""); legacy != "inherit" {
				model = "inherit"
			}
		}
	}
	target := reviewTarget{path: []string{"orchestra", "providers", provider, scope + "_review_model"}, value: model, remove: model == ""}
	if scope == "spec" && !reset {
		if entry.Backend != "" || entry.Binary != readOnlyNativeBinaries[provider] {
			return fmt.Errorf("spec model requires the native %s provider", provider)
		}
		if provider == "gemini" && agyModelFamily(model) != providerModelFamily(provider) {
			return errors.New("expected a Gemini model ID")
		}
	}
	edited, targets, err := spliceReviewTargets(raw, []reviewTarget{target})
	if err != nil {
		return err
	}
	if err = verifyReviewLineEdit(raw, edited, targets); err != nil {
		return err
	}
	if dryRun || string(edited) == string(raw) {
		return nil
	}
	return atomicWriteQualityConfig(path, edited)
}

func applyScopedCodeReview(cmd *cobra.Command, dir, provider string) error {
	cfg, err := config.LoadPreview(dir)
	if err != nil {
		return err
	}
	platform := cmp.Or(config.ProviderToPlatform(provider), provider)
	if !containsPlatform(cfg.Platforms, platform) {
		return fmt.Errorf("saved code review preference, but %s is not installed in this project", provider)
	}
	return applyQualityHarnessPlatforms(cmd, dir, cfg, []string{platform}, "auto update --local")
}
