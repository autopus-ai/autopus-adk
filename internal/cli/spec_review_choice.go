package cli

import (
	"fmt"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/orchestra"
)

// Only the reviewer copy can change. The shared provider and an explicitly
// configured judge keep their own arguments and model settings.
func specReviewChoice(provider orchestra.ProviderConfig, choice string) (orchestra.ProviderConfig, error) {
	if choice == "" {
		return provider, nil
	}
	if choice == "inherit" {
		if provider.Name == "codex" {
			provider.Args = config.ApplyCodexProviderProfile(config.ProviderEntry{Args: provider.Args}, config.CodexProfile{}).Args
			provider.ModelPolicy = config.ProviderModelPolicyQuality
		} else {
			row := reviewArgsRowFor(provider.Binary)
			provider.Args = withoutReviewOption(provider.Args, row.model)
			provider.Args = withoutReviewOption(provider.Args, row.effort)
		}
	} else {
		updated, err := applySpecReviewJudgeModel(provider, specReviewJudgeModel{Judge: provider.Name, Model: choice})
		if err != nil {
			return provider, fmt.Errorf("spec_review_model for %s: %w", provider.Name, err)
		}
		provider = updated
	}
	if violation := checkReadOnlyProvider(provider); violation != nil {
		return provider, specReviewPolicyError(violation, "spec_review_model")
	}
	return provider, nil
}

func withoutReviewOption(args, options []string) []string {
	for {
		found := findReviewArg(args, options)
		if !found.found {
			return args
		}
		edit := reviewArgsEdit{remove: []int{found.index}}
		if found.flag >= 0 {
			edit.remove = append(edit.remove, found.flag)
		}
		args = edit.apply(args)
	}
}
