package config

import "github.com/insajin/autopus-adk/pkg/detect"

const (
	CodexFrontierModel           = CodexAstraModel
	CodexCodingModel             = CodexSolModel
	CodexStandardModel           = CodexLunaModel
	CodexMiniModel               = CodexLunaModel
	CodexSparkModel              = CodexLunaModel
	CodexOrchestraTimeoutSeconds = 420
	// ClaudeOrchestraTimeoutSeconds covers opus reasoning that routinely runs
	// 3–6 minutes on spec review workloads. Exceeds the 240s global timeout to
	// prevent the cutoff reported in issue #55.
	ClaudeOrchestraTimeoutSeconds = 480
	// Gemini review through agy can exceed the 240s global timeout on structured
	// SPEC review prompts, so it needs the same per-provider execution budget.
	GeminiOrchestraTimeoutSeconds = 480
)

// DefaultEditGuard is what an unset hooks.edit_guard resolves to
// (SPEC-EDITGUARD-001 REQ-EG-12). DefaultFullConfig leaves the key unset instead
// of writing this value: config decoding rejects unknown keys, so a saved
// `edit_guard` line would make every older binary fail to load the file.
const DefaultEditGuard = true

// IsVerifyStopEnabled reports whether the verification Stop hook is
// registered. Unset means on: the gate is the harness's core check.
func (h HooksConf) IsVerifyStopEnabled() bool {
	return h.VerifyStop == nil || *h.VerifyStop
}

// IsLanguageStopEnabled reports whether the response-language Stop hook is
// registered. Unset means on; it only acts when language.ai_responses names
// a language the check supports.
func (h HooksConf) IsLanguageStopEnabled() bool {
	return h.LanguageStop == nil || *h.LanguageStop
}

// IsSecretStopEnabled reports whether the verification Stop hook checks
// added lines for credentials. Unset means on; it runs only where the
// verification Stop hook itself runs.
func (h HooksConf) IsSecretStopEnabled() bool {
	return h.SecretStop == nil || *h.SecretStop
}

// IsDebtStopEnabled reports whether the verification Stop hook checks the
// change for new technical-debt items. Unset means on; without a committed
// baseline it only suggests one when a change adds a debt marker.
func (h HooksConf) IsDebtStopEnabled() bool {
	return h.DebtStop == nil || *h.DebtStop
}

// IsEditGuardEnabled reports whether hook generation registers the edit guard.
// An explicit value wins; nil means unset and resolves to DefaultEditGuard.
func (h HooksConf) IsEditGuardEnabled() bool {
	if h.EditGuard == nil {
		return DefaultEditGuard
	}
	return *h.EditGuard
}

// DefaultCodexProviderEntry returns the canonical Codex orchestra provider entry.
func DefaultCodexProviderEntry() ProviderEntry {
	return CodexProviderEntryForQuality(QualityConf{Default: "balanced"})
}

// CodexProviderEntryForQuality returns a managed Codex provider for a quality mode.
func CodexProviderEntryForQuality(quality QualityConf) ProviderEntry {
	profile := quality.CodexOrchestraProfile()
	return ProviderEntry{
		Binary:      "codex",
		ModelPolicy: ProviderModelPolicyQuality,
		// SPEC-ORCH-021 REQ-014/015: `exec --sandbox workspace-write` (no deprecated --full-auto);
		// reasoning effort aligned to autopus.yaml.
		Args:          []string{"exec", "--json", "--sandbox", "workspace-write", "-m", profile.Model, "-c", `model_reasoning_effort="` + profile.Effort + `"`},
		PromptViaArgs: false,
		Subprocess: SubprocessProvConf{
			SchemaFlag: "--output-schema",
			Timeout:    CodexOrchestraTimeoutSeconds,
		},
	}
}

// DefaultFullConfig returns the default config for Full mode.
// @AX:NOTE: [AUTO] magic constants — model names (fable, opus, sonnet, haiku, Codex GPT), timeouts, and tier mappings are hardcoded below
func DefaultFullConfig(projectName string) *HarnessConfig {
	return &HarnessConfig{
		Mode:        ModeFull,
		ProjectName: projectName,
		Platforms:   []string{"claude-code"},
		Architecture: ArchitectureConf{
			AutoGenerate: true,
			Enforce:      true,
		},
		Lore: LoreConf{
			Enabled:            true,
			RequiredTrailers:   []string{"Constraint"},
			StaleThresholdDays: 90,
		},
		Spec: SpecConf{
			IDFormat:  "SPEC-{DOMAIN}-{NUMBER}",
			EARSTypes: []string{"ubiquitous", "event-driven", "unwanted", "optional", "complex"},
			ReviewGate: ReviewGateConf{
				Enabled:  true,
				Strategy: "debate",
				// SPEC-ORCH-021 REQ-016: include codex so it is not silently dropped from
				// structured review; matches the orchestra command provider set.
				Providers:          DefaultOrchestraProviders(),
				Judge:              "claude",
				MaxRevisions:       new(2),
				AutoCollectContext: true,
				ContextMaxLines:    0,
				VerdictThreshold:   0.67,
				DocContextMaxLines: 200,
				// MinProviders 0 = derive the majority quorum from the configured
				// provider count (spec.DefaultMinProviders); REQ-RINT-QUORUM-05.
				MinProviders: 0,
			},
		},
		// The verification harness ships no methodology skill to deliver a
		// mode, so a fresh config claims none.
		Methodology: MethodologyConf{
			Mode:       "none",
			Enforce:    false,
			ReviewGate: true,
		},
		// EditGuard stays unset so a fresh autopus.yaml carries no key an
		// older binary rejects; IsEditGuardEnabled resolves it to true.
		Hooks: HooksConf{
			PreCommitArch:  true,
			PreCommitLore:  true,
			ReactCIFailure: true,
			ReactReview:    true,
		},
		Session: SessionConf{
			HandoffEnabled:   true,
			ContinueFile:     ".auto-continue.md",
			MaxContextTokens: 2000,
		},
		Orchestra: OrchestraConf{
			Enabled:         true,
			DefaultStrategy: "consensus",
			TimeoutSeconds:  240,
			Judge:           "claude",
			Providers: map[string]ProviderEntry{
				detect.ProviderClaude: DefaultClaudeProviderEntry(),
				// SPEC-ORCH-021 REQ-014/015: prompt is the value of --print (injected into the ""
				// slot).
				detect.ProviderGemini: DefaultGeminiProviderEntry(),
				detect.ProviderCodex:  DefaultCodexProviderEntry(),
			},
			Commands: map[string]CommandEntry{
				// review names no providers: it reviews with the review gate's
				// list (spec.review_gate.providers), the one review list.
				"review": {Strategy: "debate"},
				"secure": {Strategy: "consensus", Providers: DefaultOrchestraProviders()},
			},
		},
		// Ultra keeps the shared tier ladder. Standard balanced placement
		// uses one role matrix across Claude, Codex, and OMP; custom native
		// agent tiers continue to use the tier ladder.
		Quality: QualityConf{
			Default:               "balanced",
			SupervisorModelPolicy: SupervisorModelPolicyInherit,
			Presets: map[string]QualityPreset{
				"ultra": {
					Description: "리뷰·QA 탐색은 Fable, 프론트엔드·UX 검증은 Opus.",
					Agents: map[string]string{
						AgentReviewer: "fable", AgentQAExplorer: "fable",
						AgentFrontendSpecialist: "opus", AgentUXValidator: "opus",
					},
				},
				"balanced": {
					Description: "리뷰·QA 탐색은 Opus, 프론트엔드·UX 검증은 Sonnet.",
					Agents:      defaultBalancedAgentTiers(),
				},
			},
		},
		// Written explicitly so the knob is visible in a fresh autopus.yaml;
		// a file that omits it keeps resolving to the same default.
		Codex: CodexConf{
			Agents: CodexAgentsConf{MaxConcurrentThreads: CodexAgentConcurrencyDefault},
		},
		Skills: SkillsConf{
			AutoActivate:    true,
			MaxActiveSkills: 5,
			Compiler:        SkillCompilerConf{Mode: SkillCompilerModeSplit},
			CategoryWeights: map[string]int{
				"security": 30,
				"quality":  20,
				"agentic":  15,
				"workflow": 10,
			},
		},
		Verify: VerifyConf{
			Enabled:         true,
			DefaultViewport: "desktop",
			AutoFix:         true,
			MaxFixAttempts:  2,
		},
		Design: DesignConf{
			Enabled:         true,
			MaxContextLines: 80,
			InjectOnReview:  true,
			InjectOnVerify:  true,
			ExternalImports: false,
		},
		Context: ContextConf{
			SignatureMap: true,
		},
		// Written explicitly so a fresh autopus.yaml shows the floor it is
		// held to; a project lowers it or sets 0 to opt out of the numeric gate.
		Workflow: WorkflowConf{
			CoverageThreshold: DefaultCoverageThreshold,
		},
		Features: FeaturesConf{
			CC21: CC21FeaturesConf{
				Enabled:              false,
				EffortEnabled:        false,
				MonitorEnabled:       false,
				TaskCreatedEnabled:   false,
				InitialPromptEnabled: false,
				TaskCreatedMode:      "warn",
			},
		},
	}
}

// DefaultOrchestraProviders returns the provider list the shipped orchestra
// defaults carry: the review gate, the secure command, and `auto orchestra`
// when no configuration names providers.
func DefaultOrchestraProviders() []string {
	return []string{detect.ProviderClaude, detect.ProviderCodex, detect.ProviderGemini}
}
