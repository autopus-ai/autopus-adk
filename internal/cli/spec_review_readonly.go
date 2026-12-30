package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/orchestra"
)

// Selection sources that make a provider explicit. A policy violation of an
// explicit provider fails the review; a provider that enters only through
// discovery (--multi, orchestra.commands.review.providers, orchestra.providers
// keys, or built-in defaults) is excluded instead (REQ-06).
const (
	specReviewSourceProvidersFlag = "--providers"
	specReviewSourceGateProviders = "spec.review_gate.providers"
	specReviewSourceGateJudge     = "spec.review_gate.judge"
)

// specReviewProviderRequest carries the inputs of the read-only reviewer assembly.
type specReviewProviderRequest struct {
	Config *config.HarnessConfig
	// FlagProviders is --providers; when set it replaces the configured names.
	FlagProviders []string
	Multi         bool
	// RequestedTimeout is --timeout in seconds; zero keeps provider defaults.
	RequestedTimeout int
	// Warnings receives one line per excluded discovered provider; nil discards.
	Warnings io.Writer
	// MissingBinary receives each accepted provider whose binary is not
	// installed, with the binary looked for; nil prints the runtime warning.
	MissingBinary func(orchestra.ProviderConfig, string)
}

// specReviewExclusion is a discovered provider the read-only gate removed.
type specReviewExclusion struct {
	Provider string
	Reason   string
}

// specReviewProviderSet is the reviewer set ready for execution.
type specReviewProviderSet struct {
	// Names is the quorum denominator: the selected names minus exclusions.
	Names     []string
	Providers []orchestra.ProviderConfig
	Excluded  []specReviewExclusion
}

// assembleSpecReviewProviders builds the reviewers in an order that keeps any
// configured binary from running before the read-only gate accepts it:
// resolve, gate, installed filter, configure, timeout,
// and the read-only projection as the final argv mutation.
func assembleSpecReviewProviders(ctx context.Context, req specReviewProviderRequest) (specReviewProviderSet, error) {
	names, explicit := selectSpecReviewProviderNames(req.Config, req.FlagProviders, req.Multi)
	var accepted []orchestra.ProviderConfig
	var excluded []specReviewExclusion
	for _, provider := range resolveSpecReviewProviderConfigs(req.Config, names) {
		violation := checkReadOnlyProvider(provider)
		if violation == nil {
			// Check the original arguments before applying any override.
			if req.Config != nil {
				updated, err := specReviewChoice(provider, req.Config.Orchestra.Providers[provider.Name].SpecReviewModel)
				if err != nil {
					return specReviewProviderSet{}, err
				}
				provider = updated
			}
			accepted = append(accepted, provider)
			continue
		}
		if source, ok := explicit[provider.Name]; ok {
			return specReviewProviderSet{}, specReviewPolicyError(violation, source)
		}
		excluded = append(excluded, specReviewExclusion{Provider: provider.Name, Reason: violation.Reason()})
	}
	warnings := req.Warnings
	if warnings == nil {
		warnings = io.Discard
	}
	for _, exclusion := range excluded {
		fmt.Fprintf(warnings, "spec review: excluding discovered provider %q: %s\n", exclusion.Provider, exclusion.Reason)
	}

	var providers []orchestra.ProviderConfig
	if req.MissingBinary != nil {
		providers = filterInstalledProvidersWith(accepted, req.MissingBinary)
	} else {
		providers = filterInstalledProviders(accepted)
	}
	providers = configureSpecReviewProviders(providers)
	providers = applySpecReviewExecutionTimeout(providers, req.RequestedTimeout)
	// The gate already removed unsupported providers, so a projection
	// violation always names a provider field and needs no selection source.
	projected, err := applyReadOnlyProviderPolicy(providers, readOnlyPolicyOptions{})
	if err != nil {
		return specReviewProviderSet{}, specReviewPolicyError(err, "")
	}
	return specReviewProviderSet{
		Names: withoutExcludedNames(names, excluded), Providers: stampSpecReviewSandboxEvidence(projected), Excluded: excluded,
	}, nil
}

// stampSpecReviewSandboxEvidence keeps the receipt from claiming more than the
// evidence shows: RFP-3 found agy writes blocked only by headless auto-deny
// (plan mode is inert with slash commands disabled), which agy settings can
// widen, so a native agy provider is recorded unverified.
// It is neither excluded nor degraded, so default reviews keep their quorum.
func stampSpecReviewSandboxEvidence(providers []orchestra.ProviderConfig) []orchestra.ProviderConfig {
	for index := range providers {
		if providers[index].Binary == readOnlyNativeBinaries["gemini"] {
			providers[index].SandboxMode = orchestra.SandboxModeUnverified
		}
	}
	return providers
}

// assembleSpecReviewJudge returns the judge through the same gate and
// projection as the reviewers (REQ-02). A judge that names an assembled
// reviewer reuses it, unless spec.review_gate.judge_model gives it a model of
// its own (SPEC-JUDGEMODEL-001); otherwise it is resolved separately as an
// explicit spec.review_gate.judge selection and checked before any of its
// binaries run.
func assembleSpecReviewJudge(
	ctx context.Context,
	cfg *config.HarnessConfig,
	reviewers []orchestra.ProviderConfig,
	judge string,
	requestedTimeout int,
) (*orchestra.ProviderConfig, error) {
	if judge == "" {
		return nil, nil
	}
	// A judge with a model of its own never reuses its reviewer: its entry is
	// resolved apart and gets the judge model before the gate, so the
	// projection stays the final argv mutation (SPEC-JUDGEMODEL-001).
	judgeModel := configuredSpecReviewJudgeModel(cfg, judge)
	ownModel := judgeModel != nil && judgeModel.applies()
	var candidates []orchestra.ProviderConfig
	for _, reviewer := range reviewers {
		if reviewer.Name == judge && !ownModel {
			candidates = []orchestra.ProviderConfig{reviewer}
			break
		}
	}
	if candidates == nil {
		if cfg == nil {
			return nil, nil
		}
		candidates = resolveProviders(&cfg.Orchestra, "review", []string{judge})
		if ownModel {
			judged, err := applySpecReviewJudgeModel(candidates[0], *judgeModel)
			if err != nil {
				return nil, err
			}
			candidates[0] = judged
		}
		if violation := checkReadOnlyProvider(candidates[0]); violation != nil {
			return nil, specReviewPolicyError(violation, specReviewSourceGateJudge)
		}
		candidates = configureSpecReviewProviders(candidates)
		candidates = applySpecReviewExecutionTimeout(candidates, requestedTimeout)
	}
	projected, err := applyReadOnlyProviderPolicy(candidates, readOnlyPolicyOptions{})
	if err != nil {
		return nil, specReviewPolicyError(err, specReviewSourceGateJudge)
	}
	return &stampSpecReviewSandboxEvidence(projected)[0], nil
}

// selectSpecReviewProviderNames returns the reviewer names and the explicit
// selection source of each explicitly named provider.
func selectSpecReviewProviderNames(cfg *config.HarnessConfig, flagProviders []string, multi bool) ([]string, map[string]string) {
	explicit := make(map[string]string)
	if len(flagProviders) > 0 {
		for _, name := range flagProviders {
			explicit[name] = specReviewSourceProvidersFlag
		}
		return append([]string(nil), flagProviders...), explicit
	}
	if cfg != nil {
		for _, name := range cfg.Spec.ReviewGate.Providers {
			explicit[name] = specReviewSourceGateProviders
		}
	}
	return resolveSpecReviewProviderNames(cfg, multi), explicit
}

// resolveSpecReviewProviderConfigs turns names into provider configs without
// executing anything; installation is checked only after the gate.
func resolveSpecReviewProviderConfigs(cfg *config.HarnessConfig, names []string) []orchestra.ProviderConfig {
	if cfg == nil {
		return buildProviderConfigs(names)
	}
	return resolveProviders(&cfg.Orchestra, "review", names)
}

func withoutExcludedNames(names []string, excluded []specReviewExclusion) []string {
	dropped := make(map[string]struct{}, len(excluded))
	for _, exclusion := range excluded {
		dropped[exclusion.Provider] = struct{}{}
	}
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := dropped[name]; !ok {
			kept = append(kept, name)
		}
	}
	return kept
}

// specReviewPolicyError renders the spec review Error Contract from a typed
// policy violation; source names the selection of an unsupported provider.
func specReviewPolicyError(err error, source string) error {
	var violation *readOnlyPolicyViolation
	if !errors.As(err, &violation) {
		return err
	}
	key := source
	if violation.Kind != readOnlyUnsupportedProvider {
		key = "orchestra.providers." + violation.Provider + "." + violation.Field
	}
	return fmt.Errorf("spec review: provider %q rejected by the read-only policy: %s (config key: %s; remedy: %s)",
		violation.Provider, violation.Reason(), key, specReviewPolicyRemedy(violation, key))
}

// specReviewPolicyRemedy quotes config argv redacted and cut, like Reason.
func specReviewPolicyRemedy(violation *readOnlyPolicyViolation, key string) string {
	switch violation.Kind {
	case readOnlyNativeBinary:
		return fmt.Sprintf("set %s to %q", key, violation.Item)
	case readOnlyUnsupportedSchemaFlag:
		return "remove " + key
	case readOnlyUnsupportedProvider:
		return fmt.Sprintf("remove %q from %s", violation.Item, key)
	case readOnlyUnsafeValue:
		separator := " "
		if violation.Inline {
			separator = "="
		}
		return fmt.Sprintf("remove %q from %s",
			readOnlyViolationArgv(violation.Item)+separator+readOnlyViolationArgv(violation.Value), key)
	default:
		return fmt.Sprintf("remove %q from %s", readOnlyViolationArgv(violation.Item), key)
	}
}
