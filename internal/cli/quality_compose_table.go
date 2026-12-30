package cli

import (
	"errors"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/detect"
)

// composeTablePlatforms is the fixed column order of the platform columns.
var composeTablePlatforms = []string{
	detect.PlatformClaudeCode, detect.PlatformCodex, detect.PlatformOMP, detect.PlatformOpenCode, detect.PlatformAntigravityCLI,
}

// composeTableTierSource records where a tier cell's value came from, which only
// changes its notation: the raw value is always the effective tier.
type composeTableTierSource int

const (
	composeTableTierWritten composeTableTierSource = iota
	composeTableTierDefault                        // the bound preset does not name the agent
	composeTableTierInvalid                        // the bound preset names a tier outside the vocabulary
)

type composeTableTierCell struct {
	tier   string
	source composeTableTierSource
}

// composeTableClaudeCell is the frontmatter model and effort the Claude generator
// writes; an empty effort means the effort line is dropped.
type composeTableClaudeCell struct {
	model, effort string
}

// composeTableOMPCell is the requested route of the OMP agent serving an agent:
// the first candidate before OMP's own catalog is consulted. The zero value
// means no profile is selected, so OMP keeps its platform default.
type composeTableOMPCell struct {
	native, selector, thinking string
	unresolved                 bool
}

type composeTableRow struct {
	group  int
	agent  string
	tier   composeTableTierCell
	claude composeTableClaudeCell
	codex  config.CodexProfile
	omp    composeTableOMPCell
}

// The preview shows inherited tool settings and explicit reviewer models.
type composeTable struct {
	platforms      []string
	claudeOverride string
	codexOverride  string
	ompRoutes      bool
	rows           []composeTableRow
}

// Use the same reviewer settings as generation. Catalog data is reserved
// for explicit provider selection and never changes the native role cells.
func buildComposeTable(
	cfg *config.HarnessConfig,
	_ driftGenerationSnapshot,
	sources map[string]composeAgentSource,
) composeTable {
	quality := cfg.Quality
	table := composeTable{
		claudeOverride: composeTableProviderOverride(quality, config.QualityProviderClaude),
		codexOverride:  composeTableProviderOverride(quality, config.QualityProviderCodex),
		ompRoutes:      cfg.RoleModelPolicy.Profile != "" || len(cfg.RoleModelPolicy.Agents) > 0,
	}
	for _, platform := range composeTablePlatforms {
		if containsPlatform(cfg.Platforms, platform) {
			table.platforms = append(table.platforms, platform)
		}
	}
	ompRoute := composeTableOMPRoutes(cfg)
	// Rows follow the Role Group Contract: group order, then member order.
	for index, group := range composeRoleGroups {
		for _, agent := range group.Agents {
			source := sources[agent]
			row := nativeRolePreview(cfg, agent, source)
			row.group = index
			row.tier = composeTableTier(quality, agent, source.FallbackTier)
			row.omp = ompRoute(agent)
			table.rows = append(table.rows, row)
		}
	}
	return table
}

// Use the same native projection for the read-only table, the compatibility
// editor and its per-tool preview. Only the reviewer has a scoped override.
func nativeRolePreview(cfg *config.HarnessConfig, agent string, source composeAgentSource) composeTableRow {
	model, effort := cfg.Quality.ClaudeAgentProfile(agent, source.FallbackTier)
	if agent == config.AgentReviewer {
		model, effort = cfg.ClaudeReviewerProfile()
	}
	return composeTableRow{
		agent:  agent,
		claude: composeTableClaudeCell{model: model, effort: effort},
		codex:  config.CodexProfile{Model: cfg.CodexAgentModel(agent, source.FallbackTier, source.CodexEffort)},
	}
}

func (t composeTable) shows(platform string) bool {
	return containsPlatform(t.platforms, platform)
}

// composeTableTier resolves the tier column: the effective tier under the global
// view, noting whether the bound preset left the agent out or named an
// invalid tier. The preset lookup is AgentTier's own.
func composeTableTier(quality config.QualityConf, agent, fallbackTier string) composeTableTierCell {
	cell := composeTableTierCell{tier: quality.EffectiveAgentTier(agent, fallbackTier)}
	view := quality.ForProvider("")
	preset, bound := view.Presets[view.Default]
	if !bound {
		preset, bound = view.Presets["balanced"]
	}
	raw, written := preset.Agents[agent]
	switch {
	case !bound || !written:
		cell.source = composeTableTierDefault
	default:
		if _, valid := config.NormalizeQualityTier(raw); !valid {
			cell.source = composeTableTierInvalid
		}
	}
	return cell
}

// composeTableProviderOverride names the preset a provider column follows instead
// of the global binding, or "" when no override is in force. An override that
// names no known preset is ignored by EffectiveMode, so it is not shown.
func composeTableProviderOverride(quality config.QualityConf, provider string) string {
	mode := strings.TrimSpace(quality.Providers[provider])
	if mode == "" || quality.EffectiveMode(provider) != mode {
		return ""
	}
	return mode
}

// composeTableOMPRoutes returns the requested-route lookup the OMP generator
// starts from: no route without a selected profile or pin, and an unresolved
// cell wherever the generator itself would fail before reaching the catalog.
// An agent a pins-only policy does not pin keeps the session model.
func composeTableOMPRoutes(cfg *config.HarnessConfig) func(string) composeTableOMPCell {
	policy := cfg.RoleModelPolicy
	if policy.Profile == "" && len(policy.Agents) == 0 {
		return func(string) composeTableOMPCell { return composeTableOMPCell{} }
	}
	unresolved := func(string) composeTableOMPCell { return composeTableOMPCell{unresolved: true} }
	if policy.Validate() != nil {
		return unresolved
	}
	_, profile, ok := policy.SelectedRoleModelProfileForQuality(cfg.Quality)
	if !ok {
		return unresolved
	}
	// Every agent is routed under its own name.
	return func(agent string) composeTableOMPCell {
		_, route, err := profile.OMPAgentRoute(agent)
		if errors.Is(err, config.ErrOMPAgentUnrouted) {
			return composeTableOMPCell{}
		}
		if err != nil || len(route.Candidates) == 0 {
			return composeTableOMPCell{unresolved: true}
		}
		first := route.Candidates[0]
		return composeTableOMPCell{native: agent, selector: first.Selector, thinking: first.Thinking}
	}
}
