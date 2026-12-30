package codex

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

var (
	resolveEffortsToUltra = []string{"low", "medium", "high", "xhigh", "max", "ultra"}
	resolveEffortsToMax   = []string{"low", "medium", "high", "xhigh", "max"}
	resolveEffortsToXHigh = []string{"low", "medium", "high", "xhigh"}
)

type resolveCatalogModel struct {
	slug    string
	efforts []string
}

// resolveCatalogSnapshot encodes a catalog snapshot in the shape `codex debug
// models` reports, so the resolver parses it exactly like a probed catalog.
func resolveCatalogSnapshot(t *testing.T, models ...resolveCatalogModel) []byte {
	t.Helper()
	var catalog config.CodexModelCatalog
	for _, model := range models {
		entry := config.CodexCatalogModel{Slug: model.slug}
		for _, effort := range model.efforts {
			entry.SupportedReasoningLevels = append(entry.SupportedReasoningLevels,
				config.CodexCatalogReasoningLevel{Effort: effort})
		}
		catalog.Models = append(catalog.Models, entry)
	}
	data, err := json.Marshal(catalog)
	require.NoError(t, err)
	return data
}

// The acceptance catalogs: CAT-A advertises every managed rung, CAT-B swaps
// GPT-6.1 Sol for GPT-6 Sol (low–xhigh), CAT-D drops GPT-6 Astra. CAT-C, the
// unreadable catalog, is a nil snapshot.
func resolveCatalogA(t *testing.T) []byte {
	return resolveCatalogSnapshot(t,
		resolveCatalogModel{"gpt-6-astra", resolveEffortsToUltra},
		resolveCatalogModel{"gpt-6.1-sol", resolveEffortsToMax},
		resolveCatalogModel{"gpt-6-luna", resolveEffortsToMax},
		resolveCatalogModel{"gpt-5.6-sol", resolveEffortsToMax},
	)
}

func resolveCatalogB(t *testing.T) []byte {
	return resolveCatalogSnapshot(t,
		resolveCatalogModel{"gpt-6-astra", resolveEffortsToUltra},
		resolveCatalogModel{"gpt-6-sol", resolveEffortsToXHigh},
		resolveCatalogModel{"gpt-6-luna", resolveEffortsToMax},
		resolveCatalogModel{"gpt-5.6-sol", resolveEffortsToMax},
	)
}

func resolveCatalogD(t *testing.T) []byte {
	return resolveCatalogSnapshot(t,
		resolveCatalogModel{"gpt-6.1-sol", resolveEffortsToMax},
		resolveCatalogModel{"gpt-6-luna", resolveEffortsToMax},
		resolveCatalogModel{"gpt-5.6-sol", resolveEffortsToMax},
	)
}

func resolveBalancedQuality() config.QualityConf {
	return config.DefaultFullConfig("resolve-project").Quality
}

func resolveUltraQuality() config.QualityConf {
	quality := resolveBalancedQuality()
	quality.Default = "ultra"
	return quality
}

// Catalog availability must not pick the session model on behalf of a role.
func TestInheritedAgentResolutionAcrossAccounts(t *testing.T) {
	for _, q := range []config.QualityConf{resolveBalancedQuality(), resolveUltraQuality()} {
		q.SupervisorModelPolicy = "quality"
		for _, snapshot := range [][]byte{resolveCatalogA(t), resolveCatalogB(t), resolveCatalogD(t), nil, []byte("invalid")} {
			for _, role := range config.RoleNames() {
				r, err := ResolveAgentProfile(q, snapshot, role, "opus", "max")
				require.NoError(t, err)
				assert.Equal(t, config.CodexResolutionSessionModel, r.Reason, role)
				assert.Equal(t, config.CodexProfile{}, r.Effective, role)
				assert.False(t, r.Fallback, role)
			}
			r, managed := ResolveSupervisorProfile(q, snapshot)
			assert.False(t, managed)
			assert.Empty(t, r.Effective.Model)
		}
	}
}
