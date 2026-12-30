package config

import "strings"

const (
	CodexAstraModel = "gpt-6-astra"
	CodexSolModel   = "gpt-6.1-sol"
	CodexLunaModel  = "gpt-6-luna"

	// CodexGPT6SolModel is the Sol before GPT-6.1. A Codex catalog that does
	// not list 6.1 yet keeps the Sol rung through it, and configs written by
	// earlier Autopus releases name it.
	CodexGPT6SolModel = "gpt-6-sol"

	// Previous-generation Sol and Luna. Codex catalogs that predate GPT-6 fall
	// back to these, and configs written by earlier Autopus releases name them.
	CodexPreviousSolModel  = "gpt-5.6-sol"
	CodexPreviousLunaModel = "gpt-5.6-luna"

	// CodexFallbackModel is the last resort when neither the requested model
	// nor its rung substitute is in the catalog, or the catalog is unreadable.
	// It accepts every managed effort, so falling back never caps effort.
	CodexFallbackModel = CodexPreviousSolModel

	// CodexLegacyModel is the model earlier Autopus releases pinned. It only
	// identifies historical managed configs; nothing resolves to it, because
	// Codex with ChatGPT sign-in retires it on 2026-10-14.
	CodexLegacyModel = "gpt-5.5"

	CodexEffortLow    = EffortLow
	CodexEffortMedium = EffortMedium
	CodexEffortHigh   = EffortHigh
	CodexEffortXHigh  = EffortXHigh
	CodexEffortMax    = EffortMax
	CodexEffortUltra  = "ultra"
)

const (
	CodexResolutionSupported         CodexResolutionReason = "supported"
	CodexResolutionCatalogUnknown    CodexResolutionReason = "catalog_unknown"
	CodexResolutionModelUnavailable  CodexResolutionReason = "model_unavailable"
	CodexResolutionEffortUnavailable CodexResolutionReason = "effort_unavailable"
	CodexResolutionRuntimeDefault    CodexResolutionReason = "runtime_default"
)

var codexEffortOrder = []string{CodexEffortLow, CodexEffortMedium, CodexEffortHigh, CodexEffortXHigh, CodexEffortMax, CodexEffortUltra}

type CodexProfile struct {
	Model, Effort string
}

type CodexResolutionReason string

type CodexProfileResolution struct {
	Requested, Effective CodexProfile
	Fallback             bool
	Reason               CodexResolutionReason
	CatalogError         error
}

type CodexModelCatalog struct {
	Models []CodexCatalogModel `json:"models"`
}

// CodexCatalogModel describes one model and its supported reasoning levels.
type CodexCatalogModel struct {
	Slug                     string                       `json:"slug"`
	DefaultReasoningLevel    string                       `json:"default_reasoning_level"`
	SupportedReasoningLevels []CodexCatalogReasoningLevel `json:"supported_reasoning_levels"`
}

type CodexCatalogReasoningLevel struct {
	Effort      string `json:"effort"`
	Description string `json:"description,omitempty"`
}

// The native Codex session owns model and reasoning. These accessors remain
// for existing consumers of the public configuration API and older templates.
// Only an explicit model argument can choose a model for a subprocess.
func (QualityConf) CodexSupervisorProfile() CodexProfile          { return CodexProfile{} }
func (QualityConf) CodexSupervisorModel() string                  { return "" }
func (QualityConf) CodexSupervisorEffort() string                 { return "" }
func (QualityConf) CodexOrchestraProfile() CodexProfile           { return CodexProfile{} }
func (QualityConf) CodexOrchestraModel() string                   { return "" }
func (QualityConf) CodexOrchestraEffort() string                  { return "" }
func (QualityConf) CodexAgentProfile(_, _, _ string) CodexProfile { return CodexProfile{} }
func (QualityConf) CodexAgentModel(_, _ string) string            { return "" }
func (QualityConf) CodexAgentEffort(_, _, _ string) string        { return "" }

// CodexModelForTier maps a relative tier onto its managed Codex model. GPT-6
// has three rungs, so the sonnet and haiku tiers share Luna and differ only in
// effort.
func CodexModelForTier(tier string) string {
	switch tier {
	case "fable":
		return CodexAstraModel
	case "opus":
		return CodexSolModel
	default:
		return CodexLunaModel
	}
}

func normalizeCodexEffort(effort string) string {
	effort = strings.ToLower(strings.TrimSpace(effort))
	if codexEffortRank(effort) >= 0 {
		return effort
	}
	return CodexEffortMedium
}
