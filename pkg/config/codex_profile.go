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

// CodexSupervisorProfile returns the managed root Codex profile for this quality mode.
func (q QualityConf) CodexSupervisorProfile() CodexProfile {
	if q.codexQualityMode() == "ultra" {
		return CodexProfile{Model: CodexAstraModel, Effort: CodexEffortUltra}
	}
	return CodexProfile{Model: CodexAstraModel, Effort: CodexEffortXHigh}
}

func (q QualityConf) CodexSupervisorModel() string { return q.CodexSupervisorProfile().Model }

func (q QualityConf) CodexSupervisorEffort() string { return q.CodexSupervisorProfile().Effort }

// CodexOrchestraProfile returns the managed Codex subprocess profile. Both
// quality modes run the anchor model at max: the subprocess never auto-
// delegates, so ultra's delegation effort has nothing to drive, and balanced's
// xhigh left the orchestra reasoning below the agents it coordinates.
func (q QualityConf) CodexOrchestraProfile() CodexProfile {
	return CodexProfile{Model: CodexAstraModel, Effort: CodexEffortMax}
}

func (q QualityConf) CodexOrchestraModel() string { return q.CodexOrchestraProfile().Model }

func (q QualityConf) CodexOrchestraEffort() string { return q.CodexOrchestraProfile().Effort }

// CodexAgentProfile maps an agent onto its managed Codex model and effort. A
// canonical agent under the standard native balanced placement takes both from
// the shared role matrix; everyone else keeps the relative tier ladder that
// Ultra, custom presets, and non-canonical agents resolve through, whose
// effort slot an explicit preset effort replaces (SPEC-MODELUX-003
// REQ-MUX3-02); a top-rung agent on the top tier keeps the top-rung model
// (topRungLadderCandidate). The generator resolves the result against the
// run's catalog.
func (q QualityConf) CodexAgentProfile(agentName, fallbackTier, declaredEffort string) CodexProfile {
	if profile, ok := q.nativeBalancedCodexProfile(agentName); ok {
		return profile
	}
	profile := q.codexLadderProfile(agentName, fallbackTier, declaredEffort)
	tier := q.codexAgentTier(agentName, fallbackTier)
	if candidate, ok := q.topRungLadderCandidate(QualityProviderCodex, agentName, tier); ok {
		_, model, _ := strings.Cut(candidate.Selector, "/")
		profile = CodexProfile{Model: model, Effort: normalizeManagedCodexEffort(candidate.Thinking)}
	}
	if explicit, ok := q.AgentEffort(QualityProviderCodex, agentName); ok {
		profile.Effort = explicit
	}
	return profile
}

// codexLadderProfile is the relative tier ladder: the model of the agent's
// tier, Ultra raising every tier below opus to opus, with the rung's effort.
func (q QualityConf) codexLadderProfile(agentName, fallbackTier, declaredEffort string) CodexProfile {
	tier := q.codexAgentTier(agentName, fallbackTier)
	if q.codexQualityMode() == "ultra" && tier != "fable" && tier != "opus" {
		tier = "opus"
	}

	switch tier {
	case "fable":
		return CodexProfile{Model: CodexAstraModel, Effort: CodexEffortMax}
	case "opus":
		return CodexProfile{Model: CodexSolModel, Effort: CodexEffortXHigh}
	case "sonnet":
		return CodexProfile{Model: CodexLunaModel, Effort: CodexEffortMax}
	default:
		return CodexProfile{Model: CodexModelForTier(tier), Effort: normalizeManagedCodexEffort(declaredEffort)}
	}
}

// nativeBalancedCodexProfile projects the shared native balanced candidate for
// one agent onto Codex's own vocabulary. The candidate selector carries its
// provider prefix ("openai-codex/gpt-6-astra") while Codex names the model
// alone. A candidate whose selector or thinking level does not translate is
// declined rather than approximated, so a malformed matrix entry falls back to
// the tier ladder instead of emitting an unusable model.
func (q QualityConf) nativeBalancedCodexProfile(agentName string) (CodexProfile, bool) {
	candidate, ok := q.NativeBalancedAgentCandidate(QualityProviderCodex, agentName)
	if !ok {
		return CodexProfile{}, false
	}
	model := candidate.Selector
	if _, bare, split := strings.Cut(model, "/"); split {
		model = bare
	}
	effort := strings.ToLower(strings.TrimSpace(candidate.Thinking))
	if model == "" || codexEffortRank(effort) < 0 {
		return CodexProfile{}, false
	}
	return CodexProfile{Model: model, Effort: normalizeManagedCodexEffort(effort)}, true
}

func (q QualityConf) CodexAgentModel(agentName, fallbackTier string) string {
	return q.CodexAgentProfile(agentName, fallbackTier, CodexEffortMedium).Model
}

func (q QualityConf) CodexAgentEffort(agentName, fallbackTier, declaredEffort string) string {
	return q.CodexAgentProfile(agentName, fallbackTier, declaredEffort).Effort
}

func (q QualityConf) codexQualityMode() string {
	if q.ForProvider(QualityProviderCodex).Default == "ultra" {
		return "ultra"
	}
	return "balanced"
}

func (q QualityConf) codexAgentTier(agentName, fallbackTier string) string {
	return q.AgentTier(QualityProviderCodex, agentName, fallbackTier)
}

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

func normalizeManagedCodexEffort(effort string) string {
	effort = normalizeCodexEffort(effort)
	if effort == CodexEffortUltra {
		return CodexEffortMax
	}
	return effort
}
